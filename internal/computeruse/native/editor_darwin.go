package native

/*
#include <stdlib.h>
int cuPermission(int);
int cuSettings(int);
void *cuBindBlank(void);
int cuNewDocument(void **);
int cuDraftEdit(void *,const char *,const char *);
void cuReleaseDraft(void *);
*/
import "C"
import (
	"context"
	"unsafe"
)

func Permissions() (bool, bool) { return C.cuPermission(1) != 0, C.cuPermission(2) != 0 }
func OpenPermission(kind string) error {
	var which C.int
	switch kind {
	case "accessibility":
		which = 1
	case "monitoring":
		which = 2
	default:
		return ErrUnavailable
	}
	if C.cuSettings(which) == 0 {
		return ErrUnavailable
	}
	return nil
}

type textEditDraft struct{ handle unsafe.Pointer }

func (System) BindBlank(ctx context.Context, allowNew bool) (Draft, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	p := C.cuBindBlank()
	if p == nil && allowNew && ctx.Err() == nil {
		if C.cuNewDocument(&p) == 0 {
			return nil, ErrUnconfirmed
		}
	}
	if p == nil {
		return nil, ErrBlank
	}
	return &textEditDraft{p}, nil
}
func (d *textEditDraft) Close() {
	if d.handle != nil {
		C.cuReleaseDraft(d.handle)
		d.handle = nil
	}
}
func (d *textEditDraft) Focus(ctx context.Context) error { return d.edit(ctx, "", "") }
func (d *textEditDraft) Insert(ctx context.Context, before, chunk string) error {
	if !Printable(before+chunk) || chunk == "" {
		return ErrChanged
	}
	return d.edit(ctx, before, chunk)
}
func (d *textEditDraft) edit(ctx context.Context, before, chunk string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	a, b := C.CString(before), C.CString(chunk)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	switch C.cuDraftEdit(d.handle, a, b) {
	case -2:
		return ErrChanged
	case -1:
		return ErrRevoked
	case 1:
		return nil
	default:
		return ErrUnconfirmed
	}
}
