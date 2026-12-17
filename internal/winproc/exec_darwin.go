package winproc

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
)

// Each child leads its own POSIX process group so cancelling one worker
// also stops its descendants without signalling sibling workers or Kabin.
type ProcessGroup struct {
	mu     sync.Mutex
	active map[*exec.Cmd]struct{}
}

func NewProcessGroup() (*ProcessGroup, error) {
	return &ProcessGroup{active: make(map[*exec.Cmd]struct{})}, nil
}

func (pg *ProcessGroup) Start(cmd *exec.Cmd) error {
	pg.mu.Lock()
	defer pg.mu.Unlock()
	if pg.active == nil {
		return os.ErrClosed
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	pg.active[cmd] = struct{}{}
	return nil
}

func killTree(cmd *exec.Cmd) error {
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func (pg *ProcessGroup) Close() error {
	pg.mu.Lock()
	defer pg.mu.Unlock()
	var err error
	for cmd := range pg.active {
		err = errors.Join(err, killTree(cmd))
	}
	pg.active = nil
	return err
}

func (pg *ProcessGroup) Wait(cmd *exec.Cmd) error {
	err := cmd.Wait()
	pg.mu.Lock()
	defer pg.mu.Unlock()
	if _, ok := pg.active[cmd]; ok {
		// Reap any descendants still running after their leader exited.
		_ = killTree(cmd)
		delete(pg.active, cmd)
	}
	return err
}

type SpawnedProcess struct {
	PID            uint32
	Stdin          io.WriteCloser
	Stdout, Stderr io.ReadCloser
	cmd            *exec.Cmd
	group          *ProcessGroup
	stop           func() bool
	once           sync.Once
	code           int
	err            error
}

func SpawnAttached(ctx context.Context, command string, args []string, dir string, extraEnv map[string]string, job *ProcessGroup, omitEnv ...string) (*SpawnedProcess, error) {
	return spawnAttached(ctx, command, args, dir, extraEnv, job, true, omitEnv...)
}

func spawnAttached(ctx context.Context, command string, args []string, dir string, extraEnv map[string]string, job *ProcessGroup, inherit bool, omitEnv ...string) (*SpawnedProcess, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	var env []string
	if inherit {
		env = append(cmd.Environ(), "NO_COLOR=1", "FORCE_COLOR=0", "PYTHONIOENCODING=utf-8")
	}
	for key, value := range extraEnv {
		env = append(env, key+"="+value)
	}
	cmd.Env = slices.DeleteFunc(env, func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.ContainsFunc(omitEnv, func(name string) bool {
			return strings.EqualFold(key, name)
		})
	})
	if job == nil {
		job, _ = NewProcessGroup()
	}
	sp := &SpawnedProcess{cmd: cmd, group: job}
	// Retain only the parent ends. Explicit pipes also let us clean up
	// when Close wins the race with Start and cmd.Start is never called.
	stdin, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer stdin.Close()
	out, stdout, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	defer stdout.Close()
	stderrReader, stderr, err := os.Pipe()
	if err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	defer stderr.Close()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	sp.Stdin, sp.Stdout, sp.Stderr = in, out, stderrReader
	if err := job.Start(cmd); err != nil {
		sp.closePipes()
		return nil, err
	}
	sp.PID = uint32(cmd.Process.Pid)
	if ctx != nil {
		sp.stop = context.AfterFunc(ctx, func() { _ = sp.Kill() })
	}
	return sp, nil
}

func (sp *SpawnedProcess) closePipes() {
	sp.Stdin.Close()
	sp.Stdout.Close()
	sp.Stderr.Close()
}

func (sp *SpawnedProcess) Kill() error {
	sp.group.mu.Lock()
	defer sp.group.mu.Unlock()
	if _, ok := sp.group.active[sp.cmd]; ok {
		return killTree(sp.cmd)
	}
	return nil
}

func (sp *SpawnedProcess) Wait() (int, error) {
	sp.once.Do(func() {
		err := sp.group.Wait(sp.cmd)
		sp.closePipes()
		if sp.stop != nil {
			sp.stop()
		}
		sp.code = sp.cmd.ProcessState.ExitCode()
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			sp.err = err
		}
	})
	return sp.code, sp.err
}
