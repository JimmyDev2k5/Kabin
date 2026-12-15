//go:build windows

package stt

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureRunningMissingVenv(t *testing.T) {
	dir := t.TempDir()
	svc := NewService(dir)
	cfg := svc.EnsureRunning(context.Background())
	if cfg.Ready {
		t.Fatalf("expected Ready=false when .venv is missing, got %+v", cfg)
	}
	if !strings.Contains(cfg.Error, "setup.ps1") {
		t.Fatalf("expected setup.ps1 guidance in error, got %q", cfg.Error)
	}
}

func TestEnsureRunningMockSubprocessAndClose(t *testing.T) {
	dir := t.TempDir()
	mockExe := filepath.Join(dir, "mock_stt.bat")
	mockScript := filepath.Join(dir, "stt_server.py")
	if err := os.WriteFile(mockScript, []byte("# mock\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Batch file prints ready JSON and waits via ping so Close() terminates it cleanly.
	bat := "@echo off\r\necho {\"port\": 54321, \"status\": \"listening\", \"device\": \"cpu\"}\r\nping -n 30 127.0.0.1 >nul\r\n"
	if err := os.WriteFile(mockExe, []byte(bat), 0o755); err != nil {
		t.Fatal(err)
	}

	svc := &Service{
		rootDir:    dir,
		pythonPath: mockExe,
		scriptPath: mockScript,
	}
	defer svc.Close()

	cfg1 := svc.EnsureRunning(context.Background())
	if !cfg1.Ready || cfg1.WSURL != "ws://127.0.0.1:54321/stream" || cfg1.Token == "" || cfg1.Device != "cpu" {
		t.Fatalf("unexpected first EnsureRunning config: %+v", cfg1)
	}
	cfg2 := svc.EnsureRunning(context.Background())
	if cfg2.Token != cfg1.Token {
		t.Fatalf("expected EnsureRunning to reuse existing subprocess, got token %q vs %q", cfg2.Token, cfg1.Token)
	}

	svc.Close()
}
