package winproc

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var allowSetForegroundWindow = windows.NewLazySystemDLL("user32.dll").NewProc("AllowSetForegroundWindow")

// ChromeAncestorPID identifies the Chrome process that launched the native host.
func ChromeAncestorPID() uint32 {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snapshot)

	type process struct {
		parent   uint32
		isChrome bool
	}
	processes := make(map[uint32]process)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		processes[entry.ProcessID] = process{
			parent:   entry.ParentProcessID,
			isChrome: strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "chrome.exe"),
		}
	}
	var chromePID uint32
	for pid, depth := windows.GetCurrentProcessId(), 0; pid != 0 && depth < 8; depth++ {
		entry := processes[pid]
		if entry.isChrome {
			chromePID = pid
		}
		pid = entry.parent
	}
	return chromePID
}

// AllowChromeForeground transfers the current window's activation right to Chrome.
func AllowChromeForeground(pid uint32) {
	if pid != 0 {
		_, _, _ = allowSetForegroundWindow.Call(uintptr(pid))
	}
}
