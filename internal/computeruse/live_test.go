package computeruse

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"kabin/internal/computeruse/native"
	"kabin/internal/drivers"
	"kabin/internal/uicontrol"
)

type simulation struct {
	*fakeDevice
	w       uicontrol.Window
	views   [][]native.Control
	actions []string
	reads   int
}

func (d *simulation) Foreground(context.Context) (uicontrol.Window, error) { return d.w, nil }
func (d *simulation) BindUI(context.Context, uicontrol.Window) (uicontrol.Surface, error) {
	return d, nil
}
func (d *simulation) BindPage(context.Context, string) (uicontrol.Surface, string, error) {
	return d, "https://example.org", nil
}
func (d *simulation) Observe(context.Context) ([]native.Control, error) {
	d.reads++
	return d.views[min(len(d.actions), len(d.views)-1)], nil
}
func (d *simulation) Apply(_ context.Context, index int, action, value string) error {
	c := d.views[min(len(d.actions), len(d.views)-1)][index]
	d.actions = append(d.actions, action+" "+c.Label+" "+value)
	return nil
}
func (d *simulation) Close() {}

func liveSetup(t *testing.T) (*Service, *simulation, Request) {
	s, f, r := setup(t)
	prefs, e := s.DB.ComputerPreferences(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	prefs.Applications = map[string]string{"/Applications/Studio.app": "Studio"}
	if e = s.DB.SaveComputerPreferences(context.Background(), prefs); e != nil {
		t.Fatal(e)
	}
	d := &simulation{fakeDevice: f, w: uicontrol.Window{Key: "other", Name: "Studio", Path: "/Applications/Studio.app", PID: 42}, views: [][]native.Control{
		{{Role: "button", Label: "New note", Action: "click"}, {Role: "button", Label: "New folder", Action: "click"}, {Role: "textbox", Label: "Mật khẩu", State: "empty", Action: "fill"}},
		{{Role: "button", Label: "Back", Action: "click"}, {Role: "textbox", Label: "Title", State: "empty", Action: "fill"}},
		{{Role: "button", Label: "Back", Action: "click"}, {Role: "textbox", Label: "Title", State: "filled"}},
	}}
	s.Device, s.Web = d, d
	s.Live = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		kinds := []string{"click:1", "fill:2", "done"}
		i := len(o.Verified)
		if i >= len(kinds) || d.reads != i+1 || len(o.UI) != 2 || slices.Contains(o.Allowed, "fill:3") || strings.Contains(o.Source, "Applications") {
			return Proposal{}, ErrProposal
		}
		a := Proposal{Revision: o.Revision, Kind: kinds[i]}
		if i == 1 {
			a.Text = "Hà Nội"
		}
		return a, nil
	}
	r.Prompt = "Giúp mình tạo một ghi chú mới, đặt tiêu đề là Hà Nội rồi dừng lại, chưa lưu nhé."
	return s, d, r
}
func approveLive(t *testing.T, s *Service) *Snapshot {
	t.Helper()
	v := waitPhase(t, s, "approval")
	if e := s.Control(v.ID, "allow", v.Revision, v.Approval); e != nil {
		t.Fatal(e)
	}
	return v
}
func TestLiveLoop(t *testing.T) {
	for _, key := range []string{"other", "chrome", "editor", "word"} {
		t.Run(key, func(t *testing.T) {
			s, d, r := liveSetup(t)
			d.w.Key = key
			if _, e := s.Start(r); e != nil {
				t.Fatal(e)
			}
			v := waitPhase(t, s, "approval")
			if d.reads != 0 || !strings.Contains(v.Preview, "Studio") {
				t.Fatal("early UI read")
			}
			approveLive(t, s)
			if key == "chrome" {
				v = approveLive(t, s)
				if !strings.Contains(v.Preview, "Hà Nội") {
					t.Fatal(v.Preview)
				}
			}
			waitPhase(t, s, "Done")
			if d.reads != 3 || !slices.Equal(d.actions, []string{"click New note ", "fill Title Hà Nội"}) {
				t.Fatal(d.actions, d.reads)
			}
		})
	}
}

