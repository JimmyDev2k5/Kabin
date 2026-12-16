package stt

import (
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"kabin/internal/winproc"
)

const startupTimeout = 10 * time.Second
const setupHint = "Chưa cài môi trường PhoWhisper. Hãy chạy script Kabin-Speech-To-Text\\setup.ps1 trước khi dùng micro."

func venvPython(root string) string {
	return filepath.Join(root, ".venv", "Scripts", "python.exe")
}

func startServer(pg *winproc.ProcessGroup, cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	if handle, openErr := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid)); openErr == nil {
		_ = pg.Assign(handle)
		_ = windows.CloseHandle(handle)
	}

	return nil
}

func waitServer(_ *winproc.ProcessGroup, cmd *exec.Cmd) { _ = cmd.Wait() }
