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
	"kabin/internal/computeruse/hostauth"
)

// Use Launch Services rather than forking the UI agent as a CLI. The
// Accessibility prompt belongs to the agent's own application bundle.
func connect() (io.ReadWriteCloser, error) {
	bundle, e := ensureInstalled()
	if e != nil {
		return nil, e
	}
	target := filepath.Join(bundle, agentBinary)
	if exec.Command("/usr/bin/codesign", "--verify", "--strict", bundle).Run() != nil {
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
	if peerPath(c) != target || !validPeer(c, `identifier "com.kabin.computeruse"`) {
		c.Close()
		return nil, ErrHelper
	}
	return c, nil
}

// Check both ends using kernel-provided identity, never a PID from argv.
func peerPath(c *net.UnixConn) string {
	raw, e := c.SyscallConn()
	if e != nil {
		return ""
	}
	var pid int
	err := raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if e == nil && int(cred.Uid) == os.Getuid() {
			pid, _ = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		}
	})
	if err != nil || pid <= 0 {
		return ""
	}
	var b [C.PROC_PIDPATHINFO_MAXSIZE]byte
	if C.proc_pidpath(C.int(pid), unsafe.Pointer(&b[0]), C.uint(len(b))) <= 0 {
		return ""
	}
	return unix.ByteSliceToString(b[:])
}

func ConnectHost(path string) (*net.UnixConn, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	bundle, err := installPath()
	if err != nil || exe != filepath.Join(bundle, agentBinary) {
		return nil, ErrHelper
	}
	c, e := net.DialUnix("unix", nil, &net.UnixAddr{Net: "unix", Name: path})
	if e != nil {
		return nil, e
	}
	host := peerPath(c)
	if host == "" || filepath.Base(filepath.Dir(host)) != "MacOS" || !hostauth.Verify(host) ||
		!validPeer(c, `identifier "com.kabin.desktop"`) {
		c.Close()
		return nil, ErrHelper
	}
	return c, nil
}
