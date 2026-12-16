package browseruse

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

func openChrome() error {
	var candidates []string
	if exe, err := exec.LookPath("chrome.exe"); err == nil {
		candidates = append(candidates, exe)
	}
	for _, name := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if base := os.Getenv(name); base != "" {
			candidates = append(candidates, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	for _, exe := range candidates {
		if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
			command := exec.Command(exe, "about:blank")
			if err := command.Start(); err == nil {
				go func() { _ = command.Wait() }()
				return nil
			}
		}
	}
	return errors.New("Kabin chưa tìm được Google Chrome trên máy này.")
}

var promptFilePath = regexp.MustCompile(`(?i)(?:[a-z]:[\\/][^\s"'<>|*?]+|\\\\[^\s"'<>|*?]+)`)

func promptPaths(prompt string) []string {
	return promptFilePath.FindAllString(prompt, -1)
}

func localDownload(path string) bool {
	volume := filepath.VolumeName(path)
	return filepath.IsAbs(path) && len(volume) == 2 && volume[1] == ':'
}
