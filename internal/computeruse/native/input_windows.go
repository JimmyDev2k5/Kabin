package native

import (
	"golang.org/x/sys/windows"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func (p *winPanel) Rearm() bool {
	if p.closing.Load() || !Ready() {
		return false
	}
	p.last.Store(input())
	p.changed.Swap(false)
	p.revoked.Store(false)
	if p.changed.Load() || p.cmd.Load() != 0 {
		p.revoked.Store(true)
		return false
	}
	return true
}

// Execute on the pinned panel thread. After acceptance the sender always
// joins the callback, including when the caller has cancelled.
func (p *winPanel) invoke(fn func()) bool {
	joined := make(chan struct{})
	select {
	case <-p.done:
		return false
	case p.actions <- func() { defer close(joined); fn() }:
		<-joined
		return true
	}
}

type draftWindow struct {
	hwnd, original           uintptr
	selected, held, released bool
	expecting                uintptr
	chars                    []uint16
	value                    string
}

// Only accessed on the thread that owns both native windows.
var currentDraft *draftWindow
var draftProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
	d := currentDraft
	if d == nil || h != d.hwnd {
		return ui("DefWindowProcW", h, m, w, l)
	}
	if d.expecting == m && m != 0 {
		d.expecting = 0
		switch m {
		case 0x201:
			d.held = true
			d.selected = true // WM_LBUTTONDOWN
		case 0x202:
			d.released = d.held
			d.held = false
		case 0x100:
			d.held = d.selected
			d.chars = nil // WM_KEYDOWN
		case 0x102:
			if d.held {
				d.chars = append(d.chars, uint16(w))
			}
		case 0x101:
			if d.held && len(d.chars) > 0 {
				d.value += string(utf16.Decode(d.chars))
				d.released = true
			}
			d.held = false
		}
		return 1
	}
	return ui("CallWindowProcW", d.original, h, m, w, l)
})

func OpenRecipient() (Recipient, error) {
	p := panel.Load()
	if p == nil {
		return nil, ErrUnavailable
	}
	d := new(draftWindow)
	p.invoke(func() {
		if currentDraft != nil || p.revoked.Load() || !Ready() {
			return
		}
		class, caption := str("STATIC"), str("Kabin   ·   Bản nháp thử")
		width := ui("GetSystemMetrics", 0)
		d.hwnd = ui("CreateWindowExW", 0x080000A8, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(caption)), 0x80800001, (width-448)/2, 76, 448, 128, p.window, 0, 0, 0)
		runtime.KeepAlive(class)
		runtime.KeepAlive(caption)
		if d.hwnd == 0 {
			return
		}
		d.original = ui("SetWindowLongPtrW", d.hwnd, ^uintptr(3), draftProc)
		if d.original == 0 {
			ui("DestroyWindow", d.hwnd)
			d.hwnd = 0
			return
		}
		currentDraft = d
		ui("ShowWindow", d.hwnd, 4)
	})
	if d.hwnd == 0 {
		return nil, ErrUnavailable
	}
	return &pad{
		close: func() {
			p.invoke(func() {
				if currentDraft == d {
					ui("DestroyWindow", d.hwnd)
					currentDraft = nil
				}
			})
		},
		dispatch: func(click bool, c rune, expected string) int {
			result := -1
			p.invoke(func() {
				if d != currentDraft || p.revoked.Load() || p.cmd.Load() != 0 || !Ready() || d.held ||
					ui("IsWindowVisible", d.hwnd) == 0 || ui("GetWindowLongPtrW", d.hwnd, ^uintptr(3)) != draftProc {
					return
				}
				// Use synchronous directed messages, never the foreground input queue.
				send := func(m, w, l uintptr) bool {
					d.expecting = m
					return ui("SendMessageW", d.hwnd, m, w, l) == 1 && d.expecting == 0
				}
				result = 0
				d.released = false
				var ok bool
				if click {
					const point = 40 | 40<<16
					ok = send(0x201, 1, point)
					ok = send(0x202, 0, point) && ok
				} else {
					ok = send(0x100, 0xe7, 1)
					for _, unit := range utf16.Encode([]rune{c}) {
						ok = send(0x102, uintptr(unit), 1) && ok
					}
					ok = send(0x101, 0xe7, 0xc0000001) && ok
				}
				if !ok || d.held || !d.released || !d.selected || d.value != expected {
					return
				}
				text := "➤   Kabin   ·   Bản nháp thử\r\n\r\n" + d.value
				value := str(text)
				success := ui("SetWindowTextW", d.hwnd, uintptr(unsafe.Pointer(value)))
				runtime.KeepAlive(value)
				var buf [640]uint16
				n := ui("GetWindowTextW", d.hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
				if success != 0 && n > 0 && windows.UTF16ToString(buf[:n]) == text {
					result = 1
				}
			})
			return result
		},
	}, nil
}
