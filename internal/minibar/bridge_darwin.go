// Package minibar implements the host's floating Computer Use input. It has no
// accessibility privileges and can only submit text and control its own run.
package minibar

/*
#cgo CFLAGS: -mmacosx-version-min=13.0 -fblocks -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework QuartzCore
#include <stdlib.h>
void kbMiniShow(void *, int, int);
void kbMiniHide(void);
void kbMiniUpdate(unsigned long long, int, char *, char *);
*/
import "C"

import "unsafe"

func Show(mark []byte, focus bool) {
	f := 0
	if focus {
		f = 1
	}
	C.kbMiniShow(unsafe.Pointer(&mark[0]), C.int(len(mark)), C.int(f))
}

func Hide() { C.kbMiniHide() }

func Update(sequence uint64, revision int, phase, message string) {
	p, m := C.CString(phase), C.CString(message)
	defer C.free(unsafe.Pointer(p))
	defer C.free(unsafe.Pointer(m))
	C.kbMiniUpdate(C.ulonglong(sequence), C.int(revision), p, m)
}

//export kbMiniEvent
func kbMiniEvent(seq C.ulonglong, revision C.int, op, text *C.char) C.int {
	select {
	case Commands <- Command{uint64(seq), int(revision), C.GoString(op), C.GoString(text)}:
		return 1
	default:
		// Never block the AppKit main thread on a helper or a database lock.
		return 0
	}
}
