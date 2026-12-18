package helper

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"kabin/internal/computeruse/hostauth"
)

const agentBinary = Name + ".exe"
const pipePrefix = "\\\\.\\pipe\\Kabin-ComputerUse-"

func installPath() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Kabin", "Computer Use"), nil
}

func publishInstall(dir, dest string) error {
	src, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(dest)
	if err != nil {
		return err
	}
	return windows.MoveFile(src, dst)
}

// Each helper session gets a new single-client, local-only pipe. Grant access
// to the current user only, then check the kernel-reported PID at both ends.
func listenPipe(name string) (windows.Handle, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return 0, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return 0, err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	w, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	return windows.CreateNamedPipe(w, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE|windows.FILE_FLAG_OVERLAPPED, windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 65536, 65536, 0, &sa)
}

func acceptPipe(h windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	op := windows.Overlapped{HEvent: event}
	switch err = windows.ConnectNamedPipe(h, &op); err {
	case nil, windows.ERROR_PIPE_CONNECTED:
		return nil
	case windows.ERROR_IO_PENDING:
		var count uint32
		state, e := windows.WaitForSingleObject(event, 8000)
		if e != nil || state != windows.WAIT_OBJECT_0 {
			windows.CancelIoEx(h, &op)
			windows.GetOverlappedResult(h, &op, &count, true)
			return ErrHelper
		}
		return windows.GetOverlappedResult(h, &op, &count, false)
	default:
		return err
	}
}

func connect() (io.ReadWriteCloser, error) {
	dir, err := ensureInstalled()
	if err != nil {
		return nil, err
	}
	var id [16]byte
	rand.Read(id[:])
	name := pipePrefix + hex.EncodeToString(id[:])
	h, err := listenPipe(name)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(filepath.Join(dir, agentBinary), "--session", name)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err = cmd.Start(); err != nil {
		windows.CloseHandle(h)
		return nil, ErrHelper
	}
	var pid uint32
	if acceptPipe(h) != nil || windows.GetNamedPipeClientProcessId(h, &pid) != nil || int(pid) != cmd.Process.Pid {
		windows.CloseHandle(h)
		cmd.Process.Kill()
		cmd.Wait()
		return nil, ErrHelper
	}
	go cmd.Wait()
	return os.NewFile(uintptr(h), name), nil
}

func ConnectHost(name string) (*os.File, error) {
	if !strings.HasPrefix(name, pipePrefix) || len(name) != len(pipePrefix)+32 {
		return nil, ErrHelper
	}
	if _, err := hex.DecodeString(name[len(pipePrefix):]); err != nil {
		return nil, ErrHelper
	}
	dir, err := installPath()
	exe, e := os.Executable()
	if err != nil || e != nil || !strings.EqualFold(exe, filepath.Join(dir, agentBinary)) {
		return nil, ErrHelper
	}
	w, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(w, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err != nil {
		return nil, err
	}
	var pid uint32
	if windows.GetNamedPipeServerProcessId(h, &pid) != nil || pid == 0 || int(pid) != os.Getppid() || !validHost(pid) {
		windows.CloseHandle(h)
		return nil, ErrHelper
	}
	return os.NewFile(uintptr(h), name), nil
}

func validHost(pid uint32) bool {
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(proc)
	path := make([]uint16, 32768)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(proc, 0, &path[0], &size) != nil {
		return false
	}
	return hostauth.Verify(windows.UTF16ToString(path[:size]))
}
