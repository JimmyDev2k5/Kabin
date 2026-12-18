package computeruse

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kabin/internal/computeruse/native"
	"kabin/internal/drivers"
	"kabin/internal/uicontrol"
)

type switchingDevice struct {
	blank bool
	*fakeDevice
	windows  map[string]*simulation
	front    uicontrol.Window
	switches []string
	bindings []string
	wrong    bool
}

func (*switchingDevice) Applications() []native.Application {
	return []native.Application{
		{Key: "editor", Name: "TextEdit", Path: "/local/TextEdit.app"},
		{Key: "paint", Name: "Paint", Path: "/local/Paint.app"},
		{Key: "chrome", Name: "Google Chrome", Path: "/local/Chrome.app"},
	}
}
func (d *switchingDevice) Foreground(context.Context) (uicontrol.Window, error) {
	if d.front.PID == 0 {
		return d.front, native.ErrUnavailable
	}
	return d.front, nil
}
func (d *switchingDevice) Activate(ctx context.Context, a native.Application, prior uicontrol.Window) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if slices.Contains(d.switches, a.Name) && prior.PID == 0 {
		return errors.New("lost window on return")
	}
	d.switches = append(d.switches, a.Name)
	d.front = uicontrol.Window{Key: a.Key, Name: a.Name, Path: a.Path, PID: uint32(len(a.Name))}
	if d.wrong {
		d.front.Path = "/wrong/" + a.Name
	}
	return nil
}
func (d *switchingDevice) BindUI(_ context.Context, w uicontrol.Window) (uicontrol.Surface, error) {
	d.bindings = append(d.bindings, w.Name)
	return d.windows[w.Name], nil
}
func (d *switchingDevice) BindPage(ctx context.Context, task string) (uicontrol.Surface, string, error) {
	if d.blank {
		return nil, "", errors.New("no permitted page")
	}
	s, e := d.BindUI(ctx, d.front)
	return s, "https://example.org", e
}
func switchSetup(t *testing.T) (*Service, *switchingDevice, Request) {
	s, f, r := setup(t)
	d := &switchingDevice{fakeDevice: f, windows: map[string]*simulation{
		"TextEdit":      {views: [][]native.Control{{{Label: "Text area", Role: "textbox", State: "empty", Action: "fill"}}, {{Label: "Text area", Role: "textbox", State: "filled"}}}},
		"Paint":         {views: [][]native.Control{{{Label: "Grid", Role: "checkbox", State: "off", Action: "click"}}, {{Label: "Grid", Role: "checkbox", State: "on", Action: "click"}}}},
		"Google Chrome": {views: [][]native.Control{{{Label: "Home", Role: "heading"}}}},
	}}
	s.Device, s.Web = d, d
	r.Prompt = "Mở TextEdit, nhập Hà Nội vào ô trống, chuyển qua Paint bật Grid rồi quay lại TextEdit. Không lưu."
	return s, d, r
}
func TestMultipleApplications(t *testing.T) {
	s, d, r := switchSetup(t)
	if e := s.SetPreference("chrome", false); e != nil {
		t.Fatal(e)
	}
	var model NextStep
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") == "1" {
		m, e := drivers.NewManager("", nil)
		if e != nil {
			t.Fatal(e)
		}
		model = Planner(m)
		if model == nil {
			t.Fatal(ErrProfile)
		}
		s.Next = func(ctx context.Context, r Request, o Observation) (Proposal, error) { return s.Live(ctx, r, o) }
		r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	}
	if os.Getenv("KABIN_TEST_OLLAMA") == "1" {
		model = OllamaUI
	}
	expected := []string{"switch:1", "fill:1", "switch:2", "click:1", "switch:1", "done"}
	s.Live = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		i := len(o.Verified)
		data, _ := json.Marshal(o)
		if i >= len(expected) || len(o.Apps) != 2 || strings.Contains(string(data), "/local/") || strings.Contains(string(data), "Chrome") ||
			i == 0 && (len(o.UI) != 0 || slices.Contains(o.Allowed, "done")) ||
			i == 3 && (o.Source != "Paint" || len(o.Previous) != 1 || !strings.Contains(o.Previous[0], "filled") || slices.Contains(o.Allowed, "fill:1")) ||
			i == 5 && (o.Source != "TextEdit" || o.UI[0].State != "filled" || !strings.Contains(o.Previous[0], "Grid on")) {
			return Proposal{}, ErrProposal
		}
		a := Proposal{Kind: expected[i], Revision: o.Revision}
		if i == 1 {
			a.Text = "Hà Nội"
		}
		if model != nil {
			actual, e := model(ctx, r, o)
			if e != nil || actual != a {
				t.Errorf("decision %d: %q, %v", i, actual.Kind, e)
				return Proposal{}, ErrProposal
			}
		}
		return a, nil
	}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	v := waitPhase(t, s, "approval")
	if len(d.switches) != 0 || len(d.bindings) != 0 || !strings.Contains(v.Preview, "Paint") {
		t.Fatal(v)
	}
	approveLive(t, s)
	select {
	case <-s.task.done:
	case <-time.After(160 * time.Second):
		t.Fatal("timeout")
	}
	if v = s.Snapshot(""); v.Phase != "Done" || !slices.Equal(d.switches, []string{"TextEdit", "Paint", "TextEdit"}) ||
		!slices.Equal(d.bindings, []string{"TextEdit", "Paint"}) || d.windows["TextEdit"].reads != 3 || d.windows["Paint"].reads != 2 {
		t.Fatal(v, d.switches, d.bindings)
	}
}
func TestSwitchGuards(t *testing.T) {
	for _, mode := range []string{"revoked", "disabled", "wrong", "stale", "reject-page"} {
		t.Run(mode, func(t *testing.T) {
			s, d, r := switchSetup(t)
			if mode == "disabled" {
				if e := s.SetPreference("chrome", false); e != nil {
					t.Fatal(e)
				}
			}
			d.wrong = mode == "wrong"
			s.Live = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
				a := Proposal{Revision: o.Revision, Kind: "switch:1"}
				if mode == "stale" {
					a.Revision = "old"
				}
				if mode == "disabled" || mode == "reject-page" {
					a.Kind = "switch:3"
				}
				return a, nil
			}
			if _, e := s.Start(r); e != nil {
				t.Fatal(e)
			}
			if mode == "revoked" {
				waitPhase(t, s, "approval")
				if e := s.SetPreference("editor", false); e != nil {
					t.Fatal(e)
				}
				waitPhase(t, s, "Cancelled")
			} else {
				approveLive(t, s)
				if mode == "reject-page" {
					v := waitPhase(t, s, "approval")
					if !strings.Contains(v.Preview, "example.org") {
						t.Fatal(v)
					}
					if e := s.Control(v.ID, "deny", v.Revision, v.Approval); e != nil {
						t.Fatal(e)
					}
				}
				waitPhase(t, s, "Failed")
			}
			if (mode != "wrong" && mode != "reject-page" && len(d.switches) > 0) || mode != "reject-page" && len(d.bindings) > 0 || d.windows["Google Chrome"].reads != 0 {
				t.Fatal(d.switches, d.bindings)
			}
		})
	}
}

