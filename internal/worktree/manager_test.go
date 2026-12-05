package worktree

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()

	if _, err := runGit(ctx, dir, nil, "init"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if _, err := runGit(ctx, dir, nil, "config", "user.email", "test@kabin.local"); err != nil {
		t.Fatalf("git config email: %v", err)
	}
	if _, err := runGit(ctx, dir, nil, "config", "user.name", "Kabin Test"); err != nil {
		t.Fatalf("git config name: %v", err)
	}
	return dir
}

func TestSnapshotUnbornAndDirtyWorktreeLifecycle(t *testing.T) {
	ctx := context.Background()
	repoDir := initTestGitRepo(t)
	wtRoot := t.TempDir()

	mgr, err := NewManager(wtRoot)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	// 1. Unborn HEAD with an untracked file + allowlist config.
	if err := os.WriteFile(filepath.Join(repoDir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".env.local"), []byte("SECRET=123\n"), 0o644); err != nil {
		t.Fatalf("write .env.local: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".gitignore"), []byte(".env.local\n"), 0o644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, ".kabin.json"), []byte(`{"untrackedAllowlist":[".env.local"]}`), 0o644); err != nil {
		t.Fatalf("write .kabin.json: %v", err)
	}

	baseRef, err := mgr.CreateSnapshotRef(ctx, repoDir, "run-unborn")
	if err != nil {
		t.Fatalf("CreateSnapshotRef (unborn): %v", err)
	}

	wtPath, err := mgr.ProvisionWorktree(ctx, repoDir, baseRef, "a1", "kabin/run-unborn/a1")
	if err != nil {
		t.Fatalf("ProvisionWorktree: %v", err)
	}

	// Verify allowlisted .env.local was copied and main.go exists in worktree.
	if _, err := os.Stat(filepath.Join(wtPath, ".env.local")); err != nil {
		t.Fatalf("expected .env.local in worktree: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wtPath, "main.go")); err != nil {
		t.Fatalf("expected main.go in worktree: %v", err)
	}

	// Worker modifies main.go and creates new.txt inside isolated worktree.
	if err := os.WriteFile(filepath.Join(wtPath, "main.go"), []byte("package main\n// edited by worker\n"), 0o644); err != nil {
		t.Fatalf("edit main.go in worktree: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wtPath, "new.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write new.txt in worktree: %v", err)
	}

	diffs, err := ExtractDiffs(ctx, wtPath)
	if err != nil {
		t.Fatalf("ExtractDiffs: %v", err)
	}
	if len(diffs) != 2 {
		t.Fatalf("expected 2 diffs, got %d (%+v)", len(diffs), diffs)
	}

	// Apply worker diff back to target repoDir.
	if err := ApplyWorkerDiff(ctx, repoDir, wtPath, baseRef); err != nil {
		t.Fatalf("ApplyWorkerDiff: %v", err)
	}
	updatedMain, _ := os.ReadFile(filepath.Join(repoDir, "main.go"))
	if !strings.Contains(string(updatedMain), "edited by worker") {
		t.Fatalf("expected target main.go to contain worker edit, got %q", string(updatedMain))
	}

	// Clean up worktree and test PruneOrphans.
	if err := mgr.RemoveWorktree(ctx, repoDir, wtPath); err != nil {
		t.Fatalf("RemoveWorktree: %v", err)
	}
	orphanDir := filepath.Join(wtRoot, "orphan-dir")
	_ = os.MkdirAll(orphanDir, 0o755)
	if err := mgr.PruneOrphans(ctx, repoDir, map[string]bool{}); err != nil {
		t.Fatalf("PruneOrphans: %v", err)
	}
	if _, err := os.Stat(orphanDir); !os.IsNotExist(err) {
		t.Fatalf("expected orphan dir to be removed")
	}
}
