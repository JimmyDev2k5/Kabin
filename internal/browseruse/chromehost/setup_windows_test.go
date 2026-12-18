package chromehost

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestChromeUpgradeLockedHost(t *testing.T) {
	dir := t.TempDir()
	registration := filepath.Join(dir, hostID+".json")
	host := filepath.Join(dir, hostName())
	raw, _ := json.Marshal(chromeManifest{hostID, "Kabin", host, "stdio", []string{chromeOrigin}})
	if err := os.WriteFile(registration, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(host, []byte("v1"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{alternateHost, hostName()} {
		locked, err := os.Open(host) // No FILE_SHARE_DELETE, like an active native host.
		if err != nil {
			t.Fatal(err)
		}
		_, err = installChrome(dir, registration, func() ([]byte, error) { return []byte(next), nil }, false)
		locked.Close()
		if err != nil {
			t.Fatal(err)
		}
		host = filepath.Join(dir, next)
		var cfg chromeManifest
		if b, err := os.ReadFile(registration); err != nil || json.Unmarshal(b, &cfg) != nil || cfg.Path != host || len(cfg.Origins) != 1 || cfg.Origins[0] != chromeOrigin {
			t.Fatal("manifest did not switch safely")
		}
		if b, err := os.ReadFile(host); err != nil || string(b) != next {
			t.Fatal("incorrect replacement")
		}
	}
}
