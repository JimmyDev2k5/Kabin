//go:build kabin_probe

package computeruse

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"kabin/internal/computeruse/native"
	"kabin/internal/drivers"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Test an off-screen AppKit view with no tap, desktop events or document access.
func TestACPAppKitDraft(t *testing.T) {
	testACP(t, true, attachAppKit)
}
func attachAppKit(t *testing.T, p *testRecipient) {
	exe := filepath.Join(t.TempDir(), "test-view")
	build := exec.Command("clang", "-Wall", "-Werror", "-mmacosx-version-min=13.0", "-framework", "AppKit", "-framework", "ApplicationServices", "-framework", "QuartzCore", "native/testdata/private_pair.m", "-o", exe)
	if b, e := build.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 125*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, exe, "--receive")
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	lines := bufio.NewScanner(out)
	started := false
	t.Cleanup(func() {
		in.Close()
		if started {
			if e := cmd.Wait(); e != nil {
				t.Error(e)
			}
		}
	})
	p.receipt = func(s native.Segment, r *native.Receipt) {
		r.Released = false
		if s.Release == "mouseUp" {
			if started || cmd.Start() != nil {
				return
			}
			started = true
		} else if _, e := fmt.Fprintln(in, int(s.Character)); e != nil {
			return
		}
		r.Released = lines.Scan() && lines.Text() == s.Release
	}
}

func TestScopedCodexAppKitDraft(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("opt-in synthetic AppKit view")
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	s, _, r := setup(t)
	s.Next = Planner(m)
	if s.Next == nil {
		t.Fatal("profile unavailable")
	}
	pad := new(testRecipient)
	attachAppKit(t, pad)
	s.Recipient = pad.open
	r.Prompt = "Type a draft with the exact text Hello Kabin"
	r.Agent = "codex"
	r.Model = "gpt-6.2-sol"
	r.Effort = "medium"
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	for deadline := time.Now().Add(120 * time.Second); time.Now().Before(deadline); {
		v := s.Snapshot("")
		if !v.Running {
			if v.Phase != "Done" || pad.text() != "Hello Kabin" {
				t.Fatalf("stopped at step %d, phase %s", v.Step, v.Phase)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}

// Only launch the hidden test provider, never TextEdit or another user app.
// The actual planner, service, gate and editor segment loop remain in use.
type appKitEditor struct {
	*fakeDevice
	cmd       *exec.Cmd
	in        io.WriteCloser
	replies   *bufio.Scanner
	confirmed string
}

func (d *appKitEditor) BindBlank(context.Context, bool) (native.Draft, error) {
	return d, nil
}
func (d *appKitEditor) Focus(context.Context) error {
	if err := d.cmd.Start(); err != nil {
		return err
	}
	if !d.replies.Scan() || d.replies.Text() != "ready" {
		return native.ErrBlank
	}
	return nil
}
func (d *appKitEditor) Insert(ctx context.Context, before, chunk string) error {
	if before != d.confirmed || ctx.Err() != nil {
		return native.ErrChanged
	}
	if _, err := fmt.Fprintln(d.in, chunk); err != nil || !d.replies.Scan() || d.replies.Text() != before+chunk {
		return native.ErrUnconfirmed
	}
	d.confirmed = d.replies.Text()
	return nil
}
func (d *appKitEditor) Close() {
	d.in.Close()
	if d.cmd.Process != nil {
		_ = d.cmd.Wait()
	}
}
func TestScopedCodexAXEditor(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("opt-in synthetic AX provider")
	}
	exe := filepath.Join(t.TempDir(), "editor-ax")
	build := exec.Command("clang", "-Wall", "-Werror", "-mmacosx-version-min=13.0", "-framework", "AppKit", "-framework", "ApplicationServices", "-framework", "QuartzCore", "native/testdata/editor_ax.m", "-o", exe)
	if b, e := build.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	m, e := drivers.NewManager("", nil)
	if e != nil {
		t.Fatal(e)
	}
	s, f, r := setup(t)
	cmd := exec.Command(exe, "--receive")
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	d := &appKitEditor{fakeDevice: f, cmd: cmd, in: in, replies: bufio.NewScanner(out)}
	s.Device = d
	s.Next = Planner(m)
	r.Agent, r.Model, r.Effort = "codex", "gpt-6.2-sol", "medium"
	r.Prompt = "Viết lại nguyên văn vùng chọn https://example.org/ rồi gõ vào TextEdit"
	if _, e = s.Start(r); e != nil {
		t.Fatal(e)
	}
	for deadline := time.Now().Add(150 * time.Second); time.Now().Before(deadline); {
		if v := s.Snapshot(""); !v.Running {
			if v.Phase != "Done" || d.confirmed != "Một hai ba" || !s.Gate.Ready() {
				t.Fatalf("phase %s, step %d, length %d", v.Phase, v.Step, len(d.confirmed))
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timeout")
}
