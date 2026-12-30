package screenai

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework ScreenCaptureKit
#include <stdlib.h>
int kabinPanel(const char *payload);
int kabinCapturePanel(int hiding);
*/
import "C"
import "unsafe"

func Panel(payload string) bool {
	data := C.CString(payload)
	defer C.free(unsafe.Pointer(data))
	return C.kabinPanel(data) != 0
}

func HideCapturePanel() bool { return C.kabinCapturePanel(1) != 0 }
func RestoreCapturePanel()   { C.kabinCapturePanel(0) }
