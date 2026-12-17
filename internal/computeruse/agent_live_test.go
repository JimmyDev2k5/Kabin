//go:build kabin_probe

package computeruse

import (
	"context"
	"kabin/internal/acp"
	"kabin/internal/drivers"
	"os"
	"strings"
	"testing"
	"time"
)

func TestACPTestSelection(t *testing.T) {
	testACP(t, false, nil)
}
func TestACPTestDraft(t *testing.T) {
	testACP(t, true, nil)
}
func testACP(t *testing.T, draft bool, attach func(*testing.T, *testRecipient)) {
	if os.Getenv("KABIN_ACP_SYNTHETIC") != "1" {
		t.Skip("requires explicit synthetic trial")
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	cmd, e := m.LaunchCommand("agy")
	if e != nil {
		t.Fatal(e)
	}
	cmd.Args = []string{"acp", "--sandbox", "--disable-telemetry", "--include-default-customizations=false"}
	s, _, r := setup(t)
	r.Agent = "agy"
	r.Model = "gemini-4-neon"
	r.Effort = "high"
	r.Prompt = "Count words from selection https://example.org/"
	pad := new(testRecipient)
	if draft {
		if attach != nil {
			attach(t, pad)
		}
		s.Recipient = pad.open
		r.Prompt = "Write a test draft by typing the exact text Hello Kabin"
	}
	s.Next = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		a, e := decide(ctx, r, o, cmd, acp.SyntheticPlanOnce)
		t.Log("action", a.Kind, e)
		return a, e
	}
	if _, e = s.Start(r); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		v := s.Snapshot("")
		if v != nil && !v.Running {
			if v.Phase != "Done" || draft && pad.text() != "Hello Kabin" || !draft && !strings.Contains(v.Message, "3 từ") {
				t.Fatal(v.Phase, v.Message)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}
