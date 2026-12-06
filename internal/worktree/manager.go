package worktree

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type kabinRepoConfig struct {
	UntrackedAllowlist []string `json:"untrackedAllowlist"`
}

// Manager manages isolated git worktrees under %LOCALAPPDATA%\Kabin\wt.
type Manager struct {
	wtRoot string
}

// DefaultWorktreeRoot returns %LOCALAPPDATA%\Kabin\wt.
func DefaultWorktreeRoot() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		cfg, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve local app data dir: %w", err)
		}
		base = cfg
	}
	return filepath.Join(base, "Kabin", "wt"), nil
}

// NewManager creates a worktree Manager rooted at wtRoot (or DefaultWorktreeRoot).
func NewManager(wtRoot string) (*Manager, error) {
	if wtRoot == "" {
		r, err := DefaultWorktreeRoot()
		if err != nil {
			return nil, err
		}
		wtRoot = r
	}
	if err := os.MkdirAll(wtRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create worktree root: %w", err)
	}
	return &Manager{wtRoot: wtRoot}, nil
}

// Root returns the base directory where worktrees are placed.
func (m *Manager) Root() string {
	return m.wtRoot
}

// VerifyConversationWorktree checks an existing binding before Kabin starts a process in it.
func (m *Manager) VerifyConversationWorktree(ctx context.Context, repoDir, baseRef, path, branch string) error {
	root, rootErr := filepath.EvalSymlinks(m.wtRoot)
	resolved, pathErr := filepath.EvalSymlinks(path)
	if rootErr != nil || pathErr != nil {
		return fmt.Errorf("saved worktree is missing")
	}
	if rel, err := filepath.Rel(root, resolved); err != nil || !filepath.IsLocal(rel) || filepath.Dir(rel) != "." || rel == "." {
		return fmt.Errorf("saved worktree is outside the Kabin workspace")
	}
	repoGit, err := runGit(ctx, repoDir, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return fmt.Errorf("project repository is unavailable")
	}
	workerGit, err := runGit(ctx, resolved, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || filepath.Clean(strings.TrimSpace(repoGit)) != filepath.Clean(strings.TrimSpace(workerGit)) {
		return fmt.Errorf("saved worktree belongs to a different repository")
	}
	actual, err := runGit(ctx, resolved, nil, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || strings.TrimSpace(actual) != "refs/heads/"+branch {
		return fmt.Errorf("saved worktree branch has changed")
	}
	if _, err := runGit(ctx, resolved, nil, "merge-base", "--is-ancestor", baseRef, "HEAD"); err != nil {
		return fmt.Errorf("saved worktree no longer matches its base snapshot")
	}
	return nil
}

// CreateSnapshotRef captures tracked and untracked (non-ignored) working-tree
// changes using a temporary GIT_INDEX_FILE without altering the user's index,
// and pins the commit at refs/kabin/base/<runID>.
func (m *Manager) CreateSnapshotRef(ctx context.Context, repoDir, runID string) (string, error) {
	tmpIdxFile, err := os.CreateTemp("", "kabin-idx-*")
	if err != nil {
		return "", fmt.Errorf("create temp git index: %w", err)
	}
	tmpIdxPath := tmpIdxFile.Name()
	_ = tmpIdxFile.Close()
	_ = os.Remove(tmpIdxPath) // git expects non-existent or valid index file
	defer os.Remove(tmpIdxPath)

	env := append(os.Environ(), "GIT_INDEX_FILE="+tmpIdxPath)

	// Seed temp index from HEAD if HEAD exists (handles unborn HEAD gracefully).
	hasHead := false
	if _, err := runGit(ctx, repoDir, nil, "rev-parse", "--verify", "HEAD"); err == nil {
		hasHead = true
		if _, err := runGit(ctx, repoDir, env, "read-tree", "HEAD"); err != nil {
			return "", fmt.Errorf("read-tree HEAD: %w", err)
		}
	}

	if _, err := runGit(ctx, repoDir, env, "add", "-A"); err != nil {
		return "", fmt.Errorf("git add -A in temp index: %w", err)
	}

	treeOut, err := runGit(ctx, repoDir, env, "write-tree")
	if err != nil {
		return "", fmt.Errorf("git write-tree: %w", err)
	}
	treeHash := strings.TrimSpace(treeOut)

	commitArgs := []string{"commit-tree", treeHash, "-m", "kabin snapshot " + runID}
	if hasHead {
		commitArgs = append(commitArgs, "-p", "HEAD")
	}
	commitOut, err := runGit(ctx, repoDir, env, commitArgs...)
	if err != nil {
		return "", fmt.Errorf("git commit-tree: %w", err)
	}
	commitHash := strings.TrimSpace(commitOut)

	refName := "refs/kabin/base/" + runID
	if _, err := runGit(ctx, repoDir, nil, "update-ref", refName, commitHash); err != nil {
		return "", fmt.Errorf("pin snapshot ref: %w", err)
	}
	return refName, nil
}

// ProvisionWorktree creates an isolated git worktree at <wtRoot>/<shortID>
// branched from baseRef, and copies allowlisted untracked files from .kabin.json.
func (m *Manager) ProvisionWorktree(ctx context.Context, repoDir, baseRef, shortID, branchName string) (string, error) {
	wtPath := filepath.Join(m.wtRoot, shortID)
	if _, err := runGit(ctx, repoDir, nil, "worktree", "add", "-b", branchName, wtPath, baseRef); err != nil {
		return "", fmt.Errorf("git worktree add: %w", err)
	}

	if err := copyAllowlistedFiles(repoDir, wtPath); err != nil {
		_ = m.RemoveWorktree(ctx, repoDir, wtPath)
		return "", fmt.Errorf("copy allowlisted untracked files: %w", err)
	}
	return wtPath, nil
}

// RemoveWorktree removes wtPath with a 5x retry-backoff loop for Windows EBUSY locks.
func (m *Manager) RemoveWorktree(ctx context.Context, repoDir, wtPath string) error {
	backoffs := []time.Duration{
		300 * time.Millisecond,
		500 * time.Millisecond,
		700 * time.Millisecond,
		1000 * time.Millisecond,
		1000 * time.Millisecond,
	}

	var lastErr error
	for i, wait := range backoffs {
		if _, err := runGit(ctx, repoDir, nil, "worktree", "remove", "--force", wtPath); err == nil {
			lastErr = nil
			break
		} else {
			lastErr = err
		}
		if i < len(backoffs)-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
	}

	if lastErr != nil {
		if rmErr := os.RemoveAll(wtPath); rmErr != nil {
			return fmt.Errorf("remove worktree %q: git err=%v; os err=%w", wtPath, lastErr, rmErr)
		}
	}
	_, _ = runGit(ctx, repoDir, nil, "worktree", "prune")
	return nil
}

// PruneOrphans removes any directories in wtRoot not present in activePaths.
func (m *Manager) PruneOrphans(ctx context.Context, repoDir string, activePaths map[string]bool) error {
	entries, err := os.ReadDir(m.wtRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		full := filepath.Join(m.wtRoot, entry.Name())
		if !activePaths[full] {
			_ = os.RemoveAll(full)
		}
	}
	if repoDir != "" {
		_, _ = runGit(ctx, repoDir, nil, "worktree", "prune")
	}
	return nil
}

func copyAllowlistedFiles(repoDir, wtPath string) error {
	cfgPath := filepath.Join(repoDir, ".kabin.json")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var cfg kabinRepoConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse .kabin.json: %w", err)
	}

	absRepo, err := filepath.Abs(repoDir)
	if err != nil {
		return err
	}
	for _, rel := range cfg.UntrackedAllowlist {
		clean := filepath.Clean(rel)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			continue
		}
		src := filepath.Join(absRepo, clean)
		dst := filepath.Join(wtPath, clean)
		info, err := os.Stat(src)
		if err != nil || info.IsDir() {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := copyFile(src, dst, info.Mode()); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func runGit(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	fullArgs := append([]string{"-c", "core.longpaths=true"}, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
