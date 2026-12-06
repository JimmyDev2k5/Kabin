//go:build windows

package drivers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kabin/internal/winproc"
)

func updateMethod(spec AdapterSpec, binary string) string {
	path := strings.ToLower(filepath.ToSlash(binary))
	if spec.ID == "codex" && strings.Contains(path, "/windowsapps/") {
		return "store"
	}
	if spec.NPMUpdate != "" {
		if !strings.EqualFold(filepath.Ext(binary), ".cmd") {
			return "guide"
		}
		file := filepath.Join(filepath.Dir(binary), "node_modules", filepath.FromSlash(spec.NPMUpdate), "package.json")
		raw, err := os.ReadFile(file)
		var pkg struct{ Name string }
		if err == nil && json.Unmarshal(raw, &pkg) == nil && pkg.Name == spec.NPMUpdate {
			return "direct"
		}
	}
	if len(spec.UpdateArgs) > 0 {
		return "direct"
	}
	return "guide"
}

// UpdateCLI invokes an installed provider's updater after an explicit request.
func (m *Manager) UpdateCLI(ctx context.Context, id string, job *winproc.ProcessGroup) error {
	spec, ok := m.FindSpec(id)
	if !ok {
		return fmt.Errorf("unknown CLI %q", id)
	}
	m.installMu.Lock()
	defer m.installMu.Unlock()

	binary, err := m.runner.LookPath(spec.Binary)
	if err != nil {
		return fmt.Errorf("%s is not installed", spec.Name)
	}
	if updateMethod(spec, binary) != "direct" {
		return fmt.Errorf("use the original installer or package manager for %s", spec.Name)
	}
	command := binary
	args := spec.UpdateArgs
	if spec.NPMUpdate != "" {
		node, err := m.runner.LookPath("node")
		if err != nil {
			return fmt.Errorf("Node.js with npm is required")
		}
		npm, err := m.npmEntry(node)
		if err != nil {
			return err
		}
		command = node
		args = []string{npm, "install", "--global", "--prefix", filepath.Dir(binary), "--no-audit", "--no-fund",
			"--fetch-retries=1", spec.NPMUpdate + "@latest"}
	}

	updateCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	if err := updateCtx.Err(); err != nil {
		return err
	}
	stop := context.AfterFunc(updateCtx, func() { _ = job.Close() })
	defer stop()
	dir, _ := os.UserHomeDir()
	proc, err := winproc.SpawnAttached(nil, command, args, dir, nil, job)
	if err != nil {
		return err
	}
	_ = proc.Stdin.Close()
	defer proc.Stdout.Close()
	defer proc.Stderr.Close()
	out := make(chan string, 1)
	go func() {
		sample, _ := io.ReadAll(io.LimitReader(proc.Stdout, 2048))
		_, _ = io.Copy(io.Discard, proc.Stdout)
		out <- strings.TrimSpace(string(sample))
	}()
	sample, _ := io.ReadAll(io.LimitReader(proc.Stderr, 3072))
	_, _ = io.Copy(io.Discard, proc.Stderr)
	stdout := <-out
	code, err := proc.Wait()
	if updateCtx.Err() != nil {
		return fmt.Errorf("%s update interrupted: %w", spec.Name, updateCtx.Err())
	}
	if err != nil {
		return err
	}
	if code != 0 {
		message := strings.TrimSpace(string(sample))
		if message == "" {
			message = stdout
		}
		return fmt.Errorf("%s updater (exit %d): %s", spec.Name, code, message)
	}
	return nil
}
