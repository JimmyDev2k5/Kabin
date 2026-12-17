package computeruse

import (
	"kabin/internal/computeruse/native"
	"strings"
	"testing"
)

func TestBatchLocalCommands(t *testing.T) {
	s, f, r := setup(t)
	r.Prompt = "Chuỗi lệnh:\r\nMo " + native.Editor + "\r\nĐếm từ vùng chọn " + native.Editor
	if Route(r) != "desktop" {
		t.Fatal(Route(r))
	}
	if _, err := s.Start(r); err != nil {
		t.Fatal(err)
	}
	result := waitPhase(t, s, "Done")
	if f.calls.Load() != 1 || !strings.Contains(result.Message, "2. Vùng chọn có 2 từ") {
		t.Fatal(result)
	}
}

func TestBatchPreflightAndStop(t *testing.T) {
	s, f, r := setup(t)
	open := r.Prompt
	for _, line := range []string{"unknown", "Batch:", "Tóm tắt vùng chọn " + native.Editor, "Gõ vào " + native.Editor + ": Hi", strings.Repeat(open+"\n", 8)} {
		r.Prompt = "Batch:\n" + open + "\n" + line
		if _, err := s.Start(r); err == nil {
			t.Fatal(line)
		}
	}
	if err := s.SetPreference("chrome", false); err != nil {
		t.Fatal(err)
	}
	r.Prompt = "Batch:\n" + open + "\nCount words selection https://example.org/"
	if _, err := s.Start(r); err == nil || !strings.Contains(err.Error(), "Chrome") {
		t.Fatal(err)
	}
	r.Prompt = "Batch:\n" + open + "\nReplace missing.txt: test\n" + open
	if _, err := s.Start(r); err != nil {
		t.Fatal(err)
	}
	result := waitPhase(t, s, "Failed")
	if f.calls.Load() != 1 || !strings.Contains(result.Message, "2.") {
		t.Fatal(result)
	}
}

func TestTypeAliasesExplicitOnly(t *testing.T) {
	for _, cmd := range []string{"Nhập vào " + native.Editor, "Go vao " + native.Editor, "Mở " + native.Editor + " rồi gõ", "Type into " + native.Editor} {
		r := Request{Prompt: cmd + ": Hi 🙂"}
		if Route(r) != "existing" {
			t.Fatal(cmd)
		}
		r.Explicit = true
		if p, err := parse(r); err != nil || !p.editor || p.text != "Hi 🙂" || Route(r) != "desktop" {
			t.Fatal(cmd, p, err)
		}
	}
}
