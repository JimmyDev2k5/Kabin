package drivers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDarwinProbeAndNPMLinks(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Node with spaces")
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	link := func(name, entry string) string {
		path := filepath.Join(root, "lib", "node_modules", entry)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\nprintf '%s' \"$1\"\n"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	npm, err := filepath.EvalSymlinks(link("npm", "npm/bin/npm-cli.js"))
	if err != nil {
		t.Fatal(err)
	}
	link("gemini", "@google/gemini-cli/dist/main.js")
	t.Setenv("PATH", bin)
	mgr, err := NewManager(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if path, err := mgr.npmEntry(filepath.Join(bin, "node")); err != nil || path != npm {
		t.Fatalf("npm path %q: %v", path, err)
	}
	spec, _ := mgr.FindSpec("gemini")
	cmd, err := mgr.LaunchCommand(spec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updateMethod(spec, cmd.Program) != "direct" || npmPrefix(cmd.Program) != root {
		t.Fatal("npm prefix mismatch")
	}
	input := "literal $HOME; spaces"
	if out, code, err := mgr.runner.RunProbe(t.Context(), cmd.Program, []string{input}); err != nil || code != 0 || out != input {
		t.Fatalf("%q %d %v", out, code, err)
	}
}
