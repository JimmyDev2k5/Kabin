package native

/*
#include <stdlib.h>
int cuCustomApp(const char *);
int cuActivateApp(const char *,int);
*/
import "C"

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"kabin/internal/uicontrol"
)

func customAllowed(path string) bool {
	if !strings.EqualFold(filepath.Ext(path), ".app") {
		return false
	}
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	return C.cuCustomApp(p) != 0
}

func (System) Applications() []Application {
	var apps []Application
	const editor = "/System/Applications/TextEdit.app"
	if st, err := os.Stat(editor); err == nil && st.IsDir() {
		apps = append(apps, Application{"editor", Editor, editor})
	}
	home, _ := os.UserHomeDir()
	for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
		path := filepath.Join(dir, "Google Chrome.app")
		if st, e := os.Stat(path); e == nil && st.IsDir() && filepath.IsAbs(path) {
			apps = append(apps, Application{"chrome", "Google Chrome", path})
			break
		}
	}
	return apps
}

func appPathMatches(a Application, w uicontrol.Window) bool { return a.Path == w.Path }

func (s System) Activate(ctx context.Context, a Application, prior uicontrol.Window) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	path := C.CString(a.Path)
	defer C.free(unsafe.Pointer(path))
	if C.cuActivateApp(path, C.int(prior.PID)) == 0 {
		return ErrApplication
	}
	// Opening is asynchronous. Poll focus only, never issue another launch.
	for i := 0; i < 100; i++ {
		if w, e := s.Foreground(ctx); e == nil && a.Matches(w) && (prior.PID == 0 || w == prior) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return ErrApplication
}

// Discover only top-level application bundles. Discovery never launches an app.
func CandidatePaths() []string {
	dirs := []string{"/Applications", "/System/Applications"}
	if home, e := os.UserHomeDir(); e == nil {
		dirs = append(dirs, filepath.Join(home, "Applications"))
	}
	var paths []string
	for _, dir := range dirs {
		items, _ := os.ReadDir(dir)
		for _, item := range items {
			if item.IsDir() && strings.EqualFold(filepath.Ext(item.Name()), ".app") {
				paths = append(paths, filepath.Join(dir, item.Name()))
			}
		}
	}
	return paths
}
