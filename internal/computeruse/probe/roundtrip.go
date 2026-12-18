package probe

// This fixed, opt-in diagnostic uses the packaged helper and the production
// control loop. No separate test application gets OS permissions.
import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"kabin/internal/computeruse"
	"kabin/internal/computeruse/helper"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"kabin/internal/drivers"
	"kabin/internal/store"
	"kabin/internal/uicontrol"
)

const (
	editor     = native.Editor
	calculator = "/System/Applications/Calculator.app"
	line       = "Kabin kiểm thử chuyển ứng dụng – Hà Nội"
	goal       = "Mở " + editor + ", nhập nguyên văn “" + line + "” vào vùng soạn thảo trống, chuyển sang Calculator rồi quay lại " + editor + " và dừng. Không lưu."
)

// Never include the user's previous foreground app in the probe.
type testDesktop struct{ *helper.Device }

func (d testDesktop) Foreground(ctx context.Context) (uicontrol.Window, error) {
	w, e := d.Device.Foreground(ctx)
	if e == nil && w.Key != "notepad" && w.Key != "editor" && w.Key != "calculator" && w.Path != calculator {
		return uicontrol.Window{}, native.ErrUnavailable
	}
	return w, e
}

func runRoundTrip() error {
	device := testDesktop{new(helper.Device)}
	defer device.Shutdown()
	ax, ready, e := device.Status()
	if e != nil {
		return e
	}
	if !ax {
		return errors.New("Cần bật Trợ năng cho Kabin Computer Use.")
	}
	if !ready {
		return native.ErrUnavailable
	}
	if !confirmTest(goal) {
		return context.Canceled
	}
	dir, e := os.MkdirTemp("", "kabin-switch-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	db, e := store.Open(filepath.Join(dir, "probe.db"))
	if e != nil {
		return e
	}
	defer db.Close()
	gen, e := db.Generation(context.Background())
	if e != nil {
		return e
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		return e
	}
	next := computeruse.Planner(m)
	useCodex := next != nil
	if !useCodex {
		next = computeruse.OllamaUI
	}
	key := make([]byte, 32)
	rand.Read(key)

	s := computeruse.Service{DB: db, Key: key, Gate: control.New(db, key), Device: device, Live: computeruse.OllamaUI}
	check := checkedPlanner(device, next, goal, line)
	if e = grantTestApps(&s, device); e != nil {
		return e
	}
	r := computeruse.Request{ID: rand.Text(), Generation: gen, Explicit: true, Prompt: goal}
	if useCodex {
		s.Next = check
		r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	} else {
		s.Live = check
	}
	snap, e := s.Start(r)
	if e != nil {
		return e
	}
	defer s.StopFor("")
	deadline := time.Now().Add(3 * time.Minute)
	approved := false
	for time.Now().Before(deadline) {
		v := s.Snapshot(snap.ID)
		if v == nil {
			return errors.New("lost task")
		}
		if v.Phase == "approval" {
			if approved || !strings.Contains(v.Preview, goal) || !strings.Contains(v.Preview, editor+", Calculator") {
				return errors.New("unexpected approval")
			}
			if e = s.Control(v.ID, "allow", v.Revision, v.Approval); e != nil {
				return e
			}
			approved = true
		}
		if v.Phase == "paused" {
			return errors.New("input detected, stopped")
		}
		if !v.Running {
			if !approved || v.Phase != "Done" || !s.Gate.Ready() {
				return fmt.Errorf("%s step %d: %s", v.Phase, v.Step, v.Message)
			}
			return nil
		}
		time.Sleep(40 * time.Millisecond)
	}
	return context.DeadlineExceeded
}

func grantTestApps(s *computeruse.Service, device testDesktop) error {
	if e := s.Enable(true); e != nil {
		return e
	}
	for _, app := range device.Applications() {
		if app.Name == editor || app.Name == "Calculator" {
			if e := s.SetPreference(app.Key, true); e != nil {
				return e
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if e := s.GrantApplication(calculator); e != nil {
			return e
		}
	}
	return nil
}

func checkedPlanner(device testDesktop, next computeruse.NextStep, expectedGoal, expectedText string) computeruse.NextStep {
	// Validate the real model's output. Never supply a replacement action.
	return func(ctx context.Context, r computeruse.Request, o computeruse.Observation) (computeruse.Proposal, error) {
		var empty computeruse.Proposal
		if r.Prompt != expectedGoal || r.Conversation != "" || !r.Explicit {
			return empty, computeruse.ErrProposal
		}
		i := len(o.Verified)
		expected := []string{"", editor, editor, "Calculator", editor}
		if len(o.Apps) != 2 || o.Apps[0].Name != editor || o.Apps[1].Name != "Calculator" || i >= len(expected) || o.Source != expected[i] {
			return empty, computeruse.ErrProposal
		}
		fmt.Printf("verified=%d source=%q controls=%d\n", i, o.Source, len(o.UI))
		if i > 0 {
			w, err := device.Foreground(ctx)
			if err != nil || (i == 3 && w.Path != calculator && w.Key != "calculator") || (i != 3 && w.Key != "editor" && w.Key != "notepad") || len(o.UI) == 0 {
				return empty, native.ErrChanged
			}
			fmt.Printf("foreground=%s pid=%d\n", w.Name, w.PID)
		}
		if i == 1 {
			if err := device.CheckBlank(ctx); err != nil {
				return empty, err
			}
		}
		if i == 2 || i == 4 {
			text, err := device.InspectDocument()
			if err != nil || text != expectedText {
				return empty, errors.New("Document readback mismatch")
			}
			fmt.Println("exact UTF-8 readback OK")
		}
		a, err := next(ctx, r, o)
		if err != nil {
			return empty, err
		}
		fmt.Printf("AI chose %s\n", a.Kind)
		switch i {
		case 0, 3:
			if a.Kind != "switch:1" {
				return empty, computeruse.ErrProposal
			}
		case 1:
			valid := false
			for _, c := range o.UI {
				if c.Role == "textbox" && c.State == "empty" && c.Action == "fill" && a.Kind == fmt.Sprintf("fill:%d", c.ID) && a.Text == expectedText {
					valid = true
				}
			}
			if !valid {
				return empty, computeruse.ErrProposal
			}
		case 2:
			if a.Kind != "switch:2" {
				return empty, computeruse.ErrProposal
			}
		case 4:
			if a.Kind != "done" {
				return empty, computeruse.ErrProposal
			}
		}
		return a, nil
	}
}
