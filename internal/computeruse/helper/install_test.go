package helper

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"
)

func fixture() fstest.MapFS {
	return fstest.MapFS{
		filepath.ToSlash(agentBinary): {Data: []byte("agent")},
		"assets/icon":                 {Data: []byte("asset")},
	}
}

func TestSharedInstallation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Kabin Computer Use")
	if err := install(fixture(), path); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(path, agentBinary)
	first, err := os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "darwin" && first.Mode().Perm() != 0700 {
		t.Fatal(first.Mode())
	}
	for i := 0; i < 3; i++ {
		if err = install(fixture(), path); err != nil {
			t.Fatal(err)
		}
		again, e := os.Stat(exe)
		if e != nil || !os.SameFile(first, again) || !first.ModTime().Equal(again.ModTime()) {
			t.Fatal("reinstalled helper", e)
		}
	}
	change := fixture()
	change[filepath.ToSlash(agentBinary)].Data = []byte("other build")
	if err = install(change, path); !errors.Is(err, errInstallation) {
		t.Fatal(err)
	}
	if err = verifyFiles(fixture(), path); err != nil {
		t.Fatal("overwrote installation", err)
	}
}

func TestUntrustedInstall(t *testing.T) {
	for _, mode := range []string{"modified", "missing", "extra", "link", "root-link"} {
		t.Run(mode, func(t *testing.T) {
			base := t.TempDir()
			dest := filepath.Join(base, "agent")
			if err := install(fixture(), dest); err != nil {
				t.Fatal(err)
			}
			exe := filepath.Join(dest, agentBinary)
			var err error
			switch mode {
			case "modified":
				err = os.WriteFile(exe, []byte("other"), 0700)
			case "missing":
				err = os.Remove(exe)
			case "extra":
				err = os.WriteFile(filepath.Join(dest, "extra"), nil, 0600)
			case "link", "root-link":
				if runtime.GOOS == "windows" {
					t.Skip("symlink privileges")
				}
				target := exe
				if mode == "root-link" {
					target = dest
				}
				if err = os.Rename(target, target+"-real"); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(target+"-real", target)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = install(fixture(), dest); !errors.Is(err, errInstallation) {
				t.Fatal("accepted untrusted installation", err)
			}
		})
	}
}
