package drivers

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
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
	StatusUpdateRequired AvailabilityStatus = "UpdateRequired"
	StatusNeedsRuntime   AvailabilityStatus = "NeedsRuntime"
)

// AdapterSpec describes one supported CLI entry from adapters.json.
type AdapterSpec struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Binary        string   `json:"binary"`
	UpdateArgs    []string `json:"updateArgs,omitempty"`
	NPMUpdate     string   `json:"npmUpdate,omitempty"`
	ACPArgs       []string `json:"acpArgs"`
	AuthProbeArgs []string `json:"authProbeArgs"`
	AccountArgs   []string `json:"accountArgs,omitempty"`
	ACPHelpMarker string   `json:"acpHelpMarker,omitempty"`
	AdapterPkg    string   `json:"adapterPkg"`
	BinaryEnv     string   `json:"binaryEnv,omitempty"`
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
	Version       string             `json:"version,omitempty"`
	UpdateMethod  string             `json:"updateMethod,omitempty"`
	ACPArgs       []string           `json:"acpArgs"`
	Status        AvailabilityStatus `json:"status"`
	Detail        string             `json:"detail,omitempty"`
	AdapterPkg    string             `json:"adapterPkg,omitempty"`
	PinnedVersion string             `json:"pinnedVersion,omitempty"`
	Phase         int                `json:"phase"`
}

var cliVersion = regexp.MustCompile(`\b\d+\.\d+\.\d+(?:[-+][0-9a-zA-Z.]+)?\b`)

// ProbeRunner abstracts LookPath and preflight command execution for testing.
type ProbeRunner interface {
	LookPath(file string) (string, error)
	RunProbe(ctx context.Context, binary string, args []string) (output string, exitCode int, err error)
}

type defaultProbeRunner struct{}

func (defaultProbeRunner) LookPath(file string) (string, error) {
	return localAgentPath(file)
}

func (defaultProbeRunner) RunProbe(ctx context.Context, binary string, args []string) (string, int, error) {
	cmd, err := probeCommand(ctx, binary, args)
	if err != nil {
		return "", -1, err
	}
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
	installMu   sync.Mutex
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
	st.UpdateMethod = updateMethod(spec, resolved)

	if len(spec.AuthProbeArgs) > 0 {
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		out, code, probeErr := m.runner.RunProbe(probeCtx, resolved, spec.AuthProbeArgs)
		cancel()

		lower := strings.ToLower(out)
		if signInNeeded(lower) {
			st.Status = StatusAuthRequired
			st.Detail = ""
			return st
		}
		if probeErr != nil || code != 0 {
			st.Status = StatusProbeFailed
			st.Detail = fmt.Sprintf("probe exited %d: %s", code, strings.TrimSpace(out))
			return st
		}
		st.Detail = strings.TrimSpace(out)
		st.Version = cliVersion.FindString(out)
	}

	if spec.ACPHelpMarker != "" {
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		helpArgs := append(append([]string(nil), spec.ACPArgs...), "--help")
		out, code, probeErr := m.runner.RunProbe(probeCtx, resolved, helpArgs)
		timedOut := probeCtx.Err() == context.DeadlineExceeded
		cancel()

		command := spec.Binary + " " + strings.Join(spec.ACPArgs, " ")
		if timedOut {
			st.Status = StatusProbeFailed
			st.Detail = fmt.Sprintf("Timed out checking %s. Rescan to try again.", command)
			return st
		}
		if probeErr != nil || code != 0 || !strings.Contains(out, spec.ACPHelpMarker) {
			st.Status = StatusUpdateRequired
			st.Detail = fmt.Sprintf("Update %s to a version that supports %s, then rescan.", spec.Name, command)
			return st
		}
	}

	if spec.AdapterPkg != "" {
		if _, err := m.nodeForAdapter(ctx); err != nil {
			st.Status, st.Detail = StatusNeedsRuntime, err.Error()
			return st
		}
		_, _, status, err := m.adapterCommand(spec)
		if err != nil {
			st.Status, st.Detail = status, err.Error()
			return st
		}
	}

	if len(spec.AccountArgs) > 0 {
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		out, _, _ := m.runner.RunProbe(probeCtx, resolved, spec.AccountArgs)
		cancel()
		var account struct {
			LoggedIn *bool `json:"loggedIn"`
		}
		_ = json.Unmarshal([]byte(out), &account)
		if signInNeeded(strings.ToLower(out)) || (account.LoggedIn != nil && !*account.LoggedIn) {
			st.Status, st.Detail = StatusAuthRequired, ""
			return st
		}
	}

	st.Status = StatusReady
	return st
}

