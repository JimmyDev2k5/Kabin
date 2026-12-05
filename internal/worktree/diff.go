package worktree

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// FileDiff represents a modified, added, or deleted file in a worker worktree.
type FileDiff struct {
	FilePath string `json:"filePath"`
	Status   string `json:"status"`
	Patch    string `json:"patch"`
}

// ExtractDiffs runs git status and git diff in wtPath with adaptive backoff on lock/EBUSY.
func ExtractDiffs(ctx context.Context, wtPath string) ([]FileDiff, error) {
	statusOut, err := runGitWithLockRetry(ctx, wtPath, "status", "--porcelain")
	if err != nil {
		return nil, err
	}

	var diffs []FileDiff
	for _, line := range strings.Split(strings.TrimRight(statusOut, "\r\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		code := strings.TrimSpace(line[:2])
		filePath := strings.TrimSpace(line[3:])
		if filePath == "" {
			continue
		}

		var patch string
		if code == "??" {
			patch, _ = runGitWithLockRetry(ctx, wtPath, "diff", "--no-index", "--", "/dev/null", filePath)
		} else {
			patch, _ = runGitWithLockRetry(ctx, wtPath, "diff", "HEAD", "--", filePath)
		}

		diffs = append(diffs, FileDiff{
			FilePath: filePath,
			Status:   code,
			Patch:    patch,
		})
	}
	return diffs, nil
}

// ApplyWorkerDiff stages all changes in wtPath's index, exports a unified patch
// against baseRef, runs git apply --check on targetRepoDir, and applies it (or
// falls back to --3way) without leaving partial edits on failure.
func ApplyWorkerDiff(ctx context.Context, targetRepoDir, wtPath, baseRef string) error {
	if _, err := runGitWithLockRetry(ctx, wtPath, "add", "-A"); err != nil {
		return fmt.Errorf("stage worker changes: %w", err)
	}
	patch, err := runGitWithLockRetry(ctx, wtPath, "diff", "--cached", "--binary", baseRef)
	if err != nil {
		return fmt.Errorf("generate worker patch: %w", err)
	}
	if strings.TrimSpace(patch) == "" {
		return nil
	}

	if err := runGitApply(ctx, targetRepoDir, patch, "--check"); err == nil {
		return runGitApply(ctx, targetRepoDir, patch)
	}

	// Fallback to 3-way apply if clean apply fails due to overlapping edits.
	if err := runGitApply(ctx, targetRepoDir, patch, "--3way"); err != nil {
		return fmt.Errorf("apply worker diff failed (conflict): %w", err)
	}
	return nil
}

func runGitApply(ctx context.Context, dir, patch string, extraArgs ...string) error {
	args := append([]string{"-c", "core.longpaths=true", "apply"}, extraArgs...)
	args = append(args, "-")
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(patch)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func runGitWithLockRetry(ctx context.Context, dir string, args ...string) (string, error) {
	backoffs := []time.Duration{
		150 * time.Millisecond,
		300 * time.Millisecond,
		600 * time.Millisecond,
	}
	var lastErr error
	for i := 0; i <= len(backoffs); i++ {
		out, err := runGit(ctx, dir, nil, args...)
		if err == nil {
			return out, nil
		}
		lastErr = err
		msg := err.Error()
		if !strings.Contains(msg, "index.lock") && !strings.Contains(msg, "EBUSY") {
			// For git diff --no-index, exit code 1 means differences exist; return stdout.
			if len(args) > 1 && args[0] == "diff" && args[1] == "--no-index" && out != "" {
				return out, nil
			}
			return out, err
		}
		if i < len(backoffs) {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoffs[i]):
			}
		}
	}
	return "", lastErr
}
