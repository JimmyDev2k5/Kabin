package control

import (
	"crypto/rand"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strconv"
	"unsafe"
)

func lock(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}
func Login() uint32 {
	var id uint32
	if windows.ProcessIdToSessionId(uint32(os.Getpid()), &id) != nil {
		return 0
	}
	return id
}
func uptime() uint64 {
	n, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount64").Call()
	return uint64(n)
}
func boot() string { return strconv.FormatUint(uptime(), 10) }
func restarted(old string) bool {
	prev, e := strconv.ParseUint(old, 10, 64)
	now := uptime()
	return e == nil && now > 0 && now < prev
}
func protect(b []byte, flags uint32, encrypt bool) []byte {
	if len(b) == 0 {
		return nil
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if encrypt {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, flags|1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if e != nil {
		return nil
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...)
}
func secret(dir string, create bool) []byte {
	p := filepath.Join(dir, "control.key")
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) && create {
		k := make([]byte, 32)
		rand.Read(k)
		b = protect(protect(k, 0, true), 4, true)
		if b == nil {
			return nil
		}
		f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return nil
		}
		_, e = f.Write(b)
		if f.Close() != nil || e != nil {
			return nil
		}
		return secret(dir, false)
	}
	if e != nil {
		return nil
	}
	return protect(protect(b, 0, false), 0, false)
}
