package computeruse

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"kabin/internal/computeruse/native"
	"kabin/internal/store"
	"kabin/internal/uicontrol"
)

type uiLauncher interface {
	Applications() []native.Application
	Activate(context.Context, native.Application, uicontrol.Window) error
}

type appChoice struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Foreground bool   `json:"foreground,omitempty"`
}

// Keep the original AX window/UIA handle or Chrome binding on every return.
// A new observation is mandatory before using any control again.
type liveApp struct {
	app     native.Application
	window  uicontrol.Window
	surface uicontrol.Surface
	source  string
	initial bool
	noPage  bool
	last    []string
}
type liveSession struct {
	*Service
	t        *task
	device   uiDevice
	launcher uiLauncher
	epoch    int
	apps     []*liveApp
	active   *liveApp
}

func (l *liveSession) close() {
	for _, a := range l.apps {
		if a.surface != nil {
			a.surface.Close()
		}
	}
}

func allowedApp(a *liveApp, p store.ComputerPreferences) bool {
	if a.app.Key == "other" {
		return p.Applications[a.app.Path] == a.app.Name
	}
	return p.Allowed[a.app.Key]
}

func (l *liveSession) checkActivation(ctx context.Context, a *liveApp) error {
	p, err := l.DB.ComputerPreferences(ctx)
	if err != nil {
		return err
	}
	if !allowedApp(a, p) {
		return native.ErrRevoked
	}
	if a.app.Key == "other" {
		checked, err := native.CustomApplication(a.app.Path)
		if err != nil || checked != a.app {
			return native.ErrApplication
		}
	}
	return nil
}

func (l *liveSession) discover(ctx context.Context) error {
	l.mu.Lock()
	l.epoch = l.t.epoch
	l.mu.Unlock()
	p, e := l.DB.ComputerPreferences(ctx)
	if e != nil {
		return e
	}
	front, frontErr := l.device.Foreground(ctx)
	if l.launcher != nil {
		for _, a := range grantedApps(l.launcher.Applications(), p) {
			entry := &liveApp{app: a, source: a.Name}
			entry.initial = frontErr == nil && a.Matches(front)
			l.apps = append(l.apps, entry)
		}
	}
	// Test devices without a launcher can bind only their current surface.
	// Production launchers must never add an ungranted foreground window.
	if l.launcher == nil && frontErr == nil && validLabel(front.Name) && !blockedUI.MatchString(front.Name) && (front.Key == "other" && p.Applications[front.Path] == front.Name || p.Allowed[front.Key]) {
		entry := &liveApp{app: native.Application{Key: front.Key, Name: front.Name, Path: front.Path}, window: front, source: front.Name, initial: true}
		l.apps = append(l.apps, entry)
		l.active = entry
		return l.bind(ctx, entry)
	}
	if len(l.apps) == 0 {
		return errors.New("Chưa có ứng dụng phù hợp. Hãy cấp quyền trong cài đặt Computer Use.")
	}
	return nil
}

func (l *liveSession) preview(r Request) string {
	provider := "Ollama trên máy"
	if l.t.autoCodex {
		provider = "Codex qua ACP"
	}
	var names []string
	for _, a := range l.apps {
		names = append(names, a.source)
	}
	return fmt.Sprintf("Cho phép Kabin mở và chuyển giữa các ứng dụng trong lượt này?\n%s\n\n%s\n\nKabin chuyển tên ứng dụng, nhãn và trạng thái điều khiển tới %s để chọn thao tác. Tối đa %d bước. Di chuột hoặc nhấn phím để tiếp quản.", strings.Join(names, ", "), r.Prompt, provider, maxLiveSteps)
}

// On explicit resume, recheck grants. Only the first foreground hint may be
// rebuilt. After a switch we must keep the exact bound window and document.
func (l *liveSession) refreshBeforePlanning(ctx context.Context) (bool, error) {
	l.mu.Lock()
	epoch := l.t.epoch
	l.mu.Unlock()
	if epoch == l.epoch {
		return false, nil
	}
	if l.launcher == nil {
		if l.active == nil {
			return false, native.ErrChanged
		}
		if err := l.checkActivation(ctx, l.active); err != nil {
			return false, err
		}
		l.epoch = epoch
		return true, l.valid(ctx)
	}
	fresh := &liveSession{Service: l.Service, t: l.t, device: l.device, launcher: l.launcher}
	if err := fresh.discover(ctx); err != nil {
		return false, err
	}
	if len(fresh.apps) != len(l.apps) {
		return false, native.ErrRevoked
	}
	for i, entry := range fresh.apps {
		if entry.app != l.apps[i].app {
			return false, native.ErrRevoked
		}
	}
	if l.active == nil {
		l.apps = fresh.apps
	}
	l.epoch = epoch
	return true, l.valid(ctx)
}

func (l *liveSession) running(ctx context.Context) error {
	l.mu.Lock()
	current := l.t.Phase == "running" && l.t.epoch == l.epoch
	l.mu.Unlock()
	if !current || ctx.Err() != nil || l.t.ctx.Err() != nil {
		return context.Canceled
	}
	return nil
}

func (l *liveSession) valid(ctx context.Context) error {
	if err := l.running(ctx); err != nil {
		return err
	}
	if l.active == nil {
		return nil
	}
	now, e := l.device.Foreground(ctx)
	if e != nil || now != l.active.window {
		return native.ErrChanged
	}
	return nil
}

