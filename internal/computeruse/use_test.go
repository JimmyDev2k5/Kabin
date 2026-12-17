package computeruse

import (
	"context"
	"kabin/internal/computeruse/native"
	"strings"
	"testing"
)

type desktopFixture struct {
	*fakeDevice
	document string
	calls    []string
	binding  string
}

func (f *desktopFixture) InspectDocument() (string, error) {
	f.calls = append(f.calls, "read_document")
	return f.document, nil
}
func (f *desktopFixture) SearchField(ctx context.Context, run, binding, site, verb, value string) error {
	if binding == "" || f.binding != "" && f.binding != binding || site != "https://example.org/" || verb != "fill" && value != "" {
		return ErrHelp
	}
	f.binding = binding
	f.calls = append(f.calls, verb+value)
	return nil
}
func TestDocumentScope(t *testing.T) {
	for _, secret := range []bool{true, false} {
		s, d, r := setup(t)
		f := &desktopFixture{fakeDevice: d, document: "Ví dụ"}
		if secret {
			f.document = "Mã xác minh 138624"
		}
		s.Device = f
		s.PreferLocalCommands = true
		r.Prompt = "Tóm tắt tài liệu đang mở trong " + native.Editor
		s.Next = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
			if o.Selection != "" && (secret || o.Allowed[0] != "compose") {
				t.Error("data outside compose")
			}
			return scripted(ctx, r, o)
		}
		if _, e := s.Start(r); e != nil {
			t.Fatal(e)
		}
		phase := "Done"
		if secret {
			phase = "Failed"
		}
		v := waitPhase(t, s, phase)
		if d.calls.Load() != 0 || len(f.calls) != 1 || strings.Contains(v.Message, f.document) {
			t.Fatal("readback")
		}
	}
}
func TestSearchAction(t *testing.T) {
	for _, mode := range []string{"allow", "deny", "stop", "agent"} {
		t.Run(mode, func(t *testing.T) {
			s, d, r := setup(t)
			f := &desktopFixture{fakeDevice: d}
			s.Web = f
			r.Prompt = "Điền ô tìm kiếm https://example.org/ với Việt Nam"
			expected := "Việt Nam"
			if mode == "agent" {
				s.Next = scripted
				r.Prompt = "Soạn từ khóa cho du lịch và điền ô tìm kiếm https://example.org/"
				expected = "Bản thử 🎉"
			}
			if _, e := s.Start(r); e != nil {
				t.Fatal(e)
			}
			a := waitPhase(t, s, "approval")
			if !strings.Contains(a.Preview, expected) || strings.Join(f.calls, ",") != "inspect" {
				t.Fatal("early text released")
			}
			decision := mode
			if mode == "agent" {
				decision = "allow"
			}
			if e := s.Control(a.ID, decision, a.Revision, a.Approval); e != nil {
				t.Fatal(e)
			}
			phase := "Done"
			calls := "inspect,focus,fill" + expected
			if mode == "deny" {
				phase = "Failed"
				calls = "inspect"
			}
			if mode == "stop" {
				phase = "Cancelled"
				calls = "inspect"
			}
			waitPhase(t, s, phase)
			if strings.Join(f.calls, ",") != calls {
				t.Fatal(f.calls)
			}
		})
	}
}
func TestRefuseUnrequestedInspection(t *testing.T) {
	for _, text := range []string{"Tóm tắt tài liệu đang mở trong Chrome", "Tóm tắt vùng chọn và tài liệu đang mở trong " + native.Editor, "Điền ô tìm kiếm https://user@example.org/ với abc", "Điền ô tìm kiếm https://example.org/ với OTP 12345"} {
		r := Request{Explicit: true, Prompt: text}
		if _, e := parse(r); e == nil {
			t.Fatal("unsafe local action", text)
		}
		if _, e := scopeFor(r, plan{}); e == nil {
			t.Fatal("unsafe agent action", text)
		}
	}
}

func TestLocalFocusedDocument(t *testing.T) {
	s, d, r := setup(t)
	f := &desktopFixture{fakeDevice: d, document: "Một hai ba"}
	s.Device = f
	r.Prompt = "Đếm từ tài liệu đang mở trong " + native.Editor
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	v := waitPhase(t, s, "Done")
	if !strings.Contains(v.Message, "Tài liệu có 3 từ") || d.calls.Load() != 0 {
		t.Fatal(v.Message)
	}
}
