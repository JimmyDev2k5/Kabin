package browseruse

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"

	"golang.org/x/sys/unix"
)

func openChrome() error {
	if err := exec.Command("/usr/bin/open", "-b", "com.google.Chrome").Run(); err != nil {
		return fmt.Errorf("Không mở được Google Chrome trên máy này: %w", err)
	}
	return nil
}

// Require an explicit absolute path token. A slash inside a URL is not a file.
var promptFilePath = regexp.MustCompile(`(?:^|\s)(?:"(/[^"\r\n]+)"|'(/[^'\r\n]+)'|(/[^/\s"'][^\s"']*))`)

func promptPaths(prompt string) []string {
	var paths []string
	for _, match := range promptFilePath.FindAllStringSubmatch(prompt, -1) {
		paths = append(paths, match[1]+match[2]+match[3])
	}
	return paths
}

func localDownload(path string) bool {
	var fs unix.Statfs_t
	return filepath.IsAbs(path) && unix.Statfs(path, &fs) == nil && fs.Flags&unix.MNT_LOCAL != 0
}
