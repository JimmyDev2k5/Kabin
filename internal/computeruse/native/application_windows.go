package native

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"kabin/internal/uicontrol"
)

func customAllowed(path string) bool {
	if !strings.EqualFold(filepath.Ext(path), ".exe") || len(filepath.VolumeName(path)) != 2 || strings.Contains(path[2:], ":") {
		return false
	}
	switch strings.ToLower(filepath.Base(path)) {
	case "kabin.exe", "kabin computer use.exe", "chrome.exe", "notepad.exe", "winword.exe", "mspaint.exe", "calculatorapp.exe", "calc.exe", "explorer.exe",
		"cmd.exe", "powershell.exe", "pwsh.exe", "powershell_ise.exe", "windowsterminal.exe", "wt.exe", "conhost.exe", "credentialuibroker.exe", "consent.exe", "applicationframehost.exe", "wscript.exe", "cscript.exe", "mshta.exe", "rundll32.exe", "regedit.exe", "mmc.exe":
		return false
	}
	st, e := os.Stat(path)
	return e == nil && st.Mode().IsRegular()
}

func (System) Applications() []Application {
	sys, e := windows.GetSystemDirectory()
	if e != nil {
		return nil
	}
	win, e := windows.GetWindowsDirectory()
	if e != nil {
		return nil
	}
	apps := []Application{
		{"notepad", Editor, filepath.Join(sys, "notepad.exe")},
		{"calculator", "Calculator", filepath.Join(sys, "calc.exe")},
		{"paint", "Paint", filepath.Join(sys, "mspaint.exe")},
		{"explorer", "File Explorer", filepath.Join(win, "explorer.exe")},
	}
	if path := registeredExe("WINWORD.EXE"); path != "" {
		apps = append(apps, Application{"word", "Microsoft Word", path})
	}
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_ProgramFiles, windows.FOLDERID_ProgramFilesX86, windows.FOLDERID_LocalAppData} {
		dir, e := windows.KnownFolderPath(id, 0)
		if e != nil {
			continue
		}
		path := filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe")
		if st, e := os.Stat(path); e == nil && st.Mode().IsRegular() {
			apps = append(apps, Application{"chrome", "Google Chrome", path})
			break
		}
	}
	installed := apps[:0]
	for _, app := range apps {
		if st, err := os.Stat(app.Path); err == nil && st.Mode().IsRegular() {
			installed = append(installed, app)
		}
	}
	return installed
}

func appPathMatches(a Application, w uicontrol.Window) bool {
	if strings.EqualFold(a.Path, w.Path) {
		return true
	}
	switch a.Key {
	case "notepad":
		dir := filepath.Dir(w.Path)
		if filepath.Base(dir) == "notepad" {
			dir = filepath.Dir(dir)
		}
		return strings.HasPrefix(w.Path, `c:\program files\windowsapps\microsoft.windowsnotepad_`) && strings.HasSuffix(dir, "__8wekyb3d8bbwe") && filepath.Base(w.Path) == "notepad.exe"
	case "calculator":
		return packageMatches(w.PID, "windowscalculator")
	case "paint":
		return packageMatches(w.PID, "paint")
	}
	return false
}

func appWindowPID(h uintptr) uint32 {
	var pid uint32
	ui("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
	if windowString(h, "GetClassNameW") == "ApplicationFrameWindow" {
		child := ui("FindWindowExW", h, 0, uintptr(unsafe.Pointer(str("Windows.UI.Core.CoreWindow"))), 0)
		if child != 0 {
			ui("GetWindowThreadProcessId", child, uintptr(unsafe.Pointer(&pid)))
		}
	}
	return pid
}
func matchingWindow(a Application, prior uicontrol.Window) uintptr {
	var h uintptr
	for i := 0; i < 512; i++ {
		h = ui("FindWindowExW", 0, h, 0, 0)
		if h == 0 {
			break
		}
		if prior.Handle != 0 && h != prior.Handle || ui("IsWindowVisible", h) == 0 || ui("GetWindow", h, 4) != 0 || ui("GetLastActivePopup", h) != h {
			continue
		}
		if a.Key == "explorer" && windowString(h, "GetClassNameW") != "CabinetWClass" {
			continue
		}
		pid := appWindowPID(h)
		if pid != 0 && (prior.PID == 0 || pid == prior.PID) && a.Matches(uicontrol.Window{Key: a.Key, PID: pid, Path: processPath(pid)}) {
			return h
		}
	}
	return 0
}

func (s System) Activate(ctx context.Context, a Application, prior uicontrol.Window) error {
	p := panel.Load()
	if !p.permitted(ctx) {
		return ErrRevoked
	}
	h := matchingWindow(a, prior)
	if !p.permitted(ctx) {
		return ErrRevoked
	}
	if h == 0 {
		if prior.PID != 0 {
			return ErrApplication
		}
		cmd := exec.Command(a.Path)
		if e := cmd.Start(); e != nil {
			return ErrApplication
		}
		go cmd.Wait()
	}
	// Foreground requests can be denied by Windows. Never send synthetic
	// keystrokes or attach to another input queue to force activation.
	for i := 0; i < 100; i++ {
		if !p.permitted(ctx) {
			return ErrRevoked
		}
		if i%5 == 0 && (h == 0 || h != ui("GetForegroundWindow")) {
			h = matchingWindow(a, prior)
		}
		if h != 0 && i%5 == 0 && h != ui("GetForegroundWindow") && p.permitted(ctx) {
			if ui("IsIconic", h) != 0 {
				ui("ShowWindowAsync", h, 9)
			}
			ui("SetForegroundWindow", h)
		}
		if w, e := s.Foreground(ctx); e == nil && a.Matches(w) && (prior.PID == 0 || w == prior) && (a.Key != "explorer" || windowString(w.Handle, "GetClassNameW") == "CabinetWClass") {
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

// Preserve system-wide registrations for built-in identities across versions.
// Per-user App Paths entries are candidates only, never implicit grants.
func registeredExe(name string) string {
	for _, view := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\Microsoft\Windows\CurrentVersion\App Paths\`+name, registry.QUERY_VALUE|view)
		if err != nil {
			continue
		}
		path := exePath(key, name)
		key.Close()
		if path != "" {
			return path
		}
	}
	return ""
}
func exePath(key registry.Key, name string) string {
	path, kind, e := key.GetStringValue("")
	if e != nil {
		return ""
	}
	if kind == registry.EXPAND_SZ {
		path, e = registry.ExpandString(path)
		if e != nil {
			return ""
		}
	}
	path = strings.Trim(path, `"`)
	if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) != 2 || !strings.EqualFold(filepath.Base(path), name) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return ""
	}
	return filepath.Clean(path)
}

// App Paths contains installed executable paths. Ignore command lines, UNC
// paths and unresolved values. Applications outside this index use the picker.
func CandidatePaths() []string {
	var paths []string
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		root, e := registry.OpenKey(hive, `Software\Microsoft\Windows\CurrentVersion\App Paths`, registry.READ)
		if e != nil {
			continue
		}
		names, _ := root.ReadSubKeyNames(-1)
		for _, name := range names {
			k, e := registry.OpenKey(root, name, registry.QUERY_VALUE)
			if e != nil {
				continue
			}
			path := exePath(k, name)
			k.Close()
			if path != "" {
				paths = append(paths, path)
			}

		}
		root.Close()
	}
	return paths
}
