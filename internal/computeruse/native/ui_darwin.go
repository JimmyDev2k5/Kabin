package native

/*
#include <stdlib.h>
char *cuFrontUI(void);
void *cuBindUI(int);
char *cuObserveUI(void *);
int cuApplyUI(void *,int,int,const char *);
void cuReleaseUI(void *);
void cuCancelUI(void *);
*/
import "C"

import (
	"context"
	"encoding/json"
	"kabin/internal/uicontrol"
	"unsafe"
)

func (System) Foreground(ctx context.Context) (uicontrol.Window, error) {
	var w uicontrol.Window
	if ctx.Err() != nil {
		return w, ctx.Err()
	}
	data := C.cuFrontUI()
	if data == nil {
		return w, ErrUnavailable
	}
	defer C.free(unsafe.Pointer(data))
	if json.Unmarshal([]byte(C.GoString(data)), &w) != nil || w.PID == 0 || w.Path == "" {
		return w, ErrUnavailable
	}
	return w, nil
}

type axSurface struct{ handle unsafe.Pointer }

func (System) BindUI(ctx context.Context, w uicontrol.Window) (uicontrol.Surface, error) {
	if ctx.Err() != nil || w.Key == "chrome" {
		return nil, ErrRevoked
	}
	ref := C.cuBindUI(C.int(w.PID))
	if ref == nil {
		return nil, ErrUnavailable
	}
	return &axSurface{ref}, nil
}
func (a *axSurface) Close() { C.cuReleaseUI(a.handle); a.handle = nil }

// Keep the handle alive until a concurrent cancellation callback exits.
func (a *axSurface) watch(ctx context.Context) func() {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { C.cuCancelUI(a.handle); close(done) })
	return func() {
		if !stop() {
			<-done
		}
	}
}

func (a *axSurface) Observe(ctx context.Context) ([]Control, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	defer a.watch(ctx)()
	raw := C.cuObserveUI(a.handle)
	if raw == nil {
		return nil, ErrChanged
	}
	defer C.free(unsafe.Pointer(raw))
	var result []Control
	if json.Unmarshal([]byte(C.GoString(raw)), &result) != nil {
		return nil, ErrUnavailable
	}
	return result, nil
}
func (a *axSurface) Apply(ctx context.Context, index int, action, text string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var fill C.int
	if action == "fill" && Printable(text) {
		fill = 1
	} else if action != "click" || text != "" {
		return ErrChanged
	}
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	defer a.watch(ctx)()
	switch C.cuApplyUI(a.handle, C.int(index), fill, value) {
	case 1:
		return nil
	case -1:
		return ErrChanged
	default:
		return ErrUnconfirmed
	}
}
