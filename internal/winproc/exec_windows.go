//go:build windows

package winproc

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const creationFlagsHiddenSuspended = windows.CREATE_NO_WINDOW | windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT

// SpawnedProcess represents a running Windows child process attached to a
// ProcessGroup with piped standard streams.
type SpawnedProcess struct {
	PID    uint32
	Stdin  io.WriteCloser
	Stdout io.ReadCloser
	Stderr io.ReadCloser

	processHandle windows.Handle
	waitOnce      sync.Once
	waitCode      int
	waitErr       error
}

// SpawnAttached launches command with args in dir, attaches it atomically
// (CREATE_SUSPENDED -> AssignProcessToJobObject -> ResumeThread) to job,
// and hides any console window via CREATE_NO_WINDOW.
func SpawnAttached(
	ctx context.Context,
	command string,
	args []string,
	dir string,
	extraEnv map[string]string,
	job *ProcessGroup,
	omitEnv ...string,
) (*SpawnedProcess, error) {
	return spawnWindows(ctx, command, args, dir, extraEnv, job, false, omitEnv...)
}
func spawnWindows(ctx context.Context, command string, args []string, dir string, extraEnv map[string]string, job *ProcessGroup, restricted bool, omitEnv ...string) (*SpawnedProcess, error) {
	resolved, err := exec.LookPath(command)
	if err != nil {
		return nil, fmt.Errorf("resolve command %q: %w", command, err)
	}

	execPath, cmdLine, err := CommandLine(resolved, args)
	if err != nil {
		return nil, err
	}
	cmdLinePtr, err := windows.UTF16PtrFromString(cmdLine)
	if err != nil {
		return nil, fmt.Errorf("encode command line: %w", err)
	}

	var dirPtr *uint16
	if dir != "" {
		dirPtr, err = windows.UTF16PtrFromString(dir)
		if err != nil {
			return nil, fmt.Errorf("encode working dir: %w", err)
		}
	}

	var envBlock *uint16
	if restricted {
		envBlock = encodeEnvironment(extraEnv)
	} else {
		envBlock = buildEnvBlock(extraEnv, omitEnv)
	}

	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		return nil, fmt.Errorf("create stdout pipe: %w", err)
	}
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stdoutW.Close()
		return nil, fmt.Errorf("create stderr pipe: %w", err)
	}

	closeChildEnds := func() {
		_ = stdinR.Close()
		_ = stdoutW.Close()
		_ = stderrW.Close()
	}
	closeParentEnds := func() {
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stderrR.Close()
	}

	for _, h := range []windows.Handle{
		windows.Handle(stdinR.Fd()),
		windows.Handle(stdoutW.Fd()),
		windows.Handle(stderrW.Fd()),
	} {
		if err := windows.SetHandleInformation(h, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
			closeChildEnds()
			closeParentEnds()
			return nil, fmt.Errorf("mark pipe inheritable: %w", err)
		}
	}

	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES
	si.StdInput = windows.Handle(stdinR.Fd())
	si.StdOutput = windows.Handle(stdoutW.Fd())
	si.StdErr = windows.Handle(stderrW.Fd())

	var pi windows.ProcessInformation
	if restricted {
		err = startRestricted(cmdLinePtr, envBlock, dirPtr, dir, si, &pi)
	} else {
		err = windows.CreateProcess(
			nil,
			cmdLinePtr,
			nil,
			nil,
			true,
			creationFlagsHiddenSuspended,
			envBlock,
			dirPtr,
			&si,
			&pi,
		)
	}
	closeChildEnds()
	if err != nil {
		closeParentEnds()
		return nil, fmt.Errorf("create process %q: %w", execPath, err)
	}

	if job != nil {
		if err := job.Assign(pi.Process); err != nil {
			_ = windows.TerminateProcess(pi.Process, 1)
			_ = windows.CloseHandle(pi.Thread)
			_ = windows.CloseHandle(pi.Process)
			closeParentEnds()
			return nil, err
		}
	}

	if _, err := windows.ResumeThread(pi.Thread); err != nil {
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		closeParentEnds()
		return nil, fmt.Errorf("resume process thread: %w", err)
	}
	_ = windows.CloseHandle(pi.Thread)

	sp := &SpawnedProcess{
		PID:           pi.ProcessId,
		Stdin:         stdinW,
		Stdout:        stdoutR,
		Stderr:        stderrR,
		processHandle: pi.Process,
	}

	if ctx != nil {
		go func() {
			<-ctx.Done()
			_ = sp.Kill()
		}()
	}

	return sp, nil
}

