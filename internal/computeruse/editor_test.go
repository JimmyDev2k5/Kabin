package computeruse

import (
	"context"
	"errors"
	"kabin/internal/computeruse/native"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type mockEditor struct {
	*fakeDevice
	bindings, focus, closed int
	value                   string
	unavailable             bool
	inject                  func() error
}

func (d *mockEditor) BindBlank(ctx context.Context, allowNew bool) (native.Draft, error) {
	d.bindings++
	if d.unavailable && d.bindings == 1 {
		return nil, native.ErrBlank
	}
	return d, nil
}
func (d *mockEditor) Close()                      { d.closed++ }
func (d *mockEditor) Focus(context.Context) error { d.focus++; return nil }
func (d *mockEditor) Insert(ctx context.Context, prefix, chunk string) error {
	if ctx.Err() != nil || d.focus != 1 || prefix != d.value {
		return native.ErrChanged
	}
	if d.inject != nil {
		if e := d.inject(); e != nil {
			return e
		}
	}
	d.value += chunk
	return nil
}

func TestEditorCommands(t *testing.T) {
	for _, mode := range []string{"local", "blank", "browser", "refuse", "uncertain"} {
		t.Run(mode, func(t *testing.T) {
			s, f, r := setup(t)
			d := &mockEditor{fakeDevice: f, unavailable: mode == "blank"}
			s.Device = d
			want := "Việt 🎉 Nam"
			r.Prompt = "Gõ vào " + native.Editor + ": " + want
			phase := "Done"
			s.Next = func(context.Context, Request, Observation) (Proposal, error) {
				t.Error("literal data reached agent")
				return Proposal{}, ErrProposal
			}
			if mode == "browser" {
				r.Prompt = "Tóm tắt vùng chọn https://example.org/ rồi gõ vào " + native.Editor
				want = "Bản thử 🎉"
				s.Next = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
					if o.Allowed[0] == "write_editor" && (o.Selection != "" || o.Draft != want || !strings.HasPrefix(o.Target, native.Editor)) {
						t.Error("bad editor observation")
					}
					return scripted(ctx, r, o)
				}
			}
			if mode == "refuse" || mode == "uncertain" {
				phase = "Failed"
				if mode == "uncertain" {
					phase = "Interrupted"
				}
				d.inject = func() error {
					if mode == "uncertain" {
						return native.ErrUnconfirmed
					}
					return native.ErrChanged
				}
				want = ""
			}
			if _, err := s.Start(r); err != nil {
				t.Fatal(err)
			}
			if mode == "blank" {
				p := waitPhase(t, s, "paused")
				if err := s.Control(p.ID, "resume", p.Revision, ""); err != nil {
					t.Fatal(err)
				}
			}
			v := waitPhase(t, s, phase)
			if d.calls.Load() != 1 || d.value != want || d.focus != 1 || d.closed != 1 || s.Gate.Ready() == (mode == "uncertain") || want != "" && strings.Contains(v.Message, want) {
				t.Fatalf("%+v %+v", d, v)
			}
		})
	}
}

func TestEditorTakeover(t *testing.T) {
	for _, changed := range []bool{true, false} {
		s, f, r := setup(t)
		d := &mockEditor{fakeDevice: f}
		var calls atomic.Int32
		d.inject = func() error {
			if calls.Add(1) == 1 {
				f.event.Store(native.Takeover)
			}
			return nil
		}
		s.Device = d
		r.Prompt = "Type into " + native.Editor + ": ab🎉défghi"
		if _, e := s.Start(r); e != nil {
			t.Fatal(e)
		}
		v := waitPhase(t, s, "paused")
		time.Sleep(150 * time.Millisecond)
		if calls.Load() != 1 || !s.Gate.Ready() {
			t.Fatal("continued during pause")
		}
		if changed {
			d.value = "manual"
		}
		if err := s.Control(v.ID, "resume", v.Revision, ""); err != nil {
			t.Fatal(err)
		}
		phase, want := "Done", "ab🎉défghi"
		if changed {
			phase, want = "Failed", "manual"
		}
		waitPhase(t, s, phase)
		if d.bindings != 1 || d.value != want {
			t.Fatal("stale target or replay")
		}
	}
}

func TestEditorScope(t *testing.T) {
	s, f, r := setup(t)
	s.Device = &mockEditor{fakeDevice: f}
	s.Next = scripted
	other := "Notepad"
	if native.Editor == other {
		other = "TextEdit"
	}
	for _, q := range []string{
		"Gõ vào " + native.Editor + ": OTP 123456",
		"Gõ vào " + native.Editor + ": Viết nội dung\nThoát",
		"Gõ vào " + native.Editor + ": " + strings.Repeat("x", 257),
		"Gõ vào " + other + ": Viết lời chào",
		"Viết lời chào rồi gõ vào " + other,
		"Soạn tin rồi gửi và gõ vào " + native.Editor,
	} {
		r.Prompt = q
		if _, err := s.Start(r); !errors.Is(err, ErrHelp) {
			t.Fatalf("unexpected acceptance %s %v", q, err)
		}
	}
	r.Explicit = false
	r.Prompt = "Gõ vào " + native.Editor + ": Xin chào"
	if Route(r) != "existing" {
		t.Fatal("implicit write")
	}
	if _, err := s.Start(r); err == nil {
		t.Fatal("implicit write")
	}
}
