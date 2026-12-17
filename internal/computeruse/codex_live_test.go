package computeruse

import (
	"kabin/internal/drivers"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScopedCodexChat(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("requires signed-in Codex and synthetic fixture")
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	s, d, r := setup(t)
	s.PreferLocalCommands = true
	s.Next = Planner(m)
	if s.Next == nil {
		t.Fatal("unsupported configuration")
	}
	r.Agent = "codex"
	r.Model = "gpt-6.2-sol"
	r.Effort = "medium"
	r.Prompt = "Viết lại nguyên văn vùng chọn https://example.org/ rồi lưu tin.txt và mở TextEdit"
	if _, e = s.Start(r); e != nil {
		t.Fatal(e)
	}
	for deadline := time.Now().Add(120 * time.Second); time.Now().Before(deadline); {
		v := s.Snapshot("")
		if !v.Running {
			data, _ := os.ReadFile(filepath.Join(s.Directory, "tin.txt"))
			if v.Phase != "Done" || strings.TrimSpace(string(data)) != "Một hai ba" || d.calls.Load() != 1 {
				t.Fatalf("phase %s, step %d, opened %d, file length %d", v.Phase, v.Step, d.calls.Load(), len(data))
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestScopedCodexEditor(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("opt-in synthetic editor")
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	s, f, r := setup(t)
	d := &mockEditor{fakeDevice: f}
	s.Device = d
	s.Next = Planner(m)
	r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	r.Prompt = "Viết đúng hai từ Hello Kabin rồi gõ vào TextEdit"
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	for deadline := time.Now().Add(120 * time.Second); time.Now().Before(deadline); {
		if v := s.Snapshot(""); !v.Running {
			if v.Phase != "Done" || d.value != "Hello Kabin" || d.focus != 1 {
				t.Fatalf("phase %s, step %d, length %d", v.Phase, v.Step, len(d.value))
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}
