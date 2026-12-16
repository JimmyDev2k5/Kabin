package drivers

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func localAgentPath(name string) (string, error) {
	resolved, err := exec.LookPath(name)
	if err == nil || name != "codex" {
		return resolved, err
	}
	for _, path := range []string{
		"/Applications/Codex.app/Contents/Resources/codex",
		"/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex",
	} {
		if binary, lookupErr := exec.LookPath(path); lookupErr == nil {
			return binary, nil
		}
	}
	return "", err
}

func probeCommand(ctx context.Context, binary string, args []string) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd, nil
}

func npmPrefix(binary string) string { return filepath.Dir(filepath.Dir(binary)) }

func updateMethod(spec AdapterSpec, binary string) string {
	resolved, err := filepath.EvalSymlinks(binary)
	if err != nil || strings.Contains(resolved, ".app/") || strings.Contains(resolved, "/Cellar/") || strings.Contains(resolved, "/Caskroom/") {
		return "guide"
	}
	if spec.NPMUpdate != "" {
		// Only target the npm prefix that owns this symlink.
		prefix, err := filepath.EvalSymlinks(npmPrefix(binary))
		if err != nil {
			return "guide"
		}
		root := filepath.Join(prefix, "lib", "node_modules", spec.NPMUpdate)
		if rel, err := filepath.Rel(root, resolved); err == nil && filepath.IsLocal(rel) && filepath.Base(filepath.Dir(binary)) == "bin" {
			return "direct"
		}
	} else if len(spec.UpdateArgs) > 0 {
		return "direct"
	}
	return "guide"
}
