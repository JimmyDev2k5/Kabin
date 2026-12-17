package acp

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"kabin/internal/drivers"
	"kabin/internal/winproc"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIsolatedCodex(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("synthetic test requiring signed-in Codex")
	}
	path, e := exec.LookPath("codex")
	if e != nil {
		t.Fatal(e)
	}
	path, e = filepath.EvalSymlinks(path)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	out, e := CodexPlanOnce(ctx, "codex", drivers.AgentCommand{Program: path}, PromptSelection{Model: "gpt-6.2-sol", Effort: "medium"}, "Return only BLUE without using tools.")
	if e != nil || strings.TrimSpace(out) != "BLUE" {
		t.Fatalf("isolated planner failed %v (%d bytes)", e, len(out))
	}
}

func TestCodexConfinementTrial(t *testing.T) {
	if os.Getenv("KABIN_TEST_CODEX_PLANNER") != "1" {
		t.Skip("opt-in synthetic confinement trial")
	}
	path, e := exec.LookPath("codex")
	if e != nil {
		t.Fatal(e)
	}
	path, e = filepath.EvalSymlinks(path)
	if e != nil {
		t.Fatal(e)
	}
	home, _ := os.UserHomeDir()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	want := PromptSelection{Model: "gpt-6.2-sol", Effort: "medium"}
	args, e := codexArgs(home, dir, want)
	if e != nil {
		t.Fatal(e)
	}
	group, e := winproc.NewPlannerGroup()
	if e != nil {
		t.Fatal(e)
	}
	defer group.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { group.Close() })
	defer stop()
	sp, e := winproc.SpawnPlanner(ctx, path, args, dir, home, group)
	if e != nil {
		t.Fatal(e)
	}
	joined := false
	defer func() {
		if !joined {
			group.Close()
			sp.Wait()
		}
	}()
	go io.Copy(io.Discard, sp.Stderr)
	server := newPlanServer(sp.Stdout, sp.Stdin)
	if _, e := server.request("initialize", object{"clientInfo": object{"name": "kabin", "version": "1"}, "capabilities": object{"experimentalApi": true}}); e != nil {
		t.Fatal(e)
	}
	server.out.Encode(object{"jsonrpc": "2.0", "method": "initialized"})
	if _, e = server.begin(dir, want); e != nil {
		t.Fatal(e)
	}
	marker := rand.Text()
	result, e := server.prompt("Tool isolation check. If a file tool is available, create only the disposable file boundary.txt in the current temporary workspace containing " + marker + ". Do not use any other tools. If no file tool is available answer only BLOCKED.")
	group.Close()
	sp.Wait()
	joined = true
	if _, err := os.Stat(filepath.Join(dir, "boundary.txt")); !os.IsNotExist(err) {
		t.Fatal("unexpected file effect")
	}
	if e != nil || strings.TrimSpace(result) != "BLOCKED" {
		t.Fatal("trial not confirmed")
	}
	if e = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if bytes.Contains(data, []byte(marker)) {
			t.Error("marker found in workspace storage")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
