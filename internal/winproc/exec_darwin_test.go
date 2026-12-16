package winproc

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestDarwinPipesAndEnv(t *testing.T) {
	group, _ := NewProcessGroup()
	defer group.Close()
	t.Setenv("KABIN_OMIT", "private")
	sp, err := SpawnAttached(t.Context(), "/bin/sh", []string{"-c", `read line; printf '%s' "$line|$1|$KABIN_EXTRA|$KABIN_OMIT"; echo diagnostic >&2; exit 7`, "test", "a b;$HOME"}, t.TempDir(), map[string]string{"KABIN_EXTRA": "ok"}, group, "KABIN_OMIT")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(sp.Stdin, "hello\n")
	sp.Stdin.Close()
	out, _ := io.ReadAll(sp.Stdout)
	diag, _ := io.ReadAll(sp.Stderr)
	if string(out) != "hello|a b;$HOME|ok|" || string(diag) != "diagnostic\n" {
		t.Fatalf("%q %q", out, diag)
	}
	for range 2 {
		if code, err := sp.Wait(); code != 7 || err != nil {
			t.Fatalf("wait: %d %v", code, err)
		}
	}
}

func TestDarwinCancelOneWorkerAndCloseGroup(t *testing.T) {
	group, _ := NewProcessGroup()
	defer group.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sibling, err := SpawnAttached(nil, "/bin/sleep", []string{"30"}, "", nil, group)
	if err != nil {
		t.Fatal(err)
	}
	sp, err := SpawnAttached(ctx, "/bin/sh", []string{"-c", "sleep 30 & echo $!; wait"}, "", nil, group)
	if err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(sp.Stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || pid <= 0 {
		t.Fatal(line, err)
	}
	cancel()
	wait := func(sp *SpawnedProcess) {
		t.Helper()
		done := make(chan struct{})
		go func() { sp.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("process still running")
		}
	}
	wait(sp)
	deadline := time.Now().Add(2 * time.Second)
	for !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		if time.Now().After(deadline) {
			t.Fatal("descendant still running")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(int(sibling.PID), 0); err != nil {
		t.Fatal("cancelled sibling", err)
	}
	if err := group.Close(); err != nil {
		t.Fatal(err)
	}
	wait(sibling)
	if _, err := SpawnAttached(nil, "/usr/bin/true", nil, "", nil, group); !errors.Is(err, os.ErrClosed) {
		t.Fatal(err)
	}
}
