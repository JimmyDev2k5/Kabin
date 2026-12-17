package native

import (
	"context"
	"errors"
	"fmt"
	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

var errTarget = errors.New("Không xác minh được cửa sổ hoặc nút điều khiển. Hãy kiểm tra ứng dụng đang mở.")
var automationDLL = windows.NewLazySystemDLL("oleaut32.dll")

// IUIAutomation::CreatePropertyCondition receives a VARIANT by value
// (passed indirectly by the Windows x64 ABI). Only constant AutomationIds.
func findControl(client, root *comObject, id string) *comObject {
	bstr, _, _ := automationDLL.NewProc("SysAllocString").Call(uintptr(unsafe.Pointer(str(id))))
	if bstr == 0 {
		return nil
	}
	defer automationDLL.NewProc("SysFreeString").Call(bstr)
	variant := [3]uint64{8, uint64(bstr), 0}
	var cond, el *comObject
	if !client.call(23, 30011, uintptr(unsafe.Pointer(&variant)), uintptr(unsafe.Pointer(&cond))) || cond == nil {
		return nil
	}
	defer cond.release()
	if !root.call(5, 4, uintptr(unsafe.Pointer(cond)), uintptr(unsafe.Pointer(&el))) {
		return nil
	}
	return el
}
func automationName(el *comObject) string {
	var b *uint16
	if !el.call(23, uintptr(unsafe.Pointer(&b))) || b == nil {
		return ""
	}
	defer automationDLL.NewProc("SysFreeString").Call(uintptr(unsafe.Pointer(b)))
	return windows.UTF16PtrToString(b)
}
func automationPID(el *comObject) uint32 {
	var pid uint32
	if !el.call(20, uintptr(unsafe.Pointer(&pid))) {
		return 0
	}
	return pid
}
func packageMatches(pid uint32, app string) bool {
	path := processPath(pid)
	base := filepath.Base(path)
	dir := filepath.Dir(path)
	if app == "paint" && filepath.Base(dir) == "paintapp" {
		dir = filepath.Dir(dir)
	}
	return strings.HasSuffix(dir, "__8wekyb3d8bbwe") && strings.HasPrefix(dir, `c:\program files\windowsapps\microsoft.`+app+"_") &&
		((app == "windowscalculator" && base == "calculatorapp.exe") || (app == "paint" && base == "mspaint.exe"))
}
func (p *winPanel) permitted(ctx context.Context) bool {
	return ctx.Err() == nil && p != nil && p == panel.Load() && !p.revoked.Load() && !p.closing.Load() && p.cmd.Load() == 0 && p.last.Load() == input() && time.Now().UnixMilli()-p.health.Load() < 300 && Ready()
}

type appWindow struct {
	client, root *comObject
	hwnd         uintptr
	pid          uint32
	p            *winPanel
	foreground   bool
}

func (w appWindow) active(ctx context.Context) bool {
	return w.p.permitted(ctx) && (!w.foreground || w.hwnd == ui("GetForegroundWindow")) && ui("IsWindowVisible", w.hwnd) != 0 && ui("GetLastActivePopup", w.hwnd) == w.hwnd
}

// Only bind to a newly created app window. Packaged apps may start behind
// Chat. UIA targets the verified element directly, without global keystrokes.
func appWindows(app string) []uintptr {
	var handles []uintptr
	class := "ApplicationFrameWindow"
	if app == "paint" {
		class = "MSPaintApp"
	} else if app == "word" {
		class = "OpusApp"
	}
	var h uintptr
	for i := 0; i < 128; i++ {
		h = ui("FindWindowExW", 0, h, uintptr(unsafe.Pointer(str(class))), 0)
		if h == 0 {
			break
		}
		handles = append(handles, h)
	}
	return handles
}
func (w appWindow) button(ctx context.Context, id string, toggle bool) error {
	el := findControl(w.client, w.root, id)
	if el == nil {
		return errTarget
	}
	defer el.release()
	if automationPID(el) != w.pid {
		return errTarget
	}
	patternID := uintptr(10000) // Invoke
	if toggle {
		patternID = 10015
	}
	var pat *comObject
	if !el.call(16, patternID, uintptr(unsafe.Pointer(&pat))) || pat == nil {
		return errTarget
	}
	defer pat.release()
	var bounds windows.Rect
	var target pointerTarget
	visible := false
	// IUIAutomationElement::get_CurrentBoundingRectangle is visual only.
	if w.hwnd == ui("GetForegroundWindow") && el.call(43, uintptr(unsafe.Pointer(&bounds))) && bounds.Right > bounds.Left && bounds.Bottom > bounds.Top {
		visible = true
		target.point = screenPoint{X: (bounds.Left + bounds.Right) / 2, Y: (bounds.Top + bounds.Bottom) / 2}
		target.stage = clickCursor
		if toggle {
			target.stage = selectCursor
		}
		w.p.target.Store(&target)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(185 * time.Millisecond):
		}
	}
	var state int32
	if toggle {
		if !pat.call(4, uintptr(unsafe.Pointer(&state))) {
			return errTarget
		}
		if state == 1 {
			return nil
		}
	}
	if !w.active(ctx) {
		return ErrRevoked
	}
	if !pat.call(3) {
		return errTarget
	}
	// Give the provider time to publish its new state even when the
	// calculator is behind another app and has no visible cursor.
	settle := 75 * time.Millisecond
	if visible {
		press := target
		press.pressed = time.Now()
		w.p.target.Store(&press)
		settle = 130 * time.Millisecond
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(settle):
	}
	if toggle {
		for i := 0; i < 15 && w.active(ctx); i++ {
			if pat.call(4, uintptr(unsafe.Pointer(&state))) && state == 1 {
				return nil
			}
			time.Sleep(40 * time.Millisecond)
		}
		return errTarget
	}
	return nil
}
func (w appWindow) calculate(ctx context.Context, display *comObject, expr string) (string, error) {
	keys := map[rune]string{'+': "plusButton", '-': "minusButton", '*': "multiplyButton", '/': "divideButton", '=': "equalButton"}
	if !strings.HasSuffix(automationName(display), " 0") {
		return "", errors.New("Calculator cần màn hình mới ở số 0.")
	}
	for _, c := range expr + "=" {
		id := keys[c]
		if c >= '0' && c <= '9' {
			id = "num" + string(c) + "Button"
		}
		if id == "" {
			return "", errTarget
		}
		if err := w.button(ctx, id, false); err != nil {
			return "", err
		}
	}
	if !w.active(ctx) {
		return "", ErrRevoked
	}
	name := automationName(display)
	if name == "" {
		return "", errTarget
	}
	return fmt.Sprintf("Calculator · %s → %s", expr, name), nil
}

