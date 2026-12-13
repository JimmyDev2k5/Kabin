package worktree

import (
	"context"
	"strings"
)

// ListFiles returns tracked and untracked paths, including ignored outputs.
// NUL delimiters preserve Unicode, spaces, and other characters in filenames.
func ListFiles(ctx context.Context, path string) ([]string, error) {
	out, err := runGitWithLockRetry(ctx, path, "ls-files", "--cached", "--others", "-z")
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}
