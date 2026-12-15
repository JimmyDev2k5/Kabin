//go:build windows

package stt

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"kabin/internal/winproc"
)

const startupTimeout = 10 * time.Second

// Config describes the connection details for the local Speech-to-Text WebSocket server.
type Config struct {
	WSURL  string `json:"wsUrl"`
	Token  string `json:"token"`
	Model  string `json:"model"`
	Device string `json:"device,omitempty"`
	Ready  bool   `json:"ready"`
	Error  string `json:"error,omitempty"`
}

type readyLine struct {
	Port    int    `json:"port"`
	Status  string `json:"status"`
	Device  string `json:"device"`
	Message string `json:"message"`
}

// Service manages the lifecycle of the local Kabin-Speech-To-Text Python subprocess.
type Service struct {
	rootDir    string
	pythonPath string
	scriptPath string

	mu     sync.Mutex
	cmd    *exec.Cmd
	pg     *winproc.ProcessGroup
	done   chan struct{}
	config Config
}

// NewService creates a lazy subprocess supervisor for Kabin-Speech-To-Text.
func NewService(rootDir string) *Service {
	return &Service{rootDir: rootDir}
}

// EnsureRunning starts the Python STT server on demand and returns its WebSocket config.
func (s *Service) EnsureRunning(ctx context.Context) Config {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd != nil && s.done != nil {
		select {
		case <-s.done:
			s.cleanupLocked()
		default:
			if s.config.Ready {
				return s.config
			}
		}
	}

	if s.rootDir == "" {
		return Config{Ready: false, Error: "Không tìm thấy thư mục Kabin-Speech-To-Text."}
	}

	pythonExe := s.pythonPath
	if pythonExe == "" {
		pythonExe = filepath.Join(s.rootDir, ".venv", "Scripts", "python.exe")
	}
	if info, err := os.Stat(pythonExe); err != nil || info.IsDir() {
		return Config{
			Ready: false,
			Error: "Chưa cài môi trường PhoWhisper. Hãy chạy script Kabin-Speech-To-Text\\setup.ps1 trước khi dùng micro.",
		}
	}

	script := s.scriptPath
	if script == "" {
		script = filepath.Join(s.rootDir, "stt_server.py")
	}
	if info, err := os.Stat(script); err != nil || info.IsDir() {
		return Config{Ready: false, Error: "Thiếu tệp Kabin-Speech-To-Text\\stt_server.py."}
	}

	token := strings.ToLower(rand.Text() + rand.Text())
	cmd := exec.Command(pythonExe, script)
	cmd.Dir = s.rootDir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "KABIN_STT_TOKEN="+token, "PYTHONUNBUFFERED=1")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Config{Ready: false, Error: fmt.Sprintf("Không tạo được pipe STT: %v", err)}
	}

	pg, err := winproc.NewProcessGroup()
	if err != nil {
		return Config{Ready: false, Error: fmt.Sprintf("Không tạo được Job Object STT: %v", err)}
	}

	if err := cmd.Start(); err != nil {
		_ = pg.Close()
		return Config{Ready: false, Error: fmt.Sprintf("Không khởi chạy được tiến trình STT: %v", err)}
	}

	if handle, openErr := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid)); openErr == nil {
		_ = pg.Assign(handle)
		_ = windows.CloseHandle(handle)
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	lineCh := make(chan readyLine, 1)
	errCh := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var parsed readyLine
			if json.Unmarshal([]byte(line), &parsed) == nil && (parsed.Port > 0 || parsed.Status == "error") {
				lineCh <- parsed
				return
			}
		}
		if err := scanner.Err(); err != nil {
			errCh <- err
			return
		}
		errCh <- fmt.Errorf("tiến trình STT đã thoát trước khi sẵn sàng")
	}()

	waitCtx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	var ready readyLine
	select {
	case ready = <-lineCh:
	case readErr := <-errCh:
		_ = pg.Close()
		<-done
		return Config{Ready: false, Error: readErr.Error()}
	case <-waitCtx.Done():
		_ = pg.Close()
		<-done
		return Config{Ready: false, Error: "Hết thời gian chờ khởi động dịch vụ Speech-to-Text."}
	}

	if ready.Status == "error" || ready.Port <= 0 {
		_ = pg.Close()
		<-done
		msg := ready.Message
		if msg == "" {
			msg = "Dịch vụ Speech-to-Text không khởi động được."
		}
		return Config{Ready: false, Error: msg}
	}

	s.cmd = cmd
	s.pg = pg
	s.done = done
	s.config = Config{
		WSURL:  fmt.Sprintf("ws://127.0.0.1:%d/stream", ready.Port),
		Token:  token,
		Model:  "PhoWhisper-small",
		Device: ready.Device,
		Ready:  true,
	}
	return s.config
}

// Close terminates the running Python STT subprocess and releases its Job Object.
func (s *Service) Close() {
	s.mu.Lock()
	pg := s.pg
	done := s.done
	s.cleanupLocked()
	s.mu.Unlock()

	if pg != nil {
		_ = pg.Close()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

func (s *Service) cleanupLocked() {
	s.cmd = nil
	s.pg = nil
	s.done = nil
	s.config = Config{}
}
