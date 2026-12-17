package native

import (
	"os"
	"runtime"
	"testing"
)

func TestIndicatorWindows(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	v := newIndicator()
	if v == nil {
		t.Fatal("creating indicator")
	}
	defer v.close()
	for _, h := range append(v.bars[:], v.arrow) {
		style := ui("GetWindowLongW", h, ^uintptr(19))
		if style&0x080800a8 != 0x080800a8 {
			t.Fatalf("unexpected overlay style %x", style)
		}
	}
	if os.Getenv("KABIN_TEST_PANEL") != "1" {
		return
	}
	v.refresh(false)
	if !v.visible || ui("IsWindowVisible", v.arrow) == 0 {
		t.Fatal("missing arrow")
	}
	for _, h := range append(v.bars[:], v.arrow) {
		ui("UpdateWindow", h)
		if ui("GetUpdateRect", h, 0, 0) != 0 {
			t.Fatal("indicator left a pending repaint")
		}
	}
	v.refresh(true)
	if v.visible || ui("IsWindowVisible", v.arrow) != 0 {
		t.Fatal("arrow visible while paused")
	}
}
