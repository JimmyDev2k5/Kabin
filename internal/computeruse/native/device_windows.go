package native

import (
	"errors"
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const Editor = "Notepad"

var user = windows.NewLazySystemDLL("user32.dll")
var procedures sync.Map

//go:uintptrescapes
func ui(n string, a ...uintptr) uintptr {
	proc, ok := procedures.Load(n)
	if !ok {
		proc, _ = procedures.LoadOrStore(n, user.NewProc(n))
	}
	v, _, _ := proc.(*windows.LazyProc).Call(a...)
	return v
}
func str(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }
func input() uint32 {
	v := [2]uint32{8, 0}
	if ui("GetLastInputInfo", uintptr(unsafe.Pointer(&v))) == 0 {
		return 0
	}
	return v[1]
}
func Ready() bool {
	h := ui("OpenInputDesktop", 0, 0, 1)
	if h == 0 {
		return false
	}
	ui("CloseDesktop", h)
	return input() != 0
}

type winPanel struct {
	target                            atomic.Pointer[pointerTarget]
	cmd                               atomic.Int32
	button, window                    uintptr
	status                            string
	scale                             float64
	last                              atomic.Uint32
	closing, paused, changed, revoked atomic.Bool
	actions                           chan func()
	health                            atomic.Int64
	done                              chan struct{}
}

var panel atomic.Pointer[winPanel]
var prev uintptr
var windowProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
	if p := panel.Load(); p != nil && p.draw(h, m, l) {
		if m == 0xf {
			return 0
		}
		return 1
	}
	if p := panel.Load(); p != nil && m == 273 {
		switch w & 65535 {
		case 1:
			if p.paused.Load() {
				p.cmd.CompareAndSwap(0, Resume)
			} else {
				p.cmd.CompareAndSwap(0, Pause)
			}
		case 2:
			p.cmd.Store(Stop)
		}
		return 0
	}
	return ui("CallWindowProcW", prev, h, m, w, l)
})
var watchProc = syscall.NewCallback(func(code, w, l uintptr) uintptr {
	if int32(code) >= 0 {
		if p := panel.Load(); p != nil {
			p.revoked.Store(true)
			p.changed.Store(true)
		}
	}
	return ui("CallNextHookEx", 0, code, w, l)
})