func signInNeeded(output string) bool {
	for _, phrase := range []string{"please login", "please log in", "please sign in", "authentication required", "unauthorized", "not logged in"} {
		if strings.Contains(output, phrase) {
			return true
		}
	}
	return false
}

func (m *Manager) nodeForAdapter(ctx context.Context) (string, error) {
	node, err := m.runner.LookPath("node")
	if err != nil {
		return "", fmt.Errorf("Node.js 22 or later is required to run this adapter")
	}
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, _, err := m.runner.RunProbe(probeCtx, node, []string{"--version"})
	major, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(out), "v"), ".")
	version, versionErr := strconv.Atoi(major)
	if err != nil || versionErr != nil || version < 22 {
		return "", fmt.Errorf("Node.js 22 or later is required to run this adapter")
	}
	return node, nil
}

type AgentCommand struct {
	Program string
	Args    []string
	Env     map[string]string
}

// CodexPlannerPath resolves only the native binary. The planner provides
// its own constrained ACP adapter and must never launch the Coding adapter.
func (m *Manager) CodexPlannerPath() (string, error) { return m.runner.LookPath("codex") }

// LaunchCommand resolves the ACP executable and adapter environment for an agent.
func (m *Manager) LaunchCommand(id string) (AgentCommand, error) {
	spec, ok := m.FindSpec(id)
	if !ok {
		return AgentCommand{}, fmt.Errorf("unknown CLI %q", id)
	}
	binary, err := m.runner.LookPath(spec.Binary)
	if err != nil {
		return AgentCommand{}, fmt.Errorf("%s not found on this machine", spec.Binary)
	}
	if spec.AdapterPkg == "" {
		return AgentCommand{Program: binary, Args: spec.ACPArgs}, nil
	}
	node, args, _, err := m.adapterCommand(spec)
	if err != nil {
		return AgentCommand{}, err
	}
	command := AgentCommand{Program: node, Args: args}
	if spec.BinaryEnv != "" {
		command.Env = map[string]string{spec.BinaryEnv: binary}
	}
	return command, nil
}

// The pinned adapters each provide a Node entry point in their package metadata.
// Invoke it directly so the local install does not need to change the user's PATH.
func (m *Manager) adapterCommand(spec AdapterSpec) (string, []string, AvailabilityStatus, error) {
	entry, err := adapterEntry(m.managedAdapterDir(spec), spec)
	if err != nil {
		entry, err = adapterEntry(m.adaptersDir, spec)
	}
	if err != nil {
		return "", nil, StatusMissingAdapter, err
	}
	node, err := m.runner.LookPath("node")
	if err != nil {
		return "", nil, StatusNeedsRuntime, fmt.Errorf("Node.js is required for adapter %s", spec.AdapterPkg)
	}
	return node, []string{entry}, StatusReady, nil
}

func adapterEntry(prefix string, spec AdapterSpec) (string, error) {
	pkgDir := filepath.Join(prefix, "node_modules", filepath.FromSlash(spec.AdapterPkg))
	raw, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return "", fmt.Errorf("missing adapter %s@%s", spec.AdapterPkg, spec.PinnedVersion)
	}

	var pkg struct {
		Version string            `json:"version"`
		Bin     map[string]string `json:"bin"`
	}
	name := filepath.Base(spec.AdapterPkg)
	if json.Unmarshal(raw, &pkg) != nil || pkg.Version != spec.PinnedVersion || pkg.Bin[name] == "" {
		return "", fmt.Errorf("reinstall adapter %s@%s", spec.AdapterPkg, spec.PinnedVersion)
	}

	entry := filepath.FromSlash(pkg.Bin[name])
	if !filepath.IsLocal(entry) {
		return "", fmt.Errorf("invalid entry point for adapter %s", spec.AdapterPkg)
	}
	entry = filepath.Join(pkgDir, entry)
	info, err := os.Stat(entry)
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("entry point missing for adapter %s", spec.AdapterPkg)
	}
	return entry, nil
}
