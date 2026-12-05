package drivers

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed adapters.json
var adaptersManifestJSON []byte

// AvailabilityStatus classifies a local CLI's readiness.
type AvailabilityStatus string

const (
	StatusReady          AvailabilityStatus = "Ready"
	StatusAuthRequired   AvailabilityStatus = "AuthRequired"
	StatusMissingAdapter AvailabilityStatus = "MissingAdapter"
	StatusNotInstalled   AvailabilityStatus = "NotInstalled"
)

// AdapterSpec describes one supported CLI entry from adapters.json.
type AdapterSpec struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Binary        string   `json:"binary"`
	ACPArgs       []string `json:"acpArgs"`
	AuthProbeArgs []string `json:"authProbeArgs"`
	AdapterPkg    string   `json:"adapterPkg"`
	PinnedVersion string   `json:"pinnedVersion"`
	Phase         int      `json:"phase"`
}

// Manifest is the root structure of adapters.json.
type Manifest struct {
	Adapters []AdapterSpec `json:"adapters"`
}

// CLIStatus is returned to the UI by DiscoverCLIs.
type CLIStatus struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Binary        string             `json:"binary"`
	ResolvedPath  string             `json:"resolvedPath,omitempty"`
	ACPArgs       []string           `json:"acpArgs"`
	Status        AvailabilityStatus `json:"status"`
	Detail        string             `json:"detail,omitempty"`
	AdapterPkg    string             `json:"adapterPkg,omitempty"`
	PinnedVersion string             `json:"pinnedVersion,omitempty"`
	Phase         int                `json:"phase"`
}

// ProbeRunner abstracts LookPath and preflight command execution for testing.
type ProbeRunner interface {
	LookPath(file string) (string, error)
	RunProbe(ctx context.Context, binary string, args []string) (output string, exitCode int, err error)
}

type defaultProbeRunner struct{}

func (defaultProbeRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (defaultProbeRunner) RunProbe(ctx context.Context, binary string, args []string) (string, int, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(out), exitErr.ExitCode(), err
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}

// Manager handles CLI discovery, auth preflight, and pinned adapter installation.
type Manager struct {
	manifest    Manifest
	adaptersDir string
	runner      ProbeRunner
}

// LoadManifest parses the embedded adapters.json manifest.
func LoadManifest() (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(adaptersManifestJSON, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse adapters manifest: %w", err)
	}
	return m, nil
}

// NewManager creates a driver Manager with the embedded manifest.
func NewManager(adaptersDir string, runner ProbeRunner) (*Manager, error) {
	m, err := LoadManifest()
	if err != nil {
		return nil, err
	}
	if adaptersDir == "" {
		dir, err := AdaptersDir()
		if err != nil {
			return nil, err
		}
		adaptersDir = dir
	}
	if runner == nil {
		runner = defaultProbeRunner{}
	}
	return &Manager{
		manifest:    m,
		adaptersDir: adaptersDir,
		runner:      runner,
	}, nil
}

// FindSpec returns the AdapterSpec for id if present in the manifest.
func (m *Manager) FindSpec(id string) (AdapterSpec, bool) {
	for _, spec := range m.manifest.Adapters {
		if spec.ID == id {
			return spec, true
		}
	}
	return AdapterSpec{}, false
}

// DiscoverCLIs scans PATH and probes each manifest entry with a 5s timeout.
func (m *Manager) DiscoverCLIs(ctx context.Context) []CLIStatus {
	results := make([]CLIStatus, 0, len(m.manifest.Adapters))
	for _, spec := range m.manifest.Adapters {
		results = append(results, m.probeOne(ctx, spec))
	}
	return results
}

func (m *Manager) probeOne(ctx context.Context, spec AdapterSpec) CLIStatus {
	st := CLIStatus{
		ID:            spec.ID,
		Name:          spec.Name,
		Binary:        spec.Binary,
		ACPArgs:       spec.ACPArgs,
		AdapterPkg:    spec.AdapterPkg,
		PinnedVersion: spec.PinnedVersion,
		Phase:         spec.Phase,
	}

	resolved, err := m.runner.LookPath(spec.Binary)
	if err != nil {
		st.Status = StatusNotInstalled
		st.Detail = fmt.Sprintf("%s not found in PATH", spec.Binary)
		return st
	}
	st.ResolvedPath = resolved

	if len(spec.AuthProbeArgs) > 0 {
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		out, code, probeErr := m.runner.RunProbe(probeCtx, resolved, spec.AuthProbeArgs)
		cancel()

		lower := strings.ToLower(out)
		if strings.Contains(lower, "login") ||
			strings.Contains(lower, "authenticate") ||
			strings.Contains(lower, "unauthorized") ||
			strings.Contains(lower, "not logged in") {
			st.Status = StatusAuthRequired
			st.Detail = strings.TrimSpace(out)
			return st
		}
		if probeErr != nil && code != 0 {
			st.Status = StatusAuthRequired
			st.Detail = fmt.Sprintf("probe exited %d: %s", code, strings.TrimSpace(out))
			return st
		}
		st.Detail = strings.TrimSpace(out)
	}

	if spec.AdapterPkg != "" && !m.isAdapterInstalled(spec.AdapterPkg) {
		st.Status = StatusMissingAdapter
		st.Detail = fmt.Sprintf("missing adapter %s@%s", spec.AdapterPkg, spec.PinnedVersion)
		return st
	}

	st.Status = StatusReady
	return st
}

func (m *Manager) isAdapterInstalled(pkgName string) bool {
	parts := append([]string{m.adaptersDir, "node_modules"}, strings.Split(pkgName, "/")...)
	pkgJSON := filepath.Join(append(parts, "package.json")...)
	_, err := os.Stat(pkgJSON)
	return err == nil
}
