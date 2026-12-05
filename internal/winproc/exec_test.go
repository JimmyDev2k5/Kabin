//go:build windows

package winproc

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestSpawnAttachedEcho(t *testing.T) {
	pg, err := NewProcessGroup()
	if err != nil {
		t.Fatalf("NewProcessGroup: %v", err)
	}
	defer pg.Close()

	sp, err := SpawnAttached(context.Background(), "cmd.exe", []string{"/c", "echo", "kabin-ok"}, "", nil, pg)
	if err != nil {
		t.Fatalf("SpawnAttached: %v", err)
	}
	_ = sp.Stdin.Close()

	outBytes, err := io.ReadAll(sp.Stdout)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	_, _ = io.ReadAll(sp.Stderr)

	code, err := sp.Wait()
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(string(outBytes), "kabin-ok") {
		t.Fatalf("expected stdout to contain kabin-ok, got %q", string(outBytes))
	}
}

func TestProcessGroupKillsChildTreeOnClose(t *testing.T) {
	pg, err := NewProcessGroup()
	if err != nil {
		t.Fatalf("NewProcessGroup: %v", err)
	}

	// Spawn cmd.exe which in turn spawns a child ping process sleeping for ~30s.
	sp, err := SpawnAttached(
		context.Background(),
		"cmd.exe",
		[]string{"/c", "ping -n 30 127.0.0.1 >nul"},
		"",
		nil,
		pg,
	)
	if err != nil {
		_ = pg.Close()
		t.Fatalf("SpawnAttached: %v", err)
	}
	_ = sp.Stdin.Close()

	done := make(chan int, 1)
	go func() {
		code, _ := sp.Wait()
		done <- code
	}()

	time.Sleep(150 * time.Millisecond)
	if err := pg.Close(); err != nil {
		t.Fatalf("pg.Close: %v", err)
	}

	select {
	case <-done:
		// Process tree terminated promptly on Job Object close.
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for child process tree termination after Job Object close")
	}
}
