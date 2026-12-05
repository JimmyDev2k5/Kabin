package acp

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClientFramingOver64KBAndDiagQuarantine(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	defer inR.Close()
	defer inW.Close()
	defer outR.Close()
	defer outW.Close()

	var diags []string
	var updates []SessionUpdateParams
	var mu sync.Mutex

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := NewClient(
		ctx,
		"run-1",
		"agent-1",
		inW,
		outR,
		nil,
		func(u SessionUpdateParams) {
			mu.Lock()
			updates = append(updates, u)
			mu.Unlock()
		},
		func(line string) {
			mu.Lock()
			diags = append(diags, line)
			mu.Unlock()
		},
	)

	// Drain client writes in background.
	go func() {
		_, _ = io.Copy(io.Discard, inR)
	}()

	largeText := strings.Repeat("x", 96*1024)
	largeUpdate, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  "session/update",
		"params": map[string]any{
			"sessionId": "s1",
			"update":    map[string]string{"text": largeText},
		},
	})

	go func() {
		_, _ = outW.Write([]byte("Startup banner non-json\r\n"))
		_, _ = outW.Write(append(largeUpdate, '\r', '\n'))
		_ = outW.Close()
	}()

	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for client.Done")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(diags) != 1 || diags[0] != "Startup banner non-json" {
		t.Fatalf("expected 1 quarantined diag line, got %v", diags)
	}
	if len(updates) != 1 {
		t.Fatalf("expected 1 large update (>64KB), got %d", len(updates))
	}
}

func TestPermissionBrokerCancelUnblocksAndPathConfinement(t *testing.T) {
	wtRoot := t.TempDir()
	_ = os.MkdirAll(filepath.Join(wtRoot, ".git", "hooks"), 0o755)

	prompted := make(chan PendingPermission, 1)
	broker := NewPermissionBroker(wtRoot, PresetWorktreeEdits, func(p PendingPermission) {
		prompted <- p
	})

	// 1. Safe worktree edit is auto-approved under PresetWorktreeEdits.
	dec, err := broker.EvaluateOrRequest(context.Background(), PendingPermission{
		ID:         "p-safe",
		ToolClass:  "file_write",
		TargetPath: filepath.Join(wtRoot, "src", "main.go"),
	})
	if err != nil || dec != DecisionAllowOnce {
		t.Fatalf("expected AllowOnce for safe worktree path, got %q (err=%v)", dec, err)
	}

	// 2. Path traversal and .git edits are denied even under PresetWorktreeEdits.
	for _, bad := range []string{
		filepath.Join(wtRoot, "..", "escape.txt"),
		filepath.Join(wtRoot, ".git", "hooks", "pre-commit"),
		filepath.Join(wtRoot, ".gitmodules"),
	} {
		dec, err := broker.EvaluateOrRequest(context.Background(), PendingPermission{
			ID:         "p-bad",
			ToolClass:  "file_write",
			TargetPath: bad,
		})
		if err != nil || dec != DecisionDeny {
			t.Fatalf("expected Deny for unsafe path %q, got %q (err=%v)", bad, dec, err)
		}
	}

	// 3. Shell execution is never auto-approved and unblocks cleanly on CancelRun.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := broker.EvaluateOrRequest(ctx, PendingPermission{
			ID:        "p-shell",
			ToolClass: "shell_exec",
			Command:   "rm -rf /",
		})
		done <- err
	}()

	select {
	case <-prompted:
	case <-time.After(2 * time.Second):
		t.Fatal("expected shell_exec to trigger permission prompt")
	}

	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected context cancellation error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("permission wait did not unblock on context cancel")
	}
}