func TestChromeRoundTrip(t *testing.T) {
	for _, blank := range []bool{true, false} {
		s, d, r := switchSetup(t)
		d.blank = blank
		r.Prompt = "Mở Chrome, chuyển sang TextEdit rồi quay lại Chrome"
		s.Live = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
			i := len(o.Verified)
			if i == 1 || i == 3 {
				if blank && len(o.UI) > 0 || !blank && (len(o.UI) != 1 || o.UI[0].Label != "Home") {
					return Proposal{}, ErrProposal
				}
			}
			return Proposal{Revision: o.Revision, Kind: []string{"switch:3", "switch:1", "switch:3", "done"}[i]}, nil
		}
		if _, e := s.Start(r); e != nil {
			t.Fatal(e)
		}
		approveLive(t, s)
		expected := 0
		if !blank {
			approveLive(t, s)
			expected = 2
		}
		waitPhase(t, s, "Done")
		if len(d.switches) != 3 || len(d.bindings) != 1+expected/2 || d.windows["Google Chrome"].reads != expected {
			t.Fatal(blank, d.bindings, d.switches)
		}
	}
}

type delayedDesktop struct {
	*switchingDevice
	attempts int
}

func (d *delayedDesktop) BindUI(ctx context.Context, w uicontrol.Window) (uicontrol.Surface, error) {
	d.attempts++
	if d.attempts == 1 {
		return nil, native.ErrUnavailable
	}
	return &delayedSurface{simulation: d.windows[w.Name]}, nil
}

