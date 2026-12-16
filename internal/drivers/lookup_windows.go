//go:build windows

package drivers

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"kabin/internal/winproc"
)

func localAgentPath(name string) (string, error) {
	resolved, err := exec.LookPath(name)
	if err == nil {
		return resolved, nil
	}
	var dirs []string
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		dirs = append(dirs, filepath.Join(local, "Microsoft", "WindowsApps"))
		if name == "agy" {
			dirs = append(dirs, filepath.Join(local, "agy", "bin"))
		}
	}
	if roaming := os.Getenv("APPDATA"); roaming != "" {
		dirs = append(dirs, filepath.Join(roaming, "npm"))
	}
	if appDir := os.Getenv("ProgramFiles"); appDir != "" && (name == "node" || name == "npm") {
		dirs = append(dirs, filepath.Join(appDir, "nodejs"))
	}
	for _, dir := range dirs {
		if resolved, findErr := exec.LookPath(filepath.Join(dir, name)); findErr == nil {
			return resolved, nil
		}
	}
	if name == "codex" {
		if path := packagedCodexPath(); path != "" {
			return path, nil
		}
	}
	return "", err
}

func packagedCodexPath() string {
	if os.Getenv("SystemRoot") == "" {
		return ""
	}
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-Command",
		`Get-AppxPackage -Name OpenAI.Codex | ForEach-Object { $_.InstallLocation }`)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, location := range strings.Split(string(out), "\n") {
		location = strings.TrimSpace(location)
		if !filepath.IsAbs(location) {
			continue
		}
		if path, err := exec.LookPath(filepath.Join(location, "app", "resources", "codex.exe")); err == nil {
			return path
		}
	}
	return ""
}

func probeCommand(ctx context.Context, binary string, args []string) (*exec.Cmd, error) {
	program, command, err := winproc.CommandLine(binary, args)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, program)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: command, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd, nil
}
