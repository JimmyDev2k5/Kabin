package main

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kabin/internal/browseruse/chromehost"
	"kabin/internal/computeruse"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"kabin/internal/minibar"
	"kabin/internal/store"
)

type ComputerReadiness struct {
	Mini          bool                      `json:"mini"`
	Preferences   store.ComputerPreferences `json:"preferences"`
	Accessibility bool                      `json:"accessibility"`
	HelperError   string                    `json:"helperError,omitempty"`
	Apps          []computeruse.AppOption   `json:"apps"`
	Enabled       bool                      `json:"enabled"`
	Generation    string                    `json:"generation"`
	Platform      string                    `json:"platform"`
	Available     bool                      `json:"available"`
	Browser       bool                      `json:"browser"`
	Planner       bool                      `json:"planner"`
	Blocked       bool                      `json:"blocked"`
}

var unavailable = errors.New("Computer Use chưa sẵn sàng. Hãy kiểm tra phiên Kabin đang chạy.")

func requestKey(dir string) []byte {
	path := filepath.Join(dir, "submission.key")
	key, e := os.ReadFile(path)
	if e == nil && len(key) == 32 {
		return key
	}
	if !os.IsNotExist(e) {
		return nil
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil
	}
	key = make([]byte, 32)
	rand.Read(key)
	_, e = f.Write(key)
	if f.Close() != nil || e != nil {
		return nil
	}
	return key
}
func (a *App) initComputer(dir string, g *control.Gate) {
	a.computer = &computeruse.Service{
		DB: a.store, Gate: g, Key: requestKey(dir),
		Device: &a.desktopAgent,
		Next:   computeruse.Planner(a.drivers),
		Live:   computeruse.OllamaUI,
		Emit:   func(v computeruse.Snapshot) { a.emitter.Emit("kabin:computer-task", v) },
		Compact: func(hide bool) {
			if a.ctx.Err() != nil {
				return
			}
			if hide {
				runtime.WindowMinimise(a.ctx)
				native.YieldAfterMinimize()
			} else {
				runtime.WindowUnminimise(a.ctx)
				// Deminiaturizing alone can leave the approval behind Chrome.
				if goruntime.GOOS == "darwin" {
					runtime.WindowShow(a.ctx)
				}
			}
		}}
	if a.browser != nil {
		a.computer.Web = a.browser
	}
}

func (a *App) SetupComputerChrome() (string, error) {
	return chromehost.Setup(func() error {
		if a.computer == nil || !a.computer.Enabled() || a.browser == nil {
			return unavailable
		}
		prefs, err := a.store.ComputerPreferences(a.ctx)
		if err != nil || !prefs.Allowed["chrome"] {
			return unavailable
		}
		if !a.computer.Gate.Ready() || a.computerRunning("") || a.browser.Connected() {
			return errors.New("Dừng tác vụ và ngắt kết nối Chrome trước khi cài lại.")
		}
		return nil
	})
}

func (a *App) computerRunning(id string) bool {
	v := a.GetComputerTask(id)
	return v != nil && v.Running
}
func (a *App) GetComputerUseReadiness() (ComputerReadiness, error) {
	if a.computer == nil {
		if a.startupErr != nil {
			return ComputerReadiness{}, a.startupErr
		}
		return ComputerReadiness{}, unavailable
	}
	prefs, e := a.store.ComputerPreferences(a.ctx)
	if e != nil {
		return ComputerReadiness{}, e
	}
	gen, e := a.store.Generation(a.ctx)
	enabled := a.computer.Enabled()
	var accessibility, available bool
	var helperError string
	if enabled {
		var err error
		accessibility, available, err = a.desktopAgent.Status()
		if err != nil {
			helperError = err.Error()
		}
	}
	return ComputerReadiness{Mini: a.miniStop != nil, Preferences: prefs, Accessibility: accessibility, HelperError: helperError, Apps: a.computer.AppOptions(prefs), Enabled: enabled, Generation: gen, Platform: goruntime.GOOS, Available: available, Browser: a.browser != nil && a.browser.Connected(), Planner: a.computer.Next != nil, Blocked: !a.computer.Gate.Ready()}, e
}
func (a *App) SetComputerPreference(key string, on bool) error {
	if a.computer == nil {
		return unavailable
	}
	if key == "addApplication" && on {
		options := runtime.OpenDialogOptions{Title: "Chọn ứng dụng cho phép Kabin mở và điều khiển"}
		pattern := "*.exe"
		if goruntime.GOOS == "darwin" {
			options.DefaultDirectory = "/Applications"
			pattern = "*.app"
		}
		options.Filters = []runtime.FileFilter{{DisplayName: "Application", Pattern: pattern}}
		path, e := runtime.OpenFileDialog(a.ctx, options)
		if e != nil || path == "" {
			return e
		}
		return a.computer.GrantApplication(path)
	}
	return a.computer.SetPreference(key, on)
}

func (a *App) OpenComputerPermission(kind string) error {
	if a.computer == nil || !a.computer.Enabled() {
		return unavailable
	}
	if kind != "accessibility" || goruntime.GOOS != "darwin" {
		return unavailable
	}
	return a.desktopAgent.RequestAccess()
}
func (a *App) SetComputerUseEnabled(on bool) error {
	if a.computer == nil {
		return unavailable
	}
	err := a.computer.Enable(on)
	if a.miniStop != nil && err == nil {
		if on {
			minibar.Show(miniMark, false)
		} else {
			minibar.Hide()
		}
	}
	if !on {
		a.desktopAgent.Shutdown()
	}
	return err
}
func (a *App) RouteComputerPrompt(r computeruse.Request) string {
	if !r.Explicit && (a.computer == nil || !a.computer.Enabled()) {
		return "existing"
	}
	return computeruse.Route(r)
}
func (a *App) StartComputerTask(r computeruse.Request) (computeruse.Snapshot, error) {
	if a.computer == nil {
		return computeruse.Snapshot{}, unavailable
	}
	return a.computer.Start(r)
}
func (a *App) GetComputerTask(id string) *computeruse.Snapshot {
	if a.computer == nil {
		return nil
	}
	return a.computer.Snapshot(id)
}
func (a *App) computerControl(id, action string, rev int, token string) error {
	if a.computer == nil {
		return unavailable
	}
	return a.computer.Control(id, action, rev, token)
}
func (a *App) PauseComputerTask(id string) error { return a.computerControl(id, "pause", 0, "") }
func (a *App) ResumeComputerTask(id string, rev int) error {
	return a.computerControl(id, "resume", rev, "")
}
func (a *App) StopComputerTask(id string) error { return a.computerControl(id, "stop", 0, "") }
func (a *App) ResolveComputerApproval(id string, rev int, token string, allow bool) error {
	action := "deny"
	if allow {
		action = "allow"
	}
	return a.computerControl(id, action, rev, token)
}
