package helper

/*
#include <libproc.h>
*/
import "C"

import (
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Use Launch Services rather than forking the UI agent as a CLI. The
// Accessibility prompt belongs to the agent's own application bundle.
func connect() (io.ReadWriteCloser, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	contents := filepath.Dir(filepath.Dir(exe))
	bundle := filepath.Join(contents, "Helpers", Name+".app")
	target := filepath.Join(bundle, "Contents", "MacOS", Name)
	if _, e = os.Stat(target); e != nil {
		return nil, ErrHelper
	}
	dir, e := os.MkdirTemp("/tmp", "kabin-cu-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "session")
	l, e := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: path})
	if e != nil {
		return nil, e
	}
	defer l.Close()
	if e = exec.Command("/usr/bin/open", "-g", "-n", bundle, "--args", "--session", path).Run(); e != nil {
		return nil, ErrHelper
	}
	l.SetDeadline(time.Now().Add(8 * time.Second))
	c, e := l.AcceptUnix()
	if e != nil {
		return nil, ErrHelper
	}
	if !peerMatches(c, target) {
		c.Close()
		return nil, ErrHelper
	}
	return c, nil
}

// Check both ends using kernel-provided identity, never a PID from argv.
func peerMatches(c *net.UnixConn, expected string) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	var pid int
	err := raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if e == nil && int(cred.Uid) == os.Getuid() {
			pid, _ = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		}
	})
	if err != nil || pid <= 0 {
		return false
	}
	var b [C.PROC_PIDPATHINFO_MAXSIZE]byte
	if C.proc_pidpath(C.int(pid), unsafe.Pointer(&b[0]), C.uint(len(b))) <= 0 {
		return false
	}
	actual := unix.ByteSliceToString(b[:])
	return actual == expected
}

func ConnectHost(path string) (*net.UnixConn, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	// Only the packaged Kabin host may drive this copy of the agent.
	contents := filepath.Clean(filepath.Join(filepath.Dir(exe), "../../../.."))
	if exe != filepath.Join(contents, "Helpers", Name+".app", "Contents", "MacOS", Name) {
		return nil, ErrHelper
	}
	host := filepath.Join(contents, "MacOS", "kabin")
	c, e := net.DialUnix("unix", nil, &net.UnixAddr{Net: "unix", Name: path})
	if e != nil {
		return nil, e
	}
	if !peerMatches(c, host) || !validHost(host) {
		c.Close()
		return nil, ErrHelper
	}
	return c, nil
}
