package screenai

import (
	"context"
	"os/exec"
)

func selectRegion(ctx context.Context, path string) error {
	err := exec.CommandContext(ctx, "/usr/sbin/screencapture", "-i", "-s", "-x", "-t", "png", path).Run()
	// Escape exits with status 1 without creating an image.
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 {
		return nil
	}
	return err
}
