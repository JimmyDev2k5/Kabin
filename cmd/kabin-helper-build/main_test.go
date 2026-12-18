package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBuildKeyStable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	root, err := os.UserConfigDir()
	if err != nil || !filepath.IsLocal(mustRel(t, dir, root)) {
		t.Fatal("test requires isolated config", err)
	}
	first, err := buildKey()
	if err != nil {
		t.Fatal(err)
	}
	second, err := buildKey()
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("key rotated on rebuild", err)
	}
	file := filepath.Join(root, "Kabin", "build", "host.ed25519")
	if runtime.GOOS != "windows" {
		if err = os.Chmod(file, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err = buildKey(); err == nil {
			t.Fatal("accepted readable private key")
		}
		if err = os.Chmod(file, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.WriteFile(file, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = buildKey(); err == nil {
		t.Fatal("overwrote corrupt key")
	}
}

func mustRel(t *testing.T, base, path string) string {
	t.Helper()
	rel, err := filepath.Rel(base, path)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

func TestLegacyBundlePreserved(t *testing.T) {
	t.Chdir(t.TempDir())
	helper := filepath.Join("build", "bin", "kabin.app", "Contents", "Helpers", "Kabin Computer Use.app")
	if err := os.MkdirAll(helper, 0700); err != nil {
		t.Fatal(err)
	}
	if err := preserveLegacyBundle(); err != nil {
		t.Fatal(err)
	}
	if err := preserveLegacyBundle(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(helper); !os.IsNotExist(err) {
		t.Fatal("legacy agent retained", err)
	}
	saved, err := filepath.Glob(filepath.Join("build", "bin", "legacy-*", "kabin.app", "Contents", "Helpers", "Kabin Computer Use.app"))
	if err != nil || len(saved) != 1 {
		t.Fatal(saved, err)
	}
}
