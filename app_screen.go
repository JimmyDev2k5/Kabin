package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"kabin/internal/acp"
	"kabin/internal/store"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"kabin/internal/screenai"
)

// CaptureRegion only stages a selection locally. Sending uses the normal chat flow.
func (a *App) CaptureRegion() (string, error) {
	if !a.captureMu.TryLock() {
		return "", nil
	}
	defer a.captureMu.Unlock()
	return a.selectScreenRegion(true)
}

func (a *App) selectScreenRegion(hide bool) (string, error) {
	if err := screenai.CheckPermission(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	if hide {
		if screenai.HideCapturePanel() {
			defer screenai.RestoreCapturePanel()
		} else {
			runtime.WindowHide(a.ctx)
			defer runtime.WindowShow(a.ctx)
		}
		time.Sleep(230 * time.Millisecond)
	}
	return screenai.Capture(ctx)
}

func (a *App) RegisterScreenShortcut(key string, limit int64) bool {
	a.screenMu.Lock()
	defer a.screenMu.Unlock()
	if !screenai.Register(key, a.screenShortcut) {
		return false
	}
	a.screenLimit = limit
	return true
}

func (a *App) OpenScreenPanel(payload string) bool {
	return screenai.Panel(payload)
}

func (a *App) ShowScreenWorkspace() {
	runtime.Show(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

// The macOS shortcut must work even when WebKit is suspended or minimised.
// Do not activate Kabin or change Spaces until a region is selected.
func (a *App) screenShortcut() {
	if goruntime.GOOS != "darwin" {
		runtime.EventsEmit(a.ctx, "kabin:screen")
		return
	}
	a.screenMu.Lock()
	limit := a.screenLimit
	a.screenMu.Unlock()
	if limit <= 0 {
		// A hidden settings or answer panel still owns the shortcut. Restore
		// that panel without discarding a draft or capturing another region.
		if !screenai.Panel("") {
			a.ShowScreenWorkspace()
		}
		return
	}
	if !a.captureMu.TryLock() {
		return
	}
	defer a.captureMu.Unlock()
	captureShortcut(limit, a.ScreenStorage, func() (string, error) {
		return a.selectScreenRegion(false)
	}, func(png, issue string) {
		if issue != "" {
			a.ShowScreenWorkspace()
		}
		runtime.EventsEmit(a.ctx, "kabin:screen", png, issue)
	})
}

func captureShortcut(limit int64, usage func() (int64, error), selectRegion func() (string, error), present func(string, string)) {
	used, err := usage()
	if err != nil {
		present("", "storage")
		return
	}
	if used >= limit {
		present("", "full")
		return
	}
	png, err := selectRegion()
	if err != nil {
		present("", err.Error())
	} else if png != "" {
		present(png, "")
	}
}

// ScreenCaptureAllowed checks access without triggering a permission request.
func (a *App) ScreenCaptureAllowed() bool { return screenai.CaptureAllowed() }

func (a *App) ScreenStorage() (int64, error) {
	if a.store == nil {
		return 0, errors.New("storage unavailable")
	}
	return a.store.ScreenUsage(a.ctx)
}

type suggestionJob struct {
	id     string
	cancel context.CancelFunc
}

func (a *App) CancelScreenSuggestions(id string) {
	a.screenMu.Lock()
	defer a.screenMu.Unlock()
	if a.suggestions != nil && (id == "" || a.suggestions.id == id) {
		a.suggestions.cancel()
		a.suggestions = nil
	}
}

func (a *App) ScreenSuggestions(id, cli, model, data, locale string) ([]string, error) {
	if a.coord == nil || id == "" {
		return nil, errors.New("screen unavailable")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	job := &suggestionJob{id, cancel}
	a.screenMu.Lock()
	if a.suggestions != nil {
		a.suggestions.cancel()
	}
	a.suggestions = job
	a.screenMu.Unlock()
	defer func() {
		cancel()
		a.screenMu.Lock()
		if a.suggestions == job {
			a.suggestions = nil
		}
		a.screenMu.Unlock()
	}()
	language := "English"
	if locale == "vi" {
		language = "Vietnamese"
	}
	prompt := "Return only a JSON array of up to three short, distinct requests the user could ask about this screenshot, in " + language + ". Each is a self-contained request of at most 60 characters. Prefer useful, specific analysis, translation, or drafting. No actions, tool use or external access. Return [] if unreadable."
	raw, err := a.coord.ScreenText(ctx, cli, acp.PromptSelection{Model: model}, prompt, store.AttachmentPreview{Name: "Screen.png", MimeType: "image/png", Data: data})
	if err != nil || ctx.Err() != nil {
		return nil, errors.New("suggestions unavailable")
	}
	return parseSuggestions(raw), nil
}

func parseSuggestions(raw string) []string {
	start, end := strings.IndexByte(raw, '['), strings.LastIndexByte(raw, ']')
	var all, out []string
	if start < 0 || end <= start || json.Unmarshal([]byte(raw[start:end+1]), &all) != nil {
		return nil
	}
	for _, item := range all {
		item = strings.Join(strings.Fields(item), " ")
		if item != "" && utf8.RuneCountInString(item) <= 80 && !slices.Contains(out, item) {
			out = append(out, item)
		}
		if len(out) == 3 {
			break
		}
	}
	return out
}

func (a *App) ScreenImages() ([]store.ScreenImage, error) {
	if a.store == nil {
		return nil, errors.New("storage unavailable")
	}
	return a.store.ScreenImages(a.ctx)
}
func (a *App) RemoveScreenImage(id string) error {
	if a.store == nil {
		return errors.New("storage unavailable")
	}
	return a.store.RemoveScreenImage(a.ctx, id)
}

// SaveChatHTML exports source only to a user-chosen HTML file. Never execute it in the host.
func (a *App) SaveChatHTML(source string) error {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "HTML", DefaultFilename: "index.html", Filters: []runtime.FileFilter{{DisplayName: "HTML", Pattern: "*.html"}},
	})
	if err != nil || path == "" {
		return err
	}
	if !strings.EqualFold(filepath.Ext(path), ".html") {
		return errors.New("expected an .html extension")
	}
	return os.WriteFile(path, []byte(source), 0600)
}

func (a *App) OpenScreenPermission() error {
	if goruntime.GOOS != "darwin" {
		return errors.New("macOS only")
	}
	return exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture").Run()
}

// ChooseScreenImage reads only a file explicitly selected in the native dialog.
func (a *App) ChooseScreenImage() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Screen AI · PNG", Filters: []runtime.FileFilter{{DisplayName: "PNG", Pattern: "*.png"}}})
	if err != nil || path == "" {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	const limit = 10 << 20
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(raw) > limit {
		return "", errors.New("invalid image size")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || int64(cfg.Width)*int64(cfg.Height) > 40000000 {
		return "", errors.New("invalid PNG")
	}
	// Drop original metadata before sending.
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	var clean bytes.Buffer
	if err = png.Encode(&clean, img); err != nil || clean.Len() > limit {
		return "", errors.New("invalid image size")
	}
	return base64.StdEncoding.EncodeToString(clean.Bytes()), nil
}
