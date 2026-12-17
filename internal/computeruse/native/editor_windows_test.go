package native

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A disposable invisible native control, without desktop hooks or focus.
func TestWindowsEditorMessages(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class := str("Edit")
	h := ui("CreateWindowExW", 0, uintptr(unsafe.Pointer(class)), 0, 0x80000004, 0, 0, 400, 120, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("cannot create private edit control")
	}
	defer ui("DestroyWindow", h)
	d := &notepadDraft{edit: h}
	if _, ok := d.send(0xb1, 0, 0); !ok {
		t.Fatal("caret")
	}
	expected := ""
	for _, part := range []string{"Chào", " 🙂 ", "Việt", " Nam"} {
		value := str(part)
		if _, ok := d.send(0xc2, 1, uintptr(unsafe.Pointer(value))); !ok {
			t.Fatal("insert")
		}
		expected += part
		units, _ := windows.UTF16FromString(expected)
		n := uintptr(len(units) - 1)
		if got, ok := d.send(0xb0, 0, 0); !ok || got != (n<<16|n) {
			t.Fatal("selection")
		}
		buf := make([]uint16, n+2)
		if count, ok := d.send(0xd, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0]))); !ok || count != n || windows.UTF16ToString(buf) != expected {
			t.Fatal("readback")
		}
	}
}
