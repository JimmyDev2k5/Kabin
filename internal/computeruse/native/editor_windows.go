package native

import (
	"context"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func Accessibility() bool { return true }

// Pin the process handle, root window and its focused multiline Edit control.
// Never send to the foreground HWND or simulate keys through the system queue.
type notepadDraft struct {
	panel        *winPanel
	pid          uint32
	process      windows.Handle
	window, edit uintptr
	class        string
}

func windowString(hwnd uintptr, proc string) string {
	var buf [256]uint16
	n := ui(proc, hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)-1) {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
func focusedEdit(hwnd uintptr, pid uint32) uintptr {
	var owner uint32
	thread := ui("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&owner)))
	if thread == 0 || owner != pid || ui("GetLastActivePopup", hwnd) != hwnd || ui("IsWindowEnabled", hwnd) == 0 {
		return 0
	}
	var info windows.GUIThreadInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if windows.GetGUIThreadInfo(uint32(thread), &info) != nil || uintptr(info.Active) != hwnd || info.MenuOwner != 0 || info.Capture != 0 || info.MoveSize != 0 {
		return 0
	}
	h := uintptr(info.Focus)
	if h == 0 || ui("GetAncestor", h, 2) != hwnd || ui("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&owner))) != thread ||
		owner != pid || ui("IsWindowVisible", h) == 0 || ui("IsWindowEnabled", h) == 0 || ui("IsWindowUnicode", h) == 0 {
		return 0
	}
	style := ui("GetWindowLongW", h, ^uintptr(15)) // GWL_STYLE
	if style&4 == 0 || style&(0x20|0x800) != 0 {
		return 0
	} // multiline, neither password nor readonly
	return h
}
func (System) CheckBlank(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	d := &notepadDraft{panel: panel.Load(), window: ui("GetForegroundWindow"), pid: editorPID()}
	if d.pid == 0 || d.window == 0 || !strings.EqualFold(windowString(d.window, "GetClassNameW"), "Notepad") {
		return ErrBlank
	}
	d.edit = focusedEdit(d.window, d.pid)
	if d.edit == 0 {
		return ErrBlank
	}
	d.class = strings.ToLower(windowString(d.edit, "GetClassNameW"))
	if d.class != "edit" && d.class != "richeditd2dpt" {
		return ErrBlank
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, d.pid)
	if err != nil {
		return ErrBlank
	}
	d.process = h
	if !d.matches(ctx, "") {
		d.Close()
		return ErrBlank
	}
	d.Close()
	return nil
}
func (d *notepadDraft) Close() {
	if d.process != 0 {
		windows.CloseHandle(d.process)
		d.process = 0
	}
}
func (d *notepadDraft) active(ctx context.Context) bool {
	p := d.panel
	if ctx.Err() != nil || p == nil || p != panel.Load() || p.closing.Load() || p.revoked.Load() || p.cmd.Load() != 0 ||
		time.Now().UnixMilli()-p.health.Load() > 300 || !Ready() || p.last.Load() != input() {
		return false
	}
	status, err := windows.WaitForSingleObject(d.process, 0)
	return err == nil && status == 258 && ui("GetForegroundWindow") == d.window && editorPID() == d.pid &&
		focusedEdit(d.window, d.pid) == d.edit && strings.EqualFold(windowString(d.edit, "GetClassNameW"), d.class)
}

// All messages are below WM_USER so User32 marshals the arguments. Wait for
// the actual handler with SMTO_BLOCK | SMTO_ABORTIFHUNG | SMTO_ERRORONEXIT.
//
//go:uintptrescapes
func (d *notepadDraft) send(msg, w, l uintptr) (uintptr, bool) {
	var result uintptr
	ok := ui("SendMessageTimeoutW", d.edit, msg, w, l, 0x23, 600, uintptr(unsafe.Pointer(&result)))
	return result, ok != 0
}
func (d *notepadDraft) matches(ctx context.Context, expected string) bool {
	if !d.active(ctx) {
		return false
	}
	if expected == "" {
		switch windowString(d.window, "GetWindowTextW") {
		case "Untitled - Notepad", "Không có tiêu đề - Notepad", "Chưa có tiêu đề - Notepad":
		default:
			return false
		}
	}
	units, err := windows.UTF16FromString(expected)
	if err != nil {
		return false
	}
	n := uintptr(len(units) - 1)
	if size, ok := d.send(0x000e, 0, 0); !ok || size != n {
		return false
	} // WM_GETTEXTLENGTH
	if sel, ok := d.send(0x00b0, 0, 0); !ok || sel != (n<<16|n) {
		return false
	} // EM_GETSEL
	if n > 0 {
		if !d.active(ctx) {
			return false
		}
		buf := make([]uint16, n+2)
		size, ok := d.send(0x000d, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0]))) // WM_GETTEXT
		if !ok || size != n || windows.UTF16ToString(buf) != expected {
			return false
		}
	}
	return d.active(ctx)
}
