package drivers

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Finder does not source shell profiles. Preserve any explicit PATH and add
// common CLI locations for Kabin and child scripts using /usr/bin/env node.
func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dirs := filepath.SplitList(os.Getenv("PATH"))
	add := func(dir string) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	for _, dir := range []string{".local/bin", ".agy/bin", ".opencode/bin", ".volta/bin", ".npm-global/bin", ".bun/bin"} {
		add(filepath.Join(home, dir))
	}
	nvm := filepath.Join(home, ".nvm")
	alias, _ := os.ReadFile(filepath.Join(nvm, "alias", "default"))
	version := "v" + strings.TrimPrefix(strings.TrimSpace(string(alias)), "v")
	entries, _ := os.ReadDir(filepath.Join(nvm, "versions", "node"))
	for _, entry := range slices.Backward(entries) {
		if entry.Name() == version || strings.HasPrefix(entry.Name(), version+".") {
			add(filepath.Join(nvm, "versions", "node", entry.Name(), "bin"))
		}
	}
	add("/opt/homebrew/bin")
	add("/usr/local/bin")
	_ = os.Setenv("PATH", strings.Join(dirs, ":"))
}