type delayedSurface struct{ *simulation }

func (d *delayedSurface) Observe(ctx context.Context) ([]native.Control, error) {
	if d.reads == 0 {
		d.reads++
		return nil, nil
	}
	return d.simulation.Observe(ctx)
}

func TestSlowApplicationStartup(t *testing.T) {
	s, d, r := switchSetup(t)
	delayed := &delayedDesktop{switchingDevice: d}
	s.Device = delayed
	r.Prompt = "Mở TextEdit và nhập Hà Nội vào ô trống"
	s.Live = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		a := Proposal{Revision: o.Revision, Kind: "switch:1"}
		if len(o.Verified) == 1 {
			if len(o.UI) == 0 {
				return Proposal{}, ErrProposal
			}
			a.Kind = "fill:1"
			a.Text = "Hà Nội"
		} else if len(o.Verified) == 2 {
			a.Kind = "done"
		}
		return a, nil
	}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	approveLive(t, s)
	waitPhase(t, s, "Done")
	if delayed.attempts != 2 || len(d.switches) != 1 || d.windows["TextEdit"].reads != 3 || len(d.windows["TextEdit"].actions) != 1 {
		t.Fatal("replayed action or skipped readback")
	}
}

func TestResumeBeforeFirstDecision(t *testing.T) {
	t.Run("original grants", func(t *testing.T) { testResumeBeforeFirstDecision(t, false) })
	t.Run("changed grants", func(t *testing.T) { testResumeBeforeFirstDecision(t, true) })
}

func testResumeBeforeFirstDecision(t *testing.T, changeGrants bool) {
	s, d, r := switchSetup(t)
	s.Live = func(ctx context.Context, _ Request, o Observation) (Proposal, error) {
		kind := "switch:1"
		if len(o.Verified) > 0 {
			kind = "done"
		}
		return Proposal{Kind: kind, Revision: o.Revision}, nil
	}
	// Pause exactly as Chat minimizes after the first approval.
	var once sync.Once
	s.Emit = func(v Snapshot) {
		if v.Step == 2 && v.Phase == "running" {
			once.Do(func() {
				if err := s.Control(v.ID, "pause", v.Revision, ""); err != nil {
					t.Error(err)
				}
			})
		}
	}
	if _, err := s.Start(r); err != nil {
		t.Fatal(err)
	}
	approveLive(t, s)
	v := waitPhase(t, s, "paused")
	if len(d.switches) != 0 {
		t.Fatal("activated an app before resumption")
	}
	if changeGrants {
		ctx := context.Background()
		p, err := s.DB.ComputerPreferences(ctx)
		if err != nil {
			t.Fatal(err)
		}
		delete(p.Allowed, "editor")
		if err = s.DB.SaveComputerPreferences(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Control(v.ID, "resume", v.Revision, ""); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.task.done:
	case <-time.After(6 * time.Second):
		t.Fatal("did not resume")
	}
	if changeGrants {
		if v := s.Snapshot(""); v.Phase != "Failed" || len(d.switches) > 0 || len(d.bindings) > 0 {
			t.Fatal("stale approval was reused", v, d.switches)
		}
		return
	}
	if v := s.Snapshot(""); v.Phase != "Done" || !slices.Equal(d.switches, []string{"TextEdit"}) {
		t.Fatal(v, d.switches)
	}
}
