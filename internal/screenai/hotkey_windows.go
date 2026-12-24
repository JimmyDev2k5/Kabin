package screenai

import (
	"golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

func registerKey(letter byte, mods int, notify func()) bool {
	u := windows.NewLazySystemDLL("user32.dll")
	result := make(chan bool)
	thread := make(chan uint32)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		ok, _, _ := u.NewProc("RegisterHotKey").Call(0, 1, uintptr(0x4000|mods&9|(mods&2)<<1|(mods&4)>>1), uintptr(letter))
		result <- ok != 0
		if ok == 0 {
			return
		}
		thread <- windows.GetCurrentThreadId()
		defer u.NewProc("UnregisterHotKey").Call(0, 1)
		get := u.NewProc("GetMessageW")
		var msg struct {
			hwnd    uintptr
			message uint32
			w, l    uintptr
			rest    [24]byte
		}
		for {
			n, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(n) <= 0 {
				return
			}
			if msg.message == 0x312 {
				go notify()
			}

		}
	}()
	if !<-result {
		return false
	}
	if previous != nil {
		previous()
	}
	tid := <-thread
	previous = func() { u.NewProc("PostThreadMessageW").Call(uintptr(tid), 0x12, 0, 0) }
	return true
}

var previous func()
