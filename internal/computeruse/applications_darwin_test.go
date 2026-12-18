package computeruse

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"kabin/internal/computeruse/helper"
	"kabin/internal/computeruse/native"
	"kabin/internal/drivers"
	"kabin/internal/store"
)

// Exercise installed macOS bundles and the real settings/launcher filter.
// This test uses its own preferences and never launches an app.
func TestLocalApplicationGrant(t *testing.T) {
	ctx := context.Background()
	s, _, _ := setup(t)
	s.Device = new(helper.Device)
	if err := s.DB.SaveComputerPreferences(ctx, store.ComputerPreferences{Allowed: map[string]bool{}}); err != nil {
		t.Fatal(err)
	}
	const path = "/System/Applications/Calculator.app"
	before, e := s.DB.ComputerPreferences(ctx)
	if e != nil {
		t.Fatal(e)
	}
	options := s.AppOptions(before)
	t.Logf("%d app entries discovered on macOS", len(options))
	keys := map[string]string{}
	for _, app := range options {
		if app.Allowed || app.Missing {
			t.Fatal("unrequested permission on fresh install")
		}
		if app.Name == "TextEdit" || app.Path == path {
			keys[app.Name] = app.Key
		}
	}
	if len(keys) != 2 {
		t.Fatal("missing installed app", keys)
	}
	for _, key := range keys {
		if e = s.SetPreference(key, true); e != nil {
			t.Fatal(e)
		}
	}
	for _, bad := range []string{"/System/Applications/Utilities/Terminal.app", "/bin/echo", path + " --args", "Calculator.app"} {
		if e = s.GrantApplication(bad); e == nil {
			t.Fatal("unsafe grant", bad)
		}
	}
	for _, count := range []int{2, 1, 0} {
		p, e := s.DB.ComputerPreferences(ctx)
		if e != nil {
			t.Fatal(e)
		}
		apps := grantedApps(s.installed(), p)
		if len(apps) != count {
			t.Fatalf("expected %d available to AI, got %d", count, len(apps))
		}
		visible := map[string]bool{}
		for _, app := range s.AppOptions(p) {
			if app.Allowed {
				visible[app.Path] = true
			}
		}
		if len(visible) != count {
			t.Fatal("settings and launcher disagree")
		}
		for _, app := range apps {
			if !visible[app.Path] {
				t.Fatal("unlisted app exposed to planner")
			}
		}
		if count > 0 {
			if e = s.SetPreference(keys[apps[count-1].Name], false); e != nil {
				t.Fatal(e)
			}
		}
	}
}

// Use the installed bundles for authorization, but only synthetic windows for
// the opt-in model test. The packaged diagnostic covers real AX interactions.
type simulatedMac struct{ *switchingDevice }

func (simulatedMac) Applications() []native.Application {
	return native.System{}.Applications()
}

func TestCodexSimulatedMacRoundTrip(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("requires a live Codex planner")
	}
	s, d, r := switchSetup(t)
	s.Device = simulatedMac{d}
	d.windows["Calculator"] = &simulation{views: [][]native.Control{{{Label: "7", Role: "button", Action: "click"}}}}
	if err := s.DB.SaveComputerPreferences(context.Background(), store.ComputerPreferences{Allowed: map[string]bool{}}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/System/Applications/TextEdit.app", "/System/Applications/Calculator.app"} {
		if err := s.GrantApplication(path); err != nil {
			t.Fatal(err)
		}
	}
	manager, err := drivers.NewManager("", nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Next = Planner(manager)
	if s.Next == nil {
		t.Fatal(ErrProfile)
	}
	const line = "Kabin kiểm thử chuyển ứng dụng – Hà Nội"
	r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	r.Prompt = "Mở TextEdit, nhập nguyên văn “" + line + "” vào vùng soạn thảo trống, chuyển sang Calculator rồi quay lại TextEdit và dừng. Không lưu."
	if _, err := s.Start(r); err != nil {
		t.Fatal(err)
	}
	approveLive(t, s)
	select {
	case <-s.task.done:
	case <-time.After(160 * time.Second):
		t.Fatal("timeout")
	}
	editor, calc := d.windows["TextEdit"], d.windows["Calculator"]
	if v := s.Snapshot(""); v.Phase != "Done" || !slices.Equal(d.switches, []string{"TextEdit", "Calculator", "TextEdit"}) ||
		!slices.Equal(d.bindings, []string{"TextEdit", "Calculator"}) || !slices.Equal(editor.actions, []string{"fill Text area " + line}) ||
		editor.reads != 3 || calc.reads != 1 || len(calc.actions) != 0 {
		t.Fatal(v, d.switches, d.bindings, editor.actions, calc.actions, editor.reads, calc.reads)
	}
}
