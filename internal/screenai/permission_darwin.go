package screenai

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>
static int allowCapture(int request) {
    if (__builtin_available(macOS 10.15, *)) {
        return CGPreflightScreenCaptureAccess() || (request && CGRequestScreenCaptureAccess());
    }
    return 1;
}
*/
import "C"
import "errors"

func CaptureAllowed() bool { return C.allowCapture(0) != 0 }

func CheckPermission() error {
	if C.allowCapture(1) == 0 {
		return errors.New("screen recording permission required")
	}
	return nil
}
