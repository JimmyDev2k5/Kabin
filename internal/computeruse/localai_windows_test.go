package computeruse

import (
	"kabin/internal/computeruse/native"
	"os"
	"strings"
	"testing"
	"time"
)

// Opt-in. Approve only this exact, synthetic three-app plan in a temporary DB.
func TestWindowsWorkflowLive(t *testing.T) {
	if os.Getenv("KABIN_TEST_WORKFLOW") != "1" {
		t.Skip()
	}
	s, _, r := setup(t)
	s.Device = native.System{}
	s.LocalAI = OllamaPlan
	r.Prompt = "Giúp mình tính 24 nhân 7, rồi mở Paint chọn bút chì, rồi mở thư mục Tải xuống"
	snap, err := s.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(210 * time.Second)
	for time.Now().Before(deadline) {
		v := s.Snapshot(snap.ID)
		if !v.Running {
			t.Log(v.Phase, v.Message)
			if v.Phase != "Done" || !strings.Contains(v.Message, "168") || !strings.Contains(v.Message, "bút chì") || !strings.Contains(v.Message, "downloads") {
				t.Fail()
			}
			return
		}
		if v.Phase == "approval" {
			t.Log(v.Preview)
			if v.Preview != "Qwen · Ollama — Kế hoạch trên Windows\n1. Calculator · Tính 24*7\n2. Paint · Chọn bút chì\n3. File Explorer · Mở downloads" {
				t.Fatal("unexpected proposal")
			}
			if err = s.Control(v.ID, "allow", v.Revision, v.Approval); err != nil {
				t.Fatal(err)
			}
		}
		if v.Phase == "paused" {
			t.Fatal("interrupted")
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("workflow timeout")
}
