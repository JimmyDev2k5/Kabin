package drivers

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type fakeProbeRunner struct {
	paths  map[string]string
	probes map[string]probeResult
	byArgs map[string]probeResult
}

type probeResult struct {
	out  string
	code int
	err  error
}

func (f *fakeProbeRunner) LookPath(file string) (string, error) {
	if p, ok := f.paths[file]; ok {
		return p, nil
	}
	return "", errors.New("not found")
}

func (f *fakeProbeRunner) RunProbe(_ context.Context, binary string, args []string) (string, int, error) {
	if p, ok := f.byArgs[strings.Join(args, " ")]; ok {
		return p.out, p.code, p.err
	}
	if p, ok := f.probes[binary]; ok {
		return p.out, p.code, p.err
	}
	return "", 0, nil
}

func TestLoadManifestAndDiscoverClassification(t *testing.T) {
	adaptersDir := t.TempDir()
	// Pre-create installed adapter for codex only.
	codexPkgDir := filepath.Join(adaptersDir, "node_modules", "@agentclientprotocol", "codex-acp")
	if err := os.MkdirAll(codexPkgDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(codexPkgDir, "package.json"), []byte(`{"version":"2.13.0","bin":{"codex-acp":"index.js"}}`), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}
	entry := filepath.Join(codexPkgDir, "index.js")
	if err := os.WriteFile(entry, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	runner := &fakeProbeRunner{
		paths: map[string]string{
			"gemini": `C:\tools\gemini.exe`,
			"claude": `C:\tools\claude.cmd`,
			"codex":  `C:\tools\codex.cmd`,
			"agy":    `C:\tools\agy.exe`,
			"node":   `C:\tools\node.exe`,
			// opencode intentionally omitted -> NotInstalled
		},
		probes: map[string]probeResult{
			`C:\tools\gemini.exe`: {out: "gemini-cli 1.0.0", code: 0},
			`C:\tools\claude.cmd`: {out: "claude 2.1.0", code: 0},
			`C:\tools\codex.cmd`:  {out: "codex 0.5.0", code: 0},
			`C:\tools\node.exe`:   {out: "v22.12.0", code: 0},
			`C:\tools\agy.exe`:    {out: "Error: not logged in. Run agy login", code: 1, err: errors.New("exit 1")},
		},
	}

	mgr, err := NewManager(adaptersDir, runner)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	statuses := mgr.DiscoverCLIs(context.Background())
	byID := make(map[string]CLIStatus)
	for _, s := range statuses {
		byID[s.ID] = s
	}

	if byID["gemini"].Status != StatusReady {
		t.Fatalf("expected gemini Ready, got %+v", byID["gemini"])
	}
	if byID["claude"].Status != StatusMissingAdapter {
		t.Fatalf("expected claude MissingAdapter, got %+v", byID["claude"])
	}
	if byID["codex"].Status != StatusReady {
		t.Fatalf("expected codex Ready, got %+v", byID["codex"])
	}
	if byID["agy"].Status != StatusAuthRequired {
		t.Fatalf("expected agy AuthRequired, got %+v", byID["agy"])
	}
	if byID["opencode"].Status != StatusNotInstalled {
		t.Fatalf("expected opencode NotInstalled, got %+v", byID["opencode"])
	}
	runner.byArgs = map[string]probeResult{
		"login status": {out: "Not logged in", code: 1, err: errors.New("exit 1")},
	}
	codex, _ := mgr.FindSpec("codex")
	if status := mgr.probeOne(context.Background(), codex); status.Status != StatusAuthRequired || status.Detail != "" {
		t.Fatalf("expected Codex sign-in status without raw account output, got %+v", status)
	}
	cmd, err := mgr.LaunchCommand("codex")
	if err != nil || cmd.Program != runner.paths["node"] || !slices.Equal(cmd.Args, []string{entry}) ||
		cmd.Env["CODEX_PATH"] != runner.paths["codex"] {
		t.Fatalf("unexpected Codex ACP command: %+v (%v)", cmd, err)
	}
	if err := os.Remove(entry); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.LaunchCommand("codex"); err == nil {
		t.Fatal("a package without its adapter entry point is not launchable")
	}
}

func TestProbeRunsWindowsNpmShim(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows cmd shim")
	}
	shim := filepath.Join(t.TempDir(), "windows cli.cmd")
	if err := os.WriteFile(shim, []byte("@echo off\r\n echo %~1\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code, err := (defaultProbeRunner{}).RunProbe(context.Background(), shim, []string{"--version"})
	if err != nil || code != 0 || strings.TrimSpace(out) != "--version" {
		t.Fatalf("npm shim returned %q, exit code %d, error %v", out, code, err)
	}
}

func TestAntigravityDiscoveryRequiresACP(t *testing.T) {
	for _, tc := range []struct {
		name   string
		help   string
		status AvailabilityStatus
	}{
		{"legacy CLI", "Usage of agy.exe:", StatusUpdateRequired},
		{"CLI with ACP", "Start the Agent Client Protocol (ACP) stdio server", StatusReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := &fakeProbeRunner{
				paths: map[string]string{"agy": `C:\tools\agy.exe`},
				byArgs: map[string]probeResult{
					"--version":  {out: "agy version"},
					"acp --help": {out: tc.help},
				},
			}
			mgr, err := NewManager(t.TempDir(), runner)
			if err != nil {
				t.Fatal(err)
			}
			spec, _ := mgr.FindSpec("agy")
			status := mgr.probeOne(context.Background(), spec)
			if status.Status != tc.status {
				t.Fatalf("expected %s, got %+v", tc.status, status)
			}
			if tc.status == StatusUpdateRequired && !strings.Contains(status.Detail, "agy acp") {
				t.Fatalf("expected upgrade guidance, got %q", status.Detail)
			}
			cmd, err := mgr.LaunchCommand("agy")
			if err != nil || cmd.Program != runner.paths["agy"] || !slices.Equal(cmd.Args, []string{"acp"}) {
				t.Fatalf("unexpected Antigravity ACP command: %+v (%v)", cmd, err)
			}
		})
	}
}
