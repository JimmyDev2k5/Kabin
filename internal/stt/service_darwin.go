package stt

import (
	"os/exec"
	"path/filepath"
	"time"

	"kabin/internal/winproc"
)

const startupTimeout = 60 * time.Second
const setupHint = "Chưa cài môi trường PhoWhisper. Hãy chạy Kabin-Speech-To-Text/setup-macos.sh trước khi dùng micro."

func venvPython(root string) string {
	return filepath.Join(root, ".venv", "bin", "python")
}

func startServer(pg *winproc.ProcessGroup, cmd *exec.Cmd) error { return pg.Start(cmd) }
func waitServer(pg *winproc.ProcessGroup, cmd *exec.Cmd)        { _ = pg.Wait(cmd) }
