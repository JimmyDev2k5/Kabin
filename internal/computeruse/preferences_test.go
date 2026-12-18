package computeruse

import (
	"context"
	"errors"
	"strings"
	"testing"

	"kabin/internal/computeruse/native"
	"kabin/internal/uicontrol"
)

func TestComputerPreferences(t *testing.T) {
	s, d, r := switchSetup(t)
	s.Live = func(context.Context, Request, Observation) (Proposal, error) {
		t.Error("planner ran before approval")
		return Proposal{}, ErrProposal
	}
	if e := s.SetPreference("editor", false); e != nil {
		t.Fatal(e)
	}
	if e := s.Enable(false); e != nil {
		t.Fatal(e)
	}
	if e := s.Enable(true); e != nil {
		t.Fatal(e)
	}
	app := d.Applications()[0]
	d.front = uicontrol.Window{Key: app.Key, Name: app.Name, Path: app.Path, PID: 42}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	a := waitPhase(t, s, "approval")
	if strings.Contains(strings.Split(a.Preview, "\n")[1], "TextEdit") || len(d.bindings) != 0 {
		t.Fatal("disabled foreground app was disclosed or bound")
	}
	if e := s.Control(a.ID, "deny", a.Revision, a.Approval); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Failed")
}
func TestComputerAutoCodex(t *testing.T) {
	s, _, r := liveSetup(t)
	if !errors.Is(s.SetPreference("autoCodex", true), ErrProfile) || !errors.Is(s.SetPreference("enabled", true), ErrHelp) {
		t.Fatal("unexpected setting accepted")
	}
	r.Agent, r.Model, r.Effort = "other", "chat-model", "high"
	s.Next = func(ctx context.Context, q Request, o Observation) (Proposal, error) {
		if q.Agent != "codex" || q.Model != "gpt-6.2-sol" || q.Effort != "medium" {
			t.Error("missing auto config")
		}
		return s.Live(ctx, q, o)
	}
	if err := s.SetPreference("autoCodex", true); err != nil {
		t.Fatal(err)
	}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	approveLive(t, s)
	waitPhase(t, s, "Done")
	if _, e := s.Start(r); e != nil {
		t.Fatal("request identity changed", e)
	}
}
func TestDiscoveredAppsRequireGrant(t *testing.T) {
	s, d, _ := switchSetup(t)
	if err := s.SetPreference("application:/not/installed", true); !errors.Is(err, native.ErrApplication) {
		t.Fatal(err)
	}
	if err := s.SetPreference("paint", false); err != nil {
		t.Fatal(err)
	}
	p, e := s.DB.ComputerPreferences(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	p.Applications = map[string]string{"/missing/kabin-no-such-app.app": "Studio"}
	found, missing := false, false
	for _, item := range s.AppOptions(p) {
		if item.Key == "paint" {
			found = true
			if item.Allowed {
				t.Fatal("disabled app shown as allowed")
			}
		}
		if item.Name == "Studio" {
			missing = item.Missing && !item.Allowed
		}
		if item.Name == "Studio" && !item.Missing {
			t.Fatal("stale grant")
		}
	}
	if !found || !missing || len(grantedApps(d.Applications(), p)) != 2 {
		t.Fatal("inconsistent app list")
	}
}