func TestLiveFailsClosed(t *testing.T) {
	for _, mode := range []string{"denied", "disabled", "expired", "wrong-window", "unchanged", "unsafe", "revoke"} {
		t.Run(mode, func(t *testing.T) {
			s, d, r := liveSetup(t)
			phase := "Failed"
			switch mode {
			case "disabled":
				d.w.Key = "chrome"
				if e := s.SetPreference("chrome", false); e != nil {
					t.Fatal(e)
				}
			case "unchanged":
				d.views = d.views[:1]
			case "expired", "wrong-window", "unsafe":
				s.Live = func(_ context.Context, _ Request, o Observation) (Proposal, error) {
					a := Proposal{Revision: o.Revision, Kind: "click:1"}
					if mode == "expired" {
						a.Revision = "invalid"
					}
					if mode == "wrong-window" {
						d.w.PID++
					}
					if mode == "unsafe" {
						a.Kind = "fill:3"
						a.Text = "secret"
					}
					return a, nil
				}
			}
			if _, e := s.Start(r); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "denied":
				v := waitPhase(t, s, "approval")
				if e := s.Control(v.ID, "deny", v.Revision, v.Approval); e != nil {
					t.Fatal(e)
				}
			case "disabled":
			case "revoke":
				waitPhase(t, s, "approval")
				if e := s.SetPreference("localAI", false); e != nil {
					t.Fatal(e)
				}
				phase = "Cancelled"
			default:
				approveLive(t, s)
			}
			waitPhase(t, s, phase)
			if mode == "unchanged" {
				if len(d.actions) != 1 || d.reads != 5 {
					t.Fatal("replayed click or did not verify", d.actions, d.reads)
				}
			} else if len(d.actions) > 0 {
				t.Fatal(d.actions)
			}
		})
	}
}

func TestLiveProposal(t *testing.T) {
	o, _ := uiObservation("Studio", []native.Control{{Role: "textbox", Label: "Title", Action: "fill", State: "empty"}}, nil)
	for _, json := range []string{
		`{"revision":"@","kind":"fill:1","text":"Mật khẩu"}`,
		`{"revision":"@","kind":"fill:1","text":"A","target":1}`,
		`{"revision":"@","kind":"click:1"}`,
		`{"revision":"@","kind":"done"}`,
		`{"revision":"@","kind":"fill:1","text":"a\nb"}`,
	} {
		if _, err := decodeProposal(strings.Replace(json, "@", o.Revision, 1), o); !errors.Is(err, ErrProposal) {
			t.Fatal(json)
		}
	}
}

func TestLiveModelSynthetic(t *testing.T) {
	var next NextStep
	switch {
	case os.Getenv("KABIN_TEST_CODEX_PLANNER") == "1":
		m, err := drivers.NewManager("", nil)
		if err != nil {
			t.Fatal(err)
		}
		next = Planner(m)
		if next == nil {
			t.Fatal("unsupported configuration")
		}
	case os.Getenv("KABIN_TEST_OLLAMA") == "1":
		next = OllamaUI
	default:
		t.Skip("synthetic model test")
	}
	_, d, r := liveSetup(t)
	r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	var history []string
	for i, expected := range []string{"click:1", "fill:2", "done"} {
		o, _ := uiObservation("Studio", d.views[i], history)
		a, err := next(ctx, r, o)
		if err != nil || a.Kind != expected || i == 1 && a.Text != "Hà Nội" {
			t.Fatalf("decision %d: %q, %v", i, a.Kind, err)
		}
		history = append(history, []string{"Bấm · New note", "Nhập · Title", ""}[i])
	}
}

func TestNaturalUIRouting(t *testing.T) {
	for _, goal := range []string{"Mở Paint rồi mở Notepad", "Mở Word và viết 100 từ về Huế", "Tính 24 nhân 7 rồi mở Paint", "Mở Calculator", "Mở TextEdit", "Gõ vào TextEdit: Xin chào", "ACP demo", "Đọc giao diện Word", "Mở bất kỳ app nào đã cấp quyền", "Read DOM https://example.org/"} {
		if Route(Request{Prompt: goal, Explicit: true}) != "interactive" || Route(Request{Prompt: goal}) != "existing" {
			t.Error(goal)
		}
	}
}

