package native

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// A process-local AX provider exercises the platform without granting the
// test runner access to another application or moving the user's pointer.
func TestAppKitEditor(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "check-ax")
	build := exec.Command("clang", "-Wall", "-Werror", "-mmacosx-version-min=13.0",
		"-framework", "AppKit", "-framework", "ApplicationServices", "-framework", "QuartzCore",
		"testdata/editor_ax.m", "-o", exe)
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	if b, err := exec.Command(exe).CombinedOutput(); err != nil {
		t.Fatalf("AX: %v %s", err, b)
	}
}
