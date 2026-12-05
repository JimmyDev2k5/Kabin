package drivers

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeProbeRunner struct {
	paths  map[string]string
	probes map[string]struct {
		out  string
		code int
		err  error
	}
}

func (f *fakeProbeRunner) LookPath(file string) (string, error) {
	if p, ok := f.paths[file]; ok {
		return p, nil
	}
	return "", errors.New("not found")
}

func (f *fakeProbeRunner) RunProbe(_ context.Context, binary string, _ []string) (string, int, error) {
	if p, ok := f.probes[binary]; ok {
		return p.out, p.code, p.err
	}
	return "", 0, nil
}

func TestLoadManifestAndDiscoverClassification(t *testing.T) {
	adaptersDir := t.TempDir()
	// Pre-create installed adapter for codex only.
	codexPkgDir := filepath.Join(adaptersDir, "node_modules", "@zed-industries", "codex-acp")
	if err := os.MkdirAll(codexPkgDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(codexPkgDir, "package.json"), []byte(`{"name":"@zed-industries/codex-acp"}`), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}

	runner := &fakeProbeRunner{
		paths: map[string]string{
			"gemini": `C:\tools\gemini.exe`,
			"claude": `C:\tools\claude.cmd`,
			"codex":  `C:\tools\codex.cmd`,
			"agy":    `C:\tools\agy.exe`,
			// opencode intentionally omitted -> NotInstalled
		},
		probes: map[string]struct {
			out  string
			code int
			err  error
		}{
			`C:\tools\gemini.exe`: {out: "gemini-cli 1.0.0", code: 0},
			`C:\tools\claude.cmd`: {out: "claude 2.1.0", code: 0},
			`C:\tools\codex.cmd`:  {out: "codex 0.5.0", code: 0},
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
}