func TestLiveVerification(t *testing.T) {
	for _, c := range []native.Control{{Role: "textbox", Label: "Title", State: "empty", Action: "fill"}, {Role: "checkbox", Label: "Option", State: "off", Action: "click"}} {
		view := []uiItem{{1, c}}
		changed := []uiItem{{1, c}, {2, native.Control{Label: "Unrelated", Role: "heading"}}}
		if uiChanged(c, 0, view, changed) {
			t.Fatal("accepted unrelated UI change")
		}
		if c.Action == "fill" {
			changed[0].State = "filled"
		} else {
			changed[0].State = "on"
		}
		if !uiChanged(c, 0, view, changed) {
			t.Fatal("missed verified UI state")
		}
	}
}

type syntheticTransport func(*http.Request) (*http.Response, error)

func (f syntheticTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestOllamaUIBinding(t *testing.T) {
	o, _ := uiObservation("Studio", []native.Control{
		{Role: "textbox", Label: "Tên dự án", Action: "fill", State: "empty"},
		{Role: "textbox", Label: "Mật khẩu", Action: "fill", State: "empty"},
	}, nil)
	old := localClient
	defer func() { localClient = old }()
	localClient = &http.Client{Transport: syntheticTransport(func(r *http.Request) (*http.Response, error) {
		data, e := io.ReadAll(r.Body)
		if e != nil || r.URL.Host != "127.0.0.1:11434" || !strings.Contains(string(data), "Tên dự án") ||
			!strings.Contains(string(data), "fill:1") || strings.Contains(string(data), "fill:2") || strings.Contains(string(data), "Mật khẩu") {
			t.Fatal("unexpected model input")
		}
		reply, _ := json.Marshal(map[string]any{"done": true, "message": map[string]string{"content": `{"revision":"` + o.Revision + `","kind":"fill:1","text":"Hà Nội"}`}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(reply)))}, nil
	})}
	a, e := OllamaUI(context.Background(), Request{Explicit: true, Prompt: "Đặt tên dự án là Hà Nội"}, o)
	if e != nil || a.Kind != "fill:1" || a.Text != "Hà Nội" {
		t.Fatal(a, e)
	}
}

func TestMiniEnterStartsOnce(t *testing.T) {
	s, d, r := liveSetup(t)
	var events []Snapshot
	v, err := s.StartMini("  "+r.Prompt+"  ", func(v Snapshot) { events = append(events, v) })
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.StartMini(r.Prompt, func(Snapshot) {}); err == nil {
		t.Fatal("second simultaneous submission")
	}
	waitPhase(t, s, "Done")
	if v.Conversation == "" || len(d.actions) != 2 || events[len(events)-1].Phase != "Done" {
		t.Fatal(v, d.actions)
	}
	for i, e := range events {
		if !e.Mini || e.ID != v.ID || e.Revision != i+1 || e.Phase == "approval" {
			t.Fatal(e)
		}
	}
}

func TestMiniDoesNotGrantSensitiveAction(t *testing.T) {
	s, d, r := liveSetup(t)
	d.views[0][0].Label = "Send"
	if _, err := s.StartMini(r.Prompt, func(v Snapshot) {
		if v.Approval != "" || v.Preview != "" {
			t.Error("approval secret sent to Mini")
		}
	}); err != nil {
		t.Fatal(err)
	}
	v := waitPhase(t, s, "approval")
	if len(d.actions) != 0 || !strings.Contains(v.Preview, "Send") {
		t.Fatal(v)
	}
	if err := s.Control(v.ID, "deny", v.Revision, v.Approval); err != nil {
		t.Fatal(err)
	}
	waitPhase(t, s, "Failed")
}

func TestMiniRespectsSettings(t *testing.T) {
	s, d, r := liveSetup(t)
	notify := func(Snapshot) { t.Error("unexpected task") }
	if err := s.SetPreference("localAI", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartMini(r.Prompt, notify); err == nil {
		t.Fatal("disabled AI")
	}
	if err := s.Enable(false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartMini(r.Prompt, notify); err == nil || d.reads > 0 {
		t.Fatal("disabled Computer Use")
	}
}
