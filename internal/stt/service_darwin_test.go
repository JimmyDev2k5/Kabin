package stt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDarwinSpeechServer(t *testing.T) {
	root := t.TempDir()
	svc := NewService(root)
	defer svc.Close()
	if cfg := svc.EnsureRunning(t.Context()); cfg.Ready || !strings.Contains(cfg.Error, "setup-macos.sh") {
		t.Fatal(cfg.Error)
	}
	python := venvPython(root)
	if err := os.MkdirAll(filepath.Dir(python), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/bin/sh", python); err != nil {
		t.Fatal(err)
	}
	script := `test -n "$KABIN_STT_TOKEN" || exit 1
echo '{"port":12345,"status":"listening","device":"cpu"}'
exec sleep 30`
	if err := os.WriteFile(filepath.Join(root, "stt_server.py"), []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := svc.EnsureRunning(t.Context())
	if !cfg.Ready || cfg.WSURL != "ws://127.0.0.1:12345/stream" || cfg.Token == "" || cfg.Token != svc.EnsureRunning(t.Context()).Token {
		t.Fatal("startup or reuse failed", cfg.Error)
	}
	done := svc.done
	svc.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("STT still running")
	}
}
