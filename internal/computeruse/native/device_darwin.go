package native

/*
#cgo CFLAGS: -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices -framework QuartzCore
#include <stdlib.h>
int cuReady(void);
int cuPadOpen(void);
int cuPair(int click,const char *ch,const char *expected);
void cuPadClose(void);
int cuRearm(void);
int cuOpen(const char *);
void cuUpdate(const char *,int);
void cuClose(void);
int cuEvent(void);
int cuLaunch(const char *);
char *cuInspect(int);
*/
import "C"
import (
	"errors"
	"unsafe"
)

const Editor = "TextEdit"

type applePanel struct{}

func Ready() bool { return C.cuReady() != 0 }
func (System) Open(label string) (Panel, error) {
	s := C.CString(label)
	defer C.free(unsafe.Pointer(s))
	if C.cuOpen(s) == 0 {
		return nil, ErrUnavailable
	}
	return applePanel{}, nil
}
func (applePanel) Event() int { return int(C.cuEvent()) }
func (applePanel) Update(label string, paused bool) {
	s := C.CString(label)
	defer C.free(unsafe.Pointer(s))
	var p C.int
	if paused {
		p = 1
	}
	C.cuUpdate(s, p)
}
func (applePanel) Close() { C.cuClose() }
func (System) Launch(path string) error {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	result := C.cuLaunch(p)
	if result < 0 {
		return ErrRevoked
	}
	if result == 0 {
		return errors.New("Không xác minh được TextEdit.")
	}
	return nil
}
func (System) Inspect() (string, error) {
	return inspectEditor(0)
}
func (System) InspectDocument() (string, error) { return inspectEditor(1) }
func inspectEditor(whole C.int) (string, error) {
	p := C.cuInspect(whole)
	if p == nil {
		return "", errors.New("Chọn văn bản trong TextEdit rồi tiếp tục.")
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), nil
}
func (applePanel) Rearm() bool { return C.cuRearm() != 0 }
func OpenRecipient() (Recipient, error) {
	if C.cuPadOpen() == 0 {
		return nil, ErrUnavailable
	}
	return &pad{
		dispatch: func(click bool, c rune, expected string) int {
			var action C.int
			if click {
				action = 1
			}
			value, full := C.CString(string(c)), C.CString(expected)
			defer C.free(unsafe.Pointer(value))
			defer C.free(unsafe.Pointer(full))
			return int(C.cuPair(action, value, full))
		},
		close: func() { C.cuPadClose() },
	}, nil
}
