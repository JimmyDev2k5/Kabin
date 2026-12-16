//go:build windows

package drivers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func updateMethod(spec AdapterSpec, binary string) string {
	path := strings.ToLower(filepath.ToSlash(binary))
	if spec.ID == "codex" && strings.Contains(path, "/windowsapps/") {
		return "store"
	}
	if spec.NPMUpdate != "" {
		if !strings.EqualFold(filepath.Ext(binary), ".cmd") {
			return "guide"
		}
		file := filepath.Join(filepath.Dir(binary), "node_modules", filepath.FromSlash(spec.NPMUpdate), "package.json")
		raw, err := os.ReadFile(file)
		var pkg struct{ Name string }
		if err == nil && json.Unmarshal(raw, &pkg) == nil && pkg.Name == spec.NPMUpdate {
			return "direct"
		}
	}
	if len(spec.UpdateArgs) > 0 {
		return "direct"
	}
	return "guide"
}

func npmPrefix(binary string) string { return filepath.Dir(binary) }
