package native

/*
#cgo CFLAGS: -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices -framework QuartzCore
#include <stdlib.h>
int cuReady(void);
void cuYieldAfterMinimize(void);
int cuRearm(void);
int cuOpen(const char *);
void cuUpdate(int);
void cuClose(void);
int cuEvent(void);
char *cuInspect(void);
*/
import "C"
import (
	"errors"
	"unsafe"
)

const Editor = "TextEdit"

type applePanel struct{}

func YieldAfterMinimize() { C.cuYieldAfterMinimize() }
func Ready() bool         { return C.cuReady() != 0 }
func (System) Open(label string) (Panel, error) {
	s := C.CString(label)
	defer C.free(unsafe.Pointer(s))
	if C.cuOpen(s) == 0 {
		return nil, ErrUnavailable
	}
	return applePanel{}, nil
}
func (applePanel) Event() int               { return int(C.cuEvent()) }
func (applePanel) Update(phase CursorPhase) { C.cuUpdate(C.int(phase)) }
func (applePanel) Close()                   { C.cuClose() }
func (System) InspectDocument() (string, error) {
	p := C.cuInspect()
	if p == nil {
		return "", errors.New("Không xác minh được nội dung tài liệu thử.")
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), nil
}
func (applePanel) Rearm() bool { return C.cuRearm() != 0 }
