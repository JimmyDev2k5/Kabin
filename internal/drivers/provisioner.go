package drivers

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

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

// InstallAdapter installs the pinned npm adapter package for id into %LOCALAPPDATA%\Kabin\adapters.
func (m *Manager) InstallAdapter(ctx context.Context, id string, job *winproc.ProcessGroup) error {
	spec, ok := m.FindSpec(id)
	if !ok {
		return fmt.Errorf("unknown adapter id %q", id)
	}
	if spec.AdapterPkg == "" || spec.PinnedVersion == "" {
		return fmt.Errorf("cli %q does not use an external npm adapter", id)
	}

	if err := os.MkdirAll(m.adaptersDir, 0o755); err != nil {
		return fmt.Errorf("create adapters dir: %w", err)
	}

	pkgRef := fmt.Sprintf("%s@%s", spec.AdapterPkg, spec.PinnedVersion)
	sp, err := winproc.SpawnAttached(
		ctx,
		"npm",
		[]string{"install", "--prefix", m.adaptersDir, "--no-save", pkgRef},
		m.adaptersDir,
		nil,
		job,
	)
	if err != nil {
		return fmt.Errorf("spawn npm install for %s: %w", pkgRef, err)
	}
	_ = sp.Stdin.Close()
	_, _ = io.ReadAll(sp.Stdout)
	errOut, _ := io.ReadAll(sp.Stderr)

	code, err := sp.Wait()
	if err != nil {
		return fmt.Errorf("wait npm install for %s: %w", pkgRef, err)
	}
	if code != 0 {
		return fmt.Errorf("npm install %s failed (exit %d): %s", pkgRef, code, string(errOut))
	}
	return nil
}
