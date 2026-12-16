//go:build !windows && !darwin

package stt

import "context"

// Config describes the connection details for the local Speech-to-Text WebSocket server.
type Config struct {
	WSURL  string `json:"wsUrl"`
	Token  string `json:"token"`
	Model  string `json:"model"`
	Device string `json:"device,omitempty"`
	Ready  bool   `json:"ready"`
	Error  string `json:"error,omitempty"`
}

// Service manages the lifecycle of the local Kabin-Speech-To-Text Python subprocess.
type Service struct {
	rootDir string
}

// NewService creates a lazy subprocess supervisor for Kabin-Speech-To-Text.
func NewService(rootDir string) *Service {
	return &Service{rootDir: rootDir}
}

// EnsureRunning reports unsupported platform outside Windows.
func (s *Service) EnsureRunning(_ context.Context) Config {
	return Config{Ready: false, Error: "Speech-to-Text hiện chỉ hỗ trợ trên Windows."}
}

// Close is a no-op on non-Windows platforms.
func (s *Service) Close() {}