// CommandLine applies cmd.exe's quoting rules to npm shims and keeps native executables direct.
func CommandLine(resolved string, args []string) (string, string, error) {
	ext := strings.ToLower(filepath.Ext(resolved))
	if ext != ".cmd" && ext != ".bat" {
		return resolved, buildCommandLine(resolved, args), nil
	}
	if strings.ContainsAny(resolved, "%\"\r\n") {
		return "", "", fmt.Errorf("unsupported command script path")
	}
	for _, arg := range args {
		if strings.ContainsAny(arg, "%\"\r\n") {
			return "", "", fmt.Errorf("unsupported command script argument")
		}
	}
	comspec := filepath.Join(windowsSystemRoot(), "System32", "cmd.exe")
	var command strings.Builder
	command.WriteString(windows.EscapeArg(comspec) + ` /d /s /v:off /c ""` + resolved + `"`)
	for _, arg := range args {
		command.WriteString(` "` + arg + `"`)
	}
	command.WriteByte('"')
	return comspec, command.String(), nil
}

func windowsSystemRoot() string {
	if root := os.Getenv("SystemRoot"); root != "" {
		return root
	}
	return `C:\Windows`
}

// Wait blocks until the process exits and returns its exit code.
func (sp *SpawnedProcess) Wait() (int, error) {
	sp.waitOnce.Do(func() {
		defer func() {
			if sp.processHandle != 0 {
				_ = windows.CloseHandle(sp.processHandle)
				sp.processHandle = 0
			}
		}()

		event, err := windows.WaitForSingleObject(sp.processHandle, windows.INFINITE)
		if err != nil {
			sp.waitCode = -1
			sp.waitErr = fmt.Errorf("wait for process: %w", err)
			return
		}
		if event != windows.WAIT_OBJECT_0 {
			sp.waitCode = -1
			sp.waitErr = fmt.Errorf("unexpected wait status %d", event)
			return
		}

		var code uint32
		if err := windows.GetExitCodeProcess(sp.processHandle, &code); err != nil {
			sp.waitCode = -1
			sp.waitErr = fmt.Errorf("get exit code: %w", err)
			return
		}
		sp.waitCode = int(code)
	})
	return sp.waitCode, sp.waitErr
}

// Kill terminates the process if it is still running.
func (sp *SpawnedProcess) Kill() error {
	if sp.processHandle == 0 {
		return nil
	}
	return windows.TerminateProcess(sp.processHandle, 1)
}

func buildCommandLine(exe string, args []string) string {
	parts := make([]string, 0, 1+len(args))
	parts = append(parts, windows.EscapeArg(exe))
	for _, a := range args {
		parts = append(parts, windows.EscapeArg(a))
	}
	return strings.Join(parts, " ")
}

func buildEnvBlock(extra map[string]string, omit []string) *uint16 {
	merged := make(map[string]string)
	for _, entry := range os.Environ() {
		if k, v, ok := strings.Cut(entry, "="); ok {
			merged[k] = v
		}
	}
	merged["NO_COLOR"] = "1"
	merged["FORCE_COLOR"] = "0"
	merged["PYTHONIOENCODING"] = "utf-8"
	for k, v := range extra {
		merged[k] = v
	}
	for k := range merged {
		for _, name := range omit {
			if strings.EqualFold(k, name) {
				delete(merged, k)
				break
			}
		}
	}

	return encodeEnvironment(merged)
}
func encodeEnvironment(merged map[string]string) *uint16 {
	var buf []uint16
	for k, v := range merged {
		encoded := utf16.Encode([]rune(k + "=" + v + "\x00"))
		buf = append(buf, encoded...)
	}
	buf = append(buf, 0)
	return &buf[0]
}
