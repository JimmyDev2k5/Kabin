package drivers

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"kabin/internal/winproc"
)

// AdaptersDir returns %LOCALAPPDATA%\Kabin\adapters.
func AdaptersDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		cfg, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve local app data dir: %w", err)
		}
		base = cfg
	}
	return filepath.Join(base, "Kabin", "adapters"), nil
}

func (m *Manager) managedAdapterDir(spec AdapterSpec) string {
	return filepath.Join(m.adaptersDir, "managed", spec.ID, spec.PinnedVersion)
}

// InstallAdapter prepares a pinned connector for an installed CLI in Kabin's local directory.
func (m *Manager) InstallAdapter(ctx context.Context, id string, job *winproc.ProcessGroup) error {
	spec, ok := m.FindSpec(id)
	if !ok {
		return fmt.Errorf("unknown adapter id %q", id)
	}
	if spec.AdapterPkg == "" || spec.PinnedVersion == "" {
		return fmt.Errorf("cli %q does not use an external npm adapter", id)
	}
	m.installMu.Lock()
	defer m.installMu.Unlock()
	if _, err := m.runner.LookPath(spec.Binary); err != nil {
		return fmt.Errorf("%s is not installed", spec.Name)
	}
	if _, _, status, _ := m.adapterCommand(spec); status == StatusReady {
		return nil
	}
	node, err := m.nodeForAdapter(ctx)
	if err != nil {
		return err
	}
	npmEntry, err := m.npmEntry(node)
	if err != nil {
		return err
	}

	target := m.managedAdapterDir(spec)
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, "setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := os.WriteFile(filepath.Join(stage, "package.json"), []byte(`{"private":true}`), 0o644); err != nil {
		return err
	}

	pkgRef := fmt.Sprintf("%s@%s", spec.AdapterPkg, spec.PinnedVersion)
	installCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	stop := context.AfterFunc(installCtx, func() { _ = job.Close() })
	defer stop()
	sp, err := winproc.SpawnAttached(
		nil,
		node,
		[]string{npmEntry, "install", "--no-audit", "--no-fund", "--ignore-scripts", "--engine-strict", "--fetch-retries=1", "--save-exact", pkgRef},
		stage,
		nil,
		job,
	)
	if err != nil {
		return fmt.Errorf("spawn npm install for %s: %w", pkgRef, err)
	}
	_ = sp.Stdin.Close()
	defer sp.Stdout.Close()
	defer sp.Stderr.Close()
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		_, _ = io.Copy(io.Discard, sp.Stdout)
	}()
	errOut, _ := io.ReadAll(io.LimitReader(sp.Stderr, 4096))
	_, _ = io.Copy(io.Discard, sp.Stderr)
	<-drained

	code, err := sp.Wait()
	if err != nil {
		return fmt.Errorf("wait npm install for %s: %w", pkgRef, err)
	}
	if code != 0 {
		if installCtx.Err() != nil {
			return fmt.Errorf("setup timed out for %s: %w", spec.Name, installCtx.Err())
		}
		return fmt.Errorf("npm install %s failed (exit %d): %s", pkgRef, code, strings.TrimSpace(string(errOut)))
	}
	if _, err := adapterEntry(stage, spec); err != nil {
		return err
	}
	if _, err := adapterEntry(target, spec); err == nil {
		return nil
	}
	backup := filepath.Join(parent, filepath.Base(stage)+"-previous")
	if _, err := os.Stat(target); err == nil {
		if err := os.Rename(target, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, target); err != nil {
		_ = os.Rename(backup, target)
		if _, exists := adapterEntry(target, spec); exists == nil {
			return nil
		}
		return err
	}
	_ = os.RemoveAll(backup)
	return nil
}

func (m *Manager) npmEntry(node string) (string, error) {
	dirs := []string{filepath.Dir(node)}
	if npm, err := m.runner.LookPath("npm"); err == nil {
		if runtime.GOOS == "darwin" {
			if entry, err := filepath.EvalSymlinks(npm); err == nil && filepath.Base(entry) == "npm-cli.js" {
				return entry, nil
			}
		}
		dirs = append(dirs, filepath.Dir(npm))
	}
	for _, dir := range dirs {
		entry := filepath.Join(dir, "node_modules", "npm", "bin", "npm-cli.js")
		if info, err := os.Stat(entry); err == nil && info.Mode().IsRegular() {
			return entry, nil
		}
	}
	return "", fmt.Errorf("npm is required; install Node.js with npm")
}
