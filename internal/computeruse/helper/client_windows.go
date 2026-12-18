package helper

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type pipes struct {
	io.ReadCloser
	io.WriteCloser
	cmd *exec.Cmd
}

func (p *pipes) Close() error {
	p.WriteCloser.Close()
	p.ReadCloser.Close()
	go p.cmd.Wait()
	return nil
}

var AgentDigest string

func connect() (io.ReadWriteCloser, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	path := filepath.Join(filepath.Dir(exe), Name+".exe")
	if AgentDigest != "" {
		data, err := os.ReadFile(path)
		hash := sha256.Sum256(data)
		if err != nil || hex.EncodeToString(hash[:]) != AgentDigest {
			return nil, ErrHelper
		}
	}
	cmd := exec.Command(path, "--stdio")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		in.Close()
		out.Close()
		return nil, ErrHelper
	}
	return &pipes{out, in, cmd}, nil
}