// Only fixed programs, package IDs and known folders can be launched.
func (System) WindowsAction(ctx context.Context, action, value string) (string, error) {
	if action == "word" || action == "word_write" {
		return openWord(ctx, value)
	}
	p := panel.Load()
	if !p.permitted(ctx) {
		return "", ErrRevoked
	}
	defer p.target.Store(nil)
	win, err := windows.GetWindowsDirectory()
	if err != nil {
		return "", err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	var cmd *exec.Cmd
	var app, control, folderPath string
	switch action {
	case "calculator", "calculate":
		cmd = exec.Command(filepath.Join(sys, "calc.exe"))
		app, control = "windowscalculator", "CalculatorResults"
	case "paint", "pencil", "eraser":
		cmd = exec.Command(filepath.Join(win, "explorer.exe"), `shell:AppsFolder\Microsoft.Paint_8wekyb3d8bbwe!App`)
		app, control = "paint", "PencilTool"
		if action == "eraser" {
			control = "EraserTool"
		}
	case "downloads", "documents", "pictures":
		folder := map[string]*windows.KNOWNFOLDERID{"downloads": windows.FOLDERID_Downloads, "documents": windows.FOLDERID_Documents, "pictures": windows.FOLDERID_Pictures}[action]
		path, e := windows.KnownFolderPath(folder, 0)
		if e != nil || !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
			return "", errTarget
		}
		folderPath = path
		cmd = exec.Command(filepath.Join(win, "explorer.exe"), path)
	default:
		return "", errTarget
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := windows.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return "", errTarget
	}
	defer ole.NewProc("CoUninitialize").Call()
	cls, _ := windows.GUIDFromString("{FF48DBA4-60EF-4201-AA87-54103EEF594E}")
	iid, _ := windows.GUIDFromString("{30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}")
	var client *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&client)))
	if int32(hr) < 0 || client == nil {
		return "", errTarget
	}
	defer client.release()
	existing := map[uintptr]bool{}
	if app != "" {
		for _, h := range appWindows(app) {
			existing[h] = true
		}
	}
	if !p.permitted(ctx) {
		return "", ErrRevoked
	}
	if cmd.Start() != nil {
		return "", errors.New("Không mở được ứng dụng Windows.")
	}
	go cmd.Wait()
	for i := 0; i < 60; i++ {
		time.Sleep(100 * time.Millisecond)
		if !p.permitted(ctx) {
			return "", ErrRevoked
		}
		if app == "" {
			if explorerHasFolder(folderPath) {
				return "File Explorer · " + action, nil
			}
			continue
		}
		for _, hwnd := range appWindows(app) {
			if existing[hwnd] || ui("IsWindowVisible", hwnd) == 0 {
				continue
			}
			var pid uint32
			ui("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
			if !packageMatches(pid, app) && !(app == "windowscalculator" && strings.EqualFold(processPath(pid), filepath.Join(sys, "ApplicationFrameHost.exe"))) {
				continue
			}
			var root *comObject
			if !client.call(6, hwnd, uintptr(unsafe.Pointer(&root))) || root == nil {
				continue
			}
			el := findControl(client, root, control)
			if el == nil {
				root.release()
				continue
			}
			owner := automationPID(el)
			if !packageMatches(owner, app) {
				el.release()
				root.release()
				continue
			}
			defer root.release()
			defer el.release()
			w := appWindow{client, root, hwnd, owner, p, hwnd == ui("GetForegroundWindow")}
			if !w.active(ctx) {
				return "", ErrRevoked
			}
			switch action {
			case "calculate":
				return w.calculate(ctx, el, value)
			case "calculator":
				return "Đã mở Calculator.", nil
			case "paint":
				return "Đã mở Paint.", nil
			default:
				if e := w.button(ctx, control, true); e != nil {
					return "", e
				}
				return "Paint · " + map[string]string{"pencil": "Đã chọn bút chì.", "eraser": "Đã chọn tẩy."}[action], nil
			}
		}
	}
	return "", errTarget
}

// Explorer may reuse a tab or open behind another app. Check the actual
// Shell location instead of assuming the foreground window is the target.
func explorerHasFolder(path string) bool {
	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return false
	}
	defer unknown.Release()
	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return false
	}
	defer shell.Release()
	list, err := oleutil.CallMethod(shell, "Windows")
	if err != nil {
		return false
	}
	defer list.Clear()
	windows := list.ToIDispatch()
	if windows == nil {
		return false
	}
	count, err := oleutil.GetProperty(windows, "Count")
	if err != nil {
		return false
	}
	defer count.Clear()
	for i := 0; i < min(int(count.Val), 128); i++ {
		item, err := oleutil.CallMethod(windows, "Item", i)
		if err != nil {
			continue
		}
		if d := item.ToIDispatch(); d != nil {
			loc, err := oleutil.GetProperty(d, "LocationURL")
			if err == nil {
				u, e := url.Parse(loc.ToString())
				loc.Clear()
				if e == nil && u.Scheme == "file" && u.Host == "" && strings.EqualFold(filepath.FromSlash(strings.TrimPrefix(u.Path, "/")), path) {
					item.Clear()
					return true
				}
			}
		}
		item.Clear()
	}
	return false
}
