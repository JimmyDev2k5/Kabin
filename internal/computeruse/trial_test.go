//go:build kabin_acp_trial

package computeruse

import (
	"context"
	"kabin/internal/drivers"
	"os"
	"testing"
	"time"
)

func TestSyntheticTrialBoundary(t *testing.T) {
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	next := SyntheticTrial(m)
	r := Request{Agent: "agy", Explicit: true, Prompt: "ACP demo"}
	for _, o := range []Observation{{Source: "live"}, {File: "personal.txt"}, {Selection: "private"}, {Draft: "secret"}, {Verified: []string{"save"}}} {
		if _, e := next(context.Background(), r, o); e != ErrProfile {
			t.Fatal("live field accepted")
		}
	}
	r.Prompt = "ACP demo client text"
	if _, e := next(context.Background(), r, Observation{}); e != ErrProfile {
		t.Fatal("arbitrary goal")
	}
}
func TestSyntheticTrialChat(t *testing.T) {
	if os.Getenv("KABIN_ACP_SYNTHETIC") != "1" {
		t.Skip("opt-in")
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	s, _, r := setup(t)
	s.Trial = SyntheticTrial(m)
	pad := new(testRecipient)
	s.Recipient = pad.open
	r.Agent = "agy"
	r.Prompt = "ACP demo"
	if _, e = s.Start(r); e != nil {
		t.Fatal(e)
	}
	for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); {
		v := s.Snapshot("")
		if !v.Running {
			if v.Phase != "Done" || pad.text() != "Hello Kabin" {
				t.Fatal(v.Phase, v.Message)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}
