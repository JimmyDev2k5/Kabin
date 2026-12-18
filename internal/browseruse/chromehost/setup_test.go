package chromehost

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func prepareChrome(dir, registration, exe string) (string, error) {
	return installChrome(dir, registration, func() ([]byte, error) { return os.ReadFile(exe) }, true)
}

func TestChromeSetup(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "self")
	hostDir := filepath.Join(root, "browser-host")
	config := filepath.Join(root, "Chrome", hostID+".json")
	if err := os.WriteFile(exe, []byte("sample"), 0700); err != nil {
		t.Fatal(err)
	}
	folder, e := prepareChrome(hostDir, config, exe)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(config)
	var m chromeManifest
	if e != nil || json.Unmarshal(raw, &m) != nil || m.Name != hostID || m.Type != "stdio" || len(m.Origins) != 1 || m.Path != filepath.Join(hostDir, hostName()) {
		t.Fatal("host manifest")
	}
	var ext struct{ Key, Version string }
	data, e := os.ReadFile(filepath.Join(folder, "manifest.json"))
	if e != nil || json.Unmarshal(data, &ext) != nil || ext.Version != "0.10.0" {
		t.Fatal("extension manifest")
	}
	key, e := base64.StdEncoding.DecodeString(ext.Key)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(key)
	var id []byte
	for _, n := range sum[:16] {
		id = append(id, 'a'+n/16, 'a'+n%16)
	}
	if m.Origins[0] != "chrome-extension://"+string(id)+"/" {
		t.Fatal("origin mismatch")
	}
	for _, name := range []string{"embed.go", "tests", "setup-host-macos.sh", "setup-host.ps1"} {
		if _, e = os.Stat(filepath.Join(folder, name)); !os.IsNotExist(e) {
			t.Fatalf("unexpected unpacked file %s", name)
		}
	}
	if f, e := prepareChrome(hostDir, config, exe); e != nil || f != folder {
		t.Fatal("repeat", e)
	}
	if err := os.WriteFile(filepath.Join(folder, "page.js"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e := prepareChrome(hostDir, config, exe); !errors.Is(e, errRegistration) {
		t.Fatal("modified extension", e)
	}
}
func TestChromeSetupConflicts(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "other.json")
	data := []byte(`{"name":"com.kabin.browser_use","path":"other"}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, e := prepareChrome(filepath.Join(root, "host"), path, ""); !errors.Is(e, errRegistration) {
		t.Fatal(e)
	}
	if got, e := os.ReadFile(path); e != nil || !bytes.Equal(data, got) {
		t.Fatal("modified existing registration")
	}
}

func TestChromeAutoUpdate(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "browser-host")
	registration := filepath.Join(root, "registration.json")
	host := filepath.Join(dir, hostName())
	update := func() error {
		_, err := installChrome(dir, registration, func() ([]byte, error) { return []byte("v2"), nil }, false)
		return err
	}
	if err := update(); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Fatal("created a registration without opt-in")
	}
	config := chromeManifest{hostID, "Installed manually", host, "stdio", []string{chromeOrigin}}
	raw, _ := json.Marshal(config)
	if err := os.WriteFile(registration, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := update(); err != nil {
		t.Fatal("missing host", err)
	}
	if err := os.WriteFile(host, []byte("v1"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := update(); err != nil {
		t.Fatal(err)
	}
	first, err := os.Stat(host)
	if err != nil {
		t.Fatal(err)
	}
	if err := update(); err != nil {
		t.Fatal(err)
	}
	again, err := os.Stat(host)
	if err != nil || !os.SameFile(first, again) {
		t.Fatal("unchanged host replaced")
	}
	if b, err := os.ReadFile(host); err != nil || string(b) != "v2" {
		t.Fatal("old host not replaced")
	}
	if b, err := os.ReadFile(registration); err != nil || !bytes.Equal(b, raw) {
		t.Fatal("changed registration")
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("unexpected files", files)
	}
	for _, field := range []string{"path", "type", "name", "origin", "extra"} {
		t.Run(field, func(t *testing.T) {
			bad := config
			switch field {
			case "path":
				bad.Path = filepath.Join(root, hostName())
			case "type":
				bad.Type = "other"
			case "name":
				bad.Name = "other"
			case "origin":
				bad.Origins = []string{"chrome-extension://different/"}
			case "extra":
				bad.Origins = []string{chromeOrigin, "chrome-extension://different/"}
			}
			data, _ := json.Marshal(bad)
			if err := os.WriteFile(registration, data, 0600); err != nil {
				t.Fatal(err)
			}
			if err := update(); !errors.Is(err, errRegistration) {
				t.Fatal("accepted conflict", err)
			}
			if b, err := os.ReadFile(registration); err != nil || !bytes.Equal(b, data) {
				t.Fatal("overwrote conflict")
			}
		})
	}
}