func (System) Open(text string) (Panel, error) {
	p := &winPanel{done: make(chan struct{}), actions: make(chan func())}
	ok := make(chan bool)
	go p.run(ok, text)
	if !<-ok {
		return nil, ErrUnavailable
	}
	return p, nil
}
func (p *winPanel) run(ok chan bool, text string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(p.done)
	if !Ready() || !panel.CompareAndSwap(nil, p) {
		ok <- false
		return
	}
	defer panel.Store(nil)
	kh := ui("SetWindowsHookExW", 13, watchProc, 0, 0)
	mh := ui("SetWindowsHookExW", 14, watchProc, 0, 0)
	defer ui("UnhookWindowsHookEx", kh)
	defer ui("UnhookWindowsHookEx", mh)
	if kh == 0 || mh == 0 {
		ok <- false
		return
	}
	create := func(ex uintptr, c, t string, style, x, y, w, h, parent, id uintptr) uintptr {
		class, label := str(c), str(t)
		v := ui("CreateWindowExW", ex, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(label)), style, x, y, w, h, parent, id, 0, 0)
		runtime.KeepAlive(class)
		runtime.KeepAlive(label)
		return v
	}
	width := ui("GetSystemMetrics", 0)
	p.scale = min(max(1, float64(ui("GetDpiForSystem"))/96), float64(width-16)/panelWidth)
	dip := func(n int) uintptr { return uintptr(px(n, p.scale)) }
	p.status = text
	p.window = create(0x08000088, "STATIC", "Kabin · Computer Use", 0x82000000, (width-dip(panelWidth))/2, dip(14), dip(panelWidth), dip(panelHeight), 0, 0)
	if p.window == 0 {
		ok <- false
		return
	}
	defer ui("DestroyWindow", p.window)
	visual := newIndicator()
	defer visual.close()
	prev = ui("SetWindowLongPtrW", p.window, ^uintptr(3), windowProc)
	p.button = create(0, "BUTTON", "Tạm dừng", 0x5000000b, dip(pauseLeft), dip(buttonTop), dip(pauseWidth), dip(buttonHeight), p.window, 1)
	stop := create(0, "BUTTON", "Dừng", 0x5000000b, dip(stopLeft), dip(buttonTop), dip(stopWidth), dip(buttonHeight), p.window, 2)
	if prev == 0 || p.button == 0 || stop == 0 {
		ok <- false
		return
	}
	r, _, _ := gdi.NewProc("CreateRoundRectRgn").Call(0, 0, dip(panelWidth)+1, dip(panelHeight)+1, dip(48), dip(48))
	if r != 0 {
		ui("SetWindowRgn", p.window, r, 1)
	}
	ui("ShowWindow", p.window, 4)
	p.last.Store(input())
	p.health.Store(time.Now().UnixMilli())
	ok <- true
	var msg [8]uintptr
	var nextFrame time.Time
	for !p.closing.Load() {
		for i := 0; i < 64 && ui("PeekMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1) != 0; i++ {
			ui("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
			ui("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
		}
		now := time.Now()
		if now.After(nextFrame) {
			visual.refresh(p.paused.Load() || p.revoked.Load())
			nextFrame = nextFrame.Add(time.Second / 60)
			if nextFrame.Before(now) {
				nextFrame = now.Add(time.Second / 60)
			}
		}
		p.health.Store(now.UnixMilli())
		select {
		case f := <-p.actions:
			f()
		case <-time.After(min(6*time.Millisecond, time.Until(nextFrame))):
		}
	}
}
func (p *winPanel) Event() int {
	n := p.cmd.Swap(0)
	if n == Stop {
		return Stop
	}
	if time.Now().UnixMilli()-p.health.Load() > 300 || !Ready() || ui("IsWindowVisible", p.window) == 0 {
		return Lost
	}
	v := input()
	last := p.last.Swap(v)
	changed := p.changed.Swap(false) || v != last
	if n != 0 {
		return int(n)
	}
	if changed {
		p.revoked.Store(true)
		return Takeover
	}
	return Idle
}
func (p *winPanel) Update(text string, paused bool) {
	p.invoke(func() {
		p.status = text
		if p.paused.Swap(paused) != paused {
			label := "Tạm dừng"
			if paused {
				label = "Tiếp tục"
			}
			ui("SetWindowTextW", p.button, uintptr(unsafe.Pointer(str(label))))
			ui("InvalidateRect", p.button, 0, 0)
		}
		ui("SetWindowTextW", p.window, uintptr(unsafe.Pointer(str("Computer Use · "+text))))
		ui("InvalidateRect", p.window, 0, 0)
	})
}
func (p *winPanel) Close() { p.closing.Store(true); <-p.done }

var errEditor = errors.New("Không xác minh được Notepad hoặc vùng văn bản đã chọn.")

func editorPID() uint32 {
	var pid uint32
	hwnd := ui("GetForegroundWindow")
	ui("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
	path := processPath(pid)
	system, e := windows.GetSystemDirectory()
	if e != nil {
		return 0
	}
	if strings.EqualFold(path, filepath.Join(system, "notepad.exe")) || strings.HasPrefix(path, `c:\program files\windowsapps\microsoft.windowsnotepad_`) && filepath.Base(path) == "notepad.exe" {
		return pid
	}
	return 0
}
func processPath(pid uint32) string {
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if e != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	b := make([]uint16, 32768)
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(h, 0, &b[0], &n) != nil {
		return ""
	}
	return strings.ToLower(windows.UTF16ToString(b[:n]))
}
func (System) Launch(path string) error {
	sys, e := windows.GetSystemDirectory()
	if e != nil {
		return e
	}
	cmd := exec.Command(filepath.Join(sys, "notepad.exe"))
	if path != "" {
		cmd.Args = append(cmd.Args, path)
	}
	if p := panel.Load(); p == nil || p.revoked.Load() || p.cmd.Load() != 0 || !Ready() {
		return ErrRevoked
	}
	if e = cmd.Start(); e != nil {
		return e
	}
	go cmd.Wait()
	for i := 0; i < 40; i++ {
		if editorPID() != 0 {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errEditor
}

type comObject struct{ vt *[50]uintptr }

//go:uintptrescapes
func (c *comObject) call(index int, a ...uintptr) bool {
	hr, _, _ := syscall.SyscallN(c.vt[index], append([]uintptr{uintptr(unsafe.Pointer(c))}, a...)...)
	return int32(hr) >= 0
}
func (c *comObject) release() { c.call(2) }

// UIAutomationClient.h IUIAutomation, IUIAutomationElement and TextPattern.
func (System) Inspect() (string, error)         { return inspectEditor(false) }
func (System) InspectDocument() (string, error) { return inspectEditor(true) }
func inspectEditor(whole bool) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p := panel.Load()
	hwnd := ui("GetForegroundWindow")
	pid := editorPID()
	if pid == 0 || p == nil || p.revoked.Load() || !Ready() || hwnd == 0 || ui("GetLastActivePopup", hwnd) != hwnd {
		return "", errEditor
	}
	ole := windows.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return "", errEditor
	}
	defer ole.NewProc("CoUninitialize").Call()
	cls, _ := windows.GUIDFromString("{FF48DBA4-60EF-4201-AA87-54103EEF594E}")
	iid, _ := windows.GUIDFromString("{30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}")
	var client, el, pattern, ranges, r *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&client)))
	if int32(hr) < 0 || client == nil {
		return "", errEditor
	}
	defer client.release()
	if !client.call(8, uintptr(unsafe.Pointer(&el))) || el == nil {
		return "", errEditor
	}
	defer el.release()
	var proc, kind, password uint32
	if !el.call(20, uintptr(unsafe.Pointer(&proc))) || proc != pid || !el.call(21, uintptr(unsafe.Pointer(&kind))) || (kind != 50004 && kind != 50030) || !el.call(35, uintptr(unsafe.Pointer(&password))) || password != 0 {
		return "", errEditor
	}
	if !el.call(16, 10014, uintptr(unsafe.Pointer(&pattern))) || pattern == nil {
		return "", errEditor
	}
	defer pattern.release()
	if p.revoked.Load() || ui("GetForegroundWindow") != hwnd {
		return "", errEditor
	}
	if whole {
		// IUIAutomationTextPattern::get_DocumentRange
		if !pattern.call(7, uintptr(unsafe.Pointer(&r))) || r == nil {
			return "", errEditor
		}
	} else {
		if !pattern.call(5, uintptr(unsafe.Pointer(&ranges))) || ranges == nil {
			return "", errEditor
		}
		defer ranges.release()
		var count uint32
		if !ranges.call(3, uintptr(unsafe.Pointer(&count))) || count != 1 || !ranges.call(4, 0, uintptr(unsafe.Pointer(&r))) || r == nil {
			return "", errEditor
		}
	}
	defer r.release()
	if p.revoked.Load() {
		return "", errEditor
	}
	var text *uint16
	if !r.call(12, 4097, uintptr(unsafe.Pointer(&text))) || text == nil {
		return "", errEditor
	}
	defer windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysFreeString").Call(uintptr(unsafe.Pointer(text)))
	var again *comObject
	if !client.call(8, uintptr(unsafe.Pointer(&again))) || again == nil {
		return "", errEditor
	}
	defer again.release()
	var same uint32
	if !client.call(3, uintptr(unsafe.Pointer(el)), uintptr(unsafe.Pointer(again)), uintptr(unsafe.Pointer(&same))) || same == 0 {
		return "", errEditor
	}
	n, _, _ := windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysStringLen").Call(uintptr(unsafe.Pointer(text)))
	if n == 0 || n > 4096 {
		return "", errEditor
	}
	units := unsafe.Slice(text, n)
	for _, u := range units {
		if u == 0 {
			return "", errEditor
		}
	}
	s := windows.UTF16ToString(units)
	if p.revoked.Load() || !Ready() || ui("GetForegroundWindow") != hwnd || editorPID() != pid || len(s) == 0 {
		return "", errEditor
	}
	return s, nil
}
