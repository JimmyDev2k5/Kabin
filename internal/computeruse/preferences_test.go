package computeruse

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kabin/internal/computeruse/native"
)

func TestComputerPreferences(t *testing.T) {
	for _, c := range []struct{ app, prompt string }{
		{"editor", "Mở " + native.Editor},
		{"editor", "Đếm từ vùng chọn " + native.Editor},
		{"editor", "Gõ vào " + native.Editor + ": hello"},
		{"editor", "Lưu hello.txt: hello"},
		{"editor", "Viết lời chào rồi gõ vào " + native.Editor},
		{"editor", "Tóm tắt vùng chọn https://example.org/ rồi gõ vào " + native.Editor},
		{"chrome", "Tóm tắt vùng chọn https://example.org/ rồi gõ vào " + native.Editor},
		{"chrome", "Đếm từ vùng chọn https://example.org/"},
		{"chrome", "Điền ô tìm kiếm https://example.org/ với hello"},
		{"chrome", "Báo cáo QA http://127.0.0.1:43210/ lưu hello.txt"},
		{"editor", "Tra mã QA http://127.0.0.1:43210/ lưu hello.txt"},
	} {
		t.Run(c.app+"/"+c.prompt, func(t *testing.T) {
			s, f, r := setup(t)
			s.PreferLocalCommands = true
			s.Device = &mockEditor{fakeDevice: f}
			s.Next = scripted
			if err := s.SetPreference(c.app, false); err != nil {
				t.Fatal(err)
			}
			if err := s.Enable(false); err != nil {
				t.Fatal(err)
			}
			if err := s.Enable(true); err != nil {
				t.Fatal(err)
			}
			r.Prompt = c.prompt
			if _, e := s.Start(r); e == nil || !strings.Contains(e.Error(), "cài đặt Computer Use") {
				t.Fatalf("unexpected error %v", e)
			}
			if _, e := os.Stat(filepath.Join(s.Directory, "hello.txt")); !os.IsNotExist(e) || f.calls.Load() != 0 || s.Snapshot("") != nil {
				t.Fatal("executed disabled action")
			}
		})
	}
}
func TestComputerAutoCodex(t *testing.T) {
	s, _, r := setup(t)
	if !errors.Is(s.SetPreference("autoCodex", true), ErrProfile) || !errors.Is(s.SetPreference("enabled", true), ErrHelp) {
		t.Fatal("unexpected setting accepted")
	}
	r.Agent, r.Model, r.Effort = "other", "chat-model", "high"
	r.Prompt = "Tóm tắt vùng chọn " + native.Editor
	s.Next = func(ctx context.Context, q Request, o Observation) (Proposal, error) {
		if q.Agent != "codex" || q.Model != "gpt-6.2-sol" || q.Effort != "medium" {
			t.Error("missing auto config")
		}
		return scripted(ctx, q, o)
	}
	if err := s.SetPreference("autoCodex", true); err != nil {
		t.Fatal(err)
	}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	if _, e := s.Start(r); e != nil {
		t.Fatal("request identity changed", e)
	}
}
func TestRevokeTarget(t *testing.T) {
	s, d, r := setup(t)
	d.event.Store(native.Takeover)
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "paused")
	if e := s.SetPreference("chrome", false); e != nil || !s.Snapshot("").Running {
		t.Fatal("unrelated revoke")
	}
	if e := s.SetPreference("editor", false); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Cancelled")
	if d.calls.Load() != 0 {
		t.Fatal("launch after revocation")
	}
}
