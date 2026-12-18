package native

import (
	"context"
	"kabin/internal/uicontrol"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Caller keeps the OS thread locked until closeAutomation.
func automationClient() *comObject {
	ole := windows.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return nil
	}
	cls, _ := windows.GUIDFromString("{FF48DBA4-60EF-4201-AA87-54103EEF594E}")
	iid, _ := windows.GUIDFromString("{30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}")
	var client *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&client)))
	if int32(hr) < 0 || client == nil {
		ole.NewProc("CoUninitialize").Call()
		return nil
	}
	return client
}

func closeAutomation(client *comObject) {
	client.release()
	windows.NewLazySystemDLL("ole32.dll").NewProc("CoUninitialize").Call()
}

// Use the running program for permission checks. Application names never
// influence element discovery, UIA pattern selection or the action itself.
func (System) Foreground(ctx context.Context) (uicontrol.Window, error) {
	var w uicontrol.Window
	hwnd := ui("GetForegroundWindow")
	if !panel.Load().permitted(ctx) || hwnd == 0 || ui("IsWindowVisible", hwnd) == 0 || ui("GetLastActivePopup", hwnd) != hwnd {
		return w, ErrRevoked
	}
	var pid uint32
	ui("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
	path := processPath(pid)
	if filepath.Base(path) == "applicationframehost.exe" {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		client := automationClient()
		if client == nil {
			return w, errTarget
		}
		defer closeAutomation(client)
		var focus *comObject
		if !client.call(8, uintptr(unsafe.Pointer(&focus))) || focus == nil {
			return w, errTarget
		}
		pid = automationPID(focus)
		focus.release()
		path = processPath(pid)
	}
	if pid == 0 || int(pid) == os.Getpid() || path == "" || ui("GetForegroundWindow") != hwnd {
		return w, errTarget
	}
	name := filepath.Base(path)
	key := "other"
	switch name {
	case "chrome.exe":
		key = "chrome"
	case "notepad.exe":
		key = "notepad"
	case "winword.exe":
		key = "word"
	case "mspaint.exe":
		key = "paint"
	case "calculatorapp.exe", "calc.exe":
		key = "calculator"
	case "explorer.exe":
		key = "explorer"
	case "kabin.exe", "kabin computer use.exe", "cmd.exe", "powershell.exe", "pwsh.exe", "windowsterminal.exe", "conhost.exe", "credentialuibroker.exe", "consent.exe", "applicationframehost.exe":
		return w, errTarget
	}
	return uicontrol.Window{Key: key, Name: name, PID: pid, Handle: hwnd, Path: path}, nil
}

type winElement struct {
	el      *comObject
	control Control
	pattern uintptr
}
type winSurface struct {
	window uicontrol.Window
	client *comObject
	refs   []winElement
}

func (System) BindUI(ctx context.Context, w uicontrol.Window) (uicontrol.Surface, error) {
	now, e := (System{}).Foreground(ctx)
	if e != nil || now != w || w.Key == "chrome" {
		return nil, errTarget
	}
	client := automationClient()
	if client == nil {
		return nil, errTarget
	}
	return &winSurface{window: w, client: client}, nil
}
func (w *winSurface) clear() {
	for _, r := range w.refs {
		r.el.release()
	}
	w.refs = nil
}
func (w *winSurface) Close() { w.clear(); closeAutomation(w.client) }

func getPattern(el *comObject, id uintptr) *comObject {
	var p *comObject
	if !el.call(16, id, uintptr(unsafe.Pointer(&p))) {
		return nil
	}
	return p
}

// Compare in-process only. Never serialize existing document/field values.
func valueMatches(p *comObject, text string) bool {
	var b *uint16
	if !p.call(4, uintptr(unsafe.Pointer(&b))) || b == nil {
		return false
	}
	defer automationDLL.NewProc("SysFreeString").Call(uintptr(unsafe.Pointer(b)))
	n, _, _ := automationDLL.NewProc("SysStringLen").Call(uintptr(unsafe.Pointer(b)))
	want, err := windows.UTF16FromString(text)
	return err == nil && int(n) == len(want)-1 && windows.UTF16PtrToString(b) == text
}

func winControl(el *comObject) (Control, uintptr) {
	var kind, offscreen, password, enabled int32
	if !el.call(21, uintptr(unsafe.Pointer(&kind))) || !el.call(35, uintptr(unsafe.Pointer(&password))) || password != 0 ||
		!el.call(38, uintptr(unsafe.Pointer(&offscreen))) || offscreen != 0 ||
		!el.call(28, uintptr(unsafe.Pointer(&enabled))) || enabled == 0 {
		return Control{}, 0
	}
	var c Control
	pattern := uintptr(10000) // Invoke
	switch kind {
	case 50000:
		c.Role = "button"
	case 50002:
		c.Role = "checkbox"
		pattern = 10015
	case 50003:
		c.Role = "combobox"
	case 50004, 50030:
		c.Role = "textbox"
		pattern = 10002
	case 50005:
		c.Role = "link"
	case 50011:
		c.Role = "menuitem"
	case 50013:
		c.Role = "radio"
		pattern = 10010
	case 50019:
		c.Role = "tab"
		pattern = 10010
	default:
		return Control{}, 0
	}
	// A document name can be a file path. Never forward it.
	if kind != 50030 {
		c.Label = strings.TrimSpace(automationName(el))
	}
	if c.Label == "" && c.Role == "textbox" {
		c.Label = "Text area"
	}
	if c.Label == "" {
		return Control{}, 0
	}
	p := getPattern(el, pattern)
	if p == nil {
		return c, 0
	}
	defer p.release()
	c.Action = "click"
	var state int32
	switch pattern {
	case 10002:
		c.Action = ""
		if p.call(5, uintptr(unsafe.Pointer(&state))) && state == 0 && valueMatches(p, "") {
			c.State, c.Action = "empty", "fill"
		} else {
			c.State = "filled"
		}
	case 10015:
		if !p.call(4, uintptr(unsafe.Pointer(&state))) || state < 0 || state > 2 {
			return Control{}, 0
		}
		c.State = []string{"off", "on", "mixed"}[state]
	case 10010:
		if !p.call(6, uintptr(unsafe.Pointer(&state))) {
			return Control{}, 0
		}
		if state != 0 {
			c.State = "selected"
		} else {
			c.State = "off"
		}
	}
	return c, pattern
}

func (w *winSurface) active(ctx context.Context) bool {
	return panel.Load().permitted(ctx) && ui("GetForegroundWindow") == w.window.Handle && ui("GetLastActivePopup", w.window.Handle) == w.window.Handle
}

func (w *winSurface) Observe(ctx context.Context) ([]Control, error) {
	w.clear()
	if !w.active(ctx) {
		return nil, ErrRevoked
	}
	var root, condition, items *comObject
	if !w.client.call(6, w.window.Handle, uintptr(unsafe.Pointer(&root))) || root == nil {
		return nil, errTarget
	}
	defer root.release()
	if p := panel.Load(); p != nil && p.target.Load() == nil {
		var b windows.Rect
		if ui("GetWindowRect", w.window.Handle, uintptr(unsafe.Pointer(&b))) != 0 {
			p.target.Store(&pointerTarget{point: screenPoint{b.Left + (b.Right-b.Left)*2/3, b.Top + min(64, (b.Bottom-b.Top)/3)}})
		}
	}
	if !w.client.call(18, uintptr(unsafe.Pointer(&condition))) || condition == nil {
		return nil, errTarget
	}
	defer condition.release()
	if !root.call(6, 4, uintptr(unsafe.Pointer(condition)), uintptr(unsafe.Pointer(&items))) || items == nil {
		return nil, errTarget
	}
	defer items.release()
	var n int32
	if !items.call(3, uintptr(unsafe.Pointer(&n))) || n < 0 {
		return nil, errTarget
	}
	var out []Control
	for i := 0; i < min(int(n), 512) && len(out) < 64; i++ {
		if !w.active(ctx) {
			return nil, ErrRevoked
		}
		var el *comObject
		if !items.call(4, uintptr(i), uintptr(unsafe.Pointer(&el))) || el == nil {
			continue
		}
		if automationPID(el) == w.window.PID {
			if c, id := winControl(el); c.Role != "" {
				w.refs = append(w.refs, winElement{el, c, id})
				out = append(out, c)
				continue
			}
		}
		el.release()
	}
	if !w.active(ctx) {
		return nil, ErrRevoked
	}
	return out, nil
}

func (w *winSurface) Apply(ctx context.Context, index int, action, text string) error {
	if index < 0 || index >= len(w.refs) {
		return ErrChanged
	}
	old := w.refs[index]
	// IUIAutomationElement::get_CurrentBoundingRectangle. Use it only
	// for the visual cue, before the normal identity and focus recheck.
	var b windows.Rect
	if w.active(ctx) && old.el.call(43, uintptr(unsafe.Pointer(&b))) && b.Right > b.Left && b.Bottom > b.Top {
		x, y := (b.Right-b.Left)/2, (b.Bottom-b.Top)/2
		if action == "fill" {
			x = min(x, 24)
			y = min(y, 26)
		}
		if p := panel.Load(); p != nil {
			p.target.Store(&pointerTarget{point: screenPoint{b.Left + x, b.Top + y}, pressed: time.Now()})
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(160 * time.Millisecond):
		}
	}
	old.el.call(1) // keep the exact identity while refreshing descendants
	defer old.el.release()
	defer w.clear()
	if _, err := w.Observe(ctx); err != nil {
		return err
	}
	if index >= len(w.refs) {
		return ErrChanged
	}
	r := w.refs[index]
	var same int32
	if r.pattern == 0 || r.control != old.control || r.pattern != old.pattern || r.control.Action != action ||
		!w.client.call(3, uintptr(unsafe.Pointer(old.el)), uintptr(unsafe.Pointer(r.el)), uintptr(unsafe.Pointer(&same))) || same == 0 {
		return ErrChanged
	}
	p := getPattern(r.el, r.pattern)
	if p == nil {
		return ErrChanged
	}
	defer p.release()
	if action == "fill" && r.pattern == 10002 && Printable(text) {
		if !valueMatches(p, "") || !w.active(ctx) {
			return ErrChanged
		}
		value := str(text)
		ok := p.call(3, uintptr(unsafe.Pointer(value)))
		runtime.KeepAlive(value)
		if !ok || !w.active(ctx) || !valueMatches(p, text) {
			return ErrUnconfirmed
		}
		return nil
	}
	if action != "click" || text != "" || r.pattern == 10002 || !w.active(ctx) {
		return ErrChanged
	}
	if !p.call(3) {
		return ErrUnconfirmed
	}
	return nil
}
