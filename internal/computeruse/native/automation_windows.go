package native

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

var errTarget = errors.New("Không xác minh được cửa sổ hoặc nút điều khiển. Hãy kiểm tra ứng dụng đang mở.")
var automationDLL = windows.NewLazySystemDLL("oleaut32.dll")

func automationName(el *comObject) string {
	var b *uint16
	if !el.call(23, uintptr(unsafe.Pointer(&b))) || b == nil {
		return ""
	}
	defer automationDLL.NewProc("SysFreeString").Call(uintptr(unsafe.Pointer(b)))
	return windows.UTF16PtrToString(b)
}
func automationPID(el *comObject) uint32 {
	var pid uint32
	if !el.call(20, uintptr(unsafe.Pointer(&pid))) {
		return 0
	}
	return pid
}
func packageMatches(pid uint32, app string) bool {
	path := processPath(pid)
	base := filepath.Base(path)
	dir := filepath.Dir(path)
	if app == "paint" && filepath.Base(dir) == "paintapp" {
		dir = filepath.Dir(dir)
	}
	return strings.HasSuffix(dir, "__8wekyb3d8bbwe") && strings.HasPrefix(dir, `c:\program files\windowsapps\microsoft.`+app+"_") &&
		((app == "windowscalculator" && base == "calculatorapp.exe") || (app == "paint" && base == "mspaint.exe"))
}
func (p *winPanel) permitted(ctx context.Context) bool {
	return ctx.Err() == nil && p != nil && p == panel.Load() && !p.revoked.Load() && !p.closing.Load() && p.cmd.Load() == 0 && p.last.Load() == input() && time.Now().UnixMilli()-p.health.Load() < 300 && Ready()
}
