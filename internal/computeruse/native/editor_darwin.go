package native

/*
#include <stdlib.h>
int cuPermission(void);
void *cuBindBlank(void);
void cuReleaseDraft(void *);
*/
import "C"
import (
	"context"
)

func Accessibility() bool { return C.cuPermission() != 0 }

// CheckBlank only checks the disposable document used in the opt-in test.
// Production input always goes through the observed UI surface.
func (System) CheckBlank(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	p := C.cuBindBlank()
	if p == nil {
		return ErrBlank
	}
	C.cuReleaseDraft(p)
	return nil
}