// An approval temporarily puts Chat in front. Return only to the previously
// approved process. Keep the original DOM binding or native surface, which
// must still validate its window, document and control before any input.
func (l *liveSession) approveTarget(preview string) error {
	if err := l.liveApproval(l.t, preview, l.epoch); err != nil {
		return err
	}
	if l.Compact == nil || l.launcher == nil {
		return nil
	}
	a := l.active
	return l.step(l.t, native.CursorHidden, "Kiểm tra lại · "+a.source, func(ctx context.Context) error {
		if err := l.running(ctx); err != nil {
			return err
		}
		if !a.app.Matches(a.window) || a.surface == nil {
			return native.ErrChanged
		}
		if err := l.checkActivation(ctx, a); err != nil {
			return err
		}
		if now, err := l.device.Foreground(ctx); err == nil && now == a.window {
			return l.running(ctx)
		}
		if err := l.effect(l.t, ctx, "ui_switch", func() error {
			if err := l.running(ctx); err != nil {
				return err
			}
			return l.launcher.Activate(ctx, a.app, a.window)
		}); err != nil {
			return err
		}
		return l.valid(ctx)
	})
}

func (l *liveSession) bind(ctx context.Context, a *liveApp) error {
	if a.surface != nil || a.noPage {
		return nil
	}
	var e error
	if a.app.Key == "chrome" {
		b, ok := l.Web.(uiBrowser)
		if !ok {
			return native.ErrUnavailable
		}
		for i := 0; i < 50 && !l.Web.Connected(); i++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(150 * time.Millisecond):
			}
		}
		var origin string
		a.surface, origin, e = b.BindPage(ctx, l.t.ID)
		if e != nil {
			// Cold start may show the New Tab page. Allow app switching, but
			// never fall back to native browser controls or retry the binding.
			if l.launcher != nil && ctx.Err() == nil && l.Gate.Ready() && a.surface == nil {
				a.noPage = true
				a.source += " · chưa có tab HTTPS được phép"
				return nil
			}
			return e
		}
		if !domURL(origin) || !safeText(origin, 1024) {
			return ErrProposal
		}
		a.source += " · " + origin
	} else {
		// The process may reach the foreground several seconds before its first window.
		deadline := time.Now().Add(8 * time.Second)
		for {
			if e = l.valid(ctx); e != nil {
				return e
			}
			a.surface, e = l.device.BindUI(ctx, a.window)
			if !errors.Is(e, native.ErrUnavailable) || time.Now().After(deadline) {
				break
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(125 * time.Millisecond):
			}
		}
		if e != nil {
			return e
		}
	}
	if a.surface == nil {
		return native.ErrUnavailable
	}
	return nil
}

func (l *liveSession) switchTo(a *liveApp) error {
	first := a.surface == nil
	err := l.step(l.t, native.CursorOpen, "Mở hoặc chuyển đến · "+a.app.Name, func(ctx context.Context) error {
		if e := l.valid(ctx); e != nil {
			return e
		}
		if e := l.checkActivation(ctx, a); e != nil {
			return e
		}
		if e := l.effect(l.t, ctx, "ui_switch", func() error {
			if e := l.valid(ctx); e != nil {
				return e
			}
			return l.launcher.Activate(ctx, a.app, a.window)
		}); e != nil {
			return e
		}
		now, e := l.device.Foreground(ctx)
		if e != nil || !a.app.Matches(now) || a.window.PID != 0 && a.window != now {
			return native.ErrChanged
		}
		a.window = now
		l.active = a
		return l.bind(ctx, a)
	})
	if err != nil {
		return err
	}
	if first && a.app.Key == "chrome" && !a.noPage {
		return l.approveTarget("Cho phép đọc và điều khiển tab này trong cùng yêu cầu?\n" + a.source)
	}
	return nil
}

func (l *liveSession) observation(controls []uicontrol.Control, history []string) (Observation, map[string]int, map[string]*liveApp) {
	source := ""
	if l.active != nil {
		source = l.active.source
	}
	o, choices := uiObservation(source, controls, history)
	switches := map[string]*liveApp{}
	if l.launcher == nil {
		return o, choices, switches
	}
	if l.active == nil {
		o.Allowed = []string{"handoff"}
	}
	for i, a := range l.apps {
		active := l.active == a
		o.Apps = append(o.Apps, appChoice{i + 1, a.app.Name, active || l.active == nil && a.initial})
		if active {
			continue
		}
		k := fmt.Sprintf("switch:%d", i+1)
		switches[k] = a
		o.Allowed = append(o.Allowed, k)
		if len(a.last) > 0 && len(o.Previous) < 32 {
			o.Previous = append(o.Previous, a.last[:min(32-len(o.Previous), len(a.last))]...)
		}
	}
	return o, choices, switches
}

func (a *liveApp) remember(items []uiItem) {
	a.last = nil
	// Keep visible results ahead of navigation states in the bounded history.
	for _, resultsFirst := range []bool{true, false} {
		for _, item := range items {
			result := item.Role == "heading" || item.Role == "status"
			if result != resultsFirst || !result && item.State == "" {
				continue
			}
			line := a.app.Name + " · " + item.Label
			if item.State != "" {
				line += " " + item.State
			}
			a.last = append(a.last, line)
			if len(a.last) == 12 {
				return
			}
		}
	}
}
