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
	StatusProbeFailed    AvailabilityStatus = "ProbeFailed"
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
		if strings.Contains(lower, "please login") ||
			strings.Contains(lower, "please log in") ||
			strings.Contains(lower, "please sign in") ||
			strings.Contains(lower, "authentication required") ||
			strings.Contains(lower, "unauthorized") ||
			strings.Contains(lower, "not logged in") {
			st.Status = StatusAuthRequired
			st.Detail = strings.TrimSpace(out)
			return st
		}
		if probeErr != nil || code != 0 {
			st.Status = StatusProbeFailed
			st.Detail = fmt.Sprintf("probe exited %d: %s", code, strings.TrimSpace(out))
			return st
		}
		st.Detail = strings.TrimSpace(out)
	}

	if spec.AdapterPkg != "" {
		_, _, status, err := m.adapterCommand(spec)
		if err != nil {
			st.Status, st.Detail = status, err.Error()
			return st
		}
	}

	st.Status = StatusReady
	return st
}

// LaunchCommand resolves the ACP executable used for an agent on this machine.
func (m *Manager) LaunchCommand(id string) (string, []string, error) {
	spec, ok := m.FindSpec(id)
	if !ok {
		return "", nil, fmt.Errorf("unknown CLI %q", id)
	}
	binary, err := m.runner.LookPath(spec.Binary)
	if err != nil {
		return "", nil, fmt.Errorf("%s not found in PATH", spec.Binary)
	}
	if spec.AdapterPkg == "" {
		return binary, spec.ACPArgs, nil
	}
	binary, args, _, err := m.adapterCommand(spec)
	return binary, args, err
}

// The pinned adapters each provide a Node entry point in their package metadata.
// Invoke it directly so the local install does not need to change the user's PATH.
func (m *Manager) adapterCommand(spec AdapterSpec) (string, []string, AvailabilityStatus, error) {
	pkgDir := filepath.Join(m.adaptersDir, "node_modules", filepath.FromSlash(spec.AdapterPkg))
	raw, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return "", nil, StatusMissingAdapter, fmt.Errorf("missing adapter %s@%s", spec.AdapterPkg, spec.PinnedVersion)
	}

	var pkg struct {
		Version string            `json:"version"`
		Bin     map[string]string `json:"bin"`
	}
	name := filepath.Base(spec.AdapterPkg)
	if json.Unmarshal(raw, &pkg) != nil || pkg.Version != spec.PinnedVersion || pkg.Bin[name] == "" {
		return "", nil, StatusMissingAdapter, fmt.Errorf("reinstall adapter %s@%s", spec.AdapterPkg, spec.PinnedVersion)
	}

	entry := filepath.FromSlash(pkg.Bin[name])
	if !filepath.IsLocal(entry) {
		return "", nil, StatusMissingAdapter, fmt.Errorf("invalid entry point for adapter %s", spec.AdapterPkg)
	}
	entry = filepath.Join(pkgDir, entry)
	info, err := os.Stat(entry)
	if err != nil || !info.Mode().IsRegular() {
		return "", nil, StatusMissingAdapter, fmt.Errorf("entry point missing for adapter %s", spec.AdapterPkg)
	}
	node, err := m.runner.LookPath("node")
	if err != nil {
		return "", nil, StatusProbeFailed, fmt.Errorf("Node.js is required for adapter %s", spec.AdapterPkg)
	}
	return node, []string{entry}, StatusReady, nil
}
