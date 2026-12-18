package chromehost

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	buildassets "kabin/build"
	chromeextension "kabin/chrome-extension"
	"kabin/internal/browseruse"
	"kabin/internal/store"
)

// Windows cannot replace a running executable. Keep at most two known host
// names and switch the manifest atomically after the inactive copy is ready.
const alternateHost = "kabin-browser-host-alt.exe"
const hostID = "com.kabin.browser_use"
const chromeOrigin = browseruse.ChromeOrigin

var setupLock sync.Mutex
var errRegistration = errors.New("Đã có đăng ký Chrome khác. Kabin giữ nguyên cấu hình đó.")

type chromeManifest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Path        string   `json:"path"`
	Type        string   `json:"type"`
	Origins     []string `json:"allowed_origins"`
}

func hostName() string {
	if runtime.GOOS == "windows" {
		return "kabin-browser-host.exe"
	}
	return "kabin-browser-host"
}

// In development a standalone executable can also serve as a stdio relay. It must never
// start the desktop UI, access chat, or take the publisher lock.
func RunIfHost() bool {
	if name := filepath.Base(os.Args[0]); name != hostName() && !(runtime.GOOS == "windows" && name == alternateHost) {
		return false
	}
	if len(os.Args) < 2 || os.Args[1] != chromeOrigin {
		return true
	}
	_ = browseruse.Serve(os.Stdin, os.Stdout)
	return true
}

// Setup checks authorization under the same lock used for installation.
func Setup(authorize func() error) (string, error) {
	setupLock.Lock()
	defer setupLock.Unlock()
	if err := authorize(); err != nil {
		return "", err
	}
	db, err := store.DefaultDBPath()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(db), "browser-host")
	manifest, _, err := chromeRegistration(dir)
	if err != nil {
		return "", err
	}
	folder, err := installChrome(dir, manifest, hostBinary, true)
	if err != nil {
		return "", err
	}
	if err = registerChrome(manifest); err != nil {
		return "", err
	}
	showChromeSetup(folder)
	return folder, nil
}

// Refresh only a user registration that already belongs to Kabin. Run before
// publishing the desktop endpoint, while holding the single-instance lock.
// This also supports standalone Browser Use when Computer Use is disabled.
func Refresh(dir string) error {
	setupLock.Lock()
	defer setupLock.Unlock()
	registration, registered, err := chromeRegistration(dir)
	if err != nil || !registered {
		return err
	}
	if len(buildassets.ChromeHost) == 0 {
		// Never replace an installed release host with a development build.
		return nil
	}
	_, err = installChrome(dir, registration, hostBinary, false)
	return err
}

func hostBinary() ([]byte, error) {
	if len(buildassets.ChromeHost) != 0 {
		return buildassets.ChromeHost, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "darwin" && filepath.Base(filepath.Dir(exe)) == "MacOS" {
		return nil, errors.New("Bản này thiếu cầu nối Chrome. Hãy chạy build-macos.sh để đóng gói lại.")
	}
	return os.ReadFile(exe)
}

func installChrome(dir, registration string, source func() ([]byte, error), setup bool) (string, error) {
	host := filepath.Join(dir, hostName())
	config := chromeManifest{hostID, "Kabin Chrome Browser Use", host, "stdio", []string{chromeOrigin}}
	info, err := os.Lstat(registration)
	exists := err == nil
	if exists {
		if !info.Mode().IsRegular() || info.Size() > 8192 {
			return "", errRegistration
		}
		var old chromeManifest
		raw, e := os.ReadFile(registration)
		if e != nil || json.Unmarshal(raw, &old) != nil || old.Name != hostID || old.Type != "stdio" ||
			len(old.Origins) != 1 || old.Origins[0] != chromeOrigin ||
			(old.Path != host && !(runtime.GOOS == "windows" && old.Path == filepath.Join(dir, alternateHost))) {
			return "", errRegistration
		}
		config = old
	} else if !os.IsNotExist(err) {
		return "", err
	} else if !setup {
		return "", nil
	} else if _, e := os.Lstat(host); !os.IsNotExist(e) {
		return "", errRegistration
	}
	for _, base := range []string{dir, filepath.Dir(registration)} {
		if err = os.MkdirAll(base, 0700); err != nil {
			return "", err
		}
		if info, e := os.Lstat(base); e != nil || !info.IsDir() {
			return "", errRegistration
		}
	}
	var folder string
	if setup {
		folder, err = unpackChrome(dir)
		if err != nil {
			return "", err
		}
	}
	binary, err := source()
	if err != nil {
		return "", err
	}
	if err = publishChromeFile(config.Path, binary, 0700); err != nil {
		if !exists || !hostInUse(err) {
			return "", err
		}
		if config.Path == host {
			config.Path = filepath.Join(dir, alternateHost)
		} else {
			config.Path = host
		}
		if err = publishChromeFile(config.Path, binary, 0700); err != nil {
			return "", err
		}
	} else if exists {
		// Preserve the original registration byte for byte when its path is unchanged.
		return folder, nil
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", err
	}
	if err = publishChromeFile(registration, data, 0600); err != nil {
		return "", err
	}
	return folder, nil
}

func publishChromeFile(path string, data []byte, mode fs.FileMode) error {
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errRegistration
		}
		if info.Size() == int64(len(data)) {
			if old, e := os.ReadFile(path); e == nil && bytes.Equal(old, data) &&
				(runtime.GOOS == "windows" || info.Mode().Perm() == mode) {
				return nil
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".kabin-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func unpackChrome(dir string) (string, error) {
	files := chromeextension.Files
	hash := sha256.New()
	if err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		data, e := fs.ReadFile(files, name)
		if e == nil {
			fmt.Fprintf(hash, "%s %x\n", name, sha256.Sum256(data))
		}
		return e
	}); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, fmt.Sprintf("Kabin-Chrome-%x", hash.Sum(nil)[:6]))
	if _, err := os.Lstat(dest); os.IsNotExist(err) {
		tmp, e := os.MkdirTemp(dir, ".extension-*")
		if e != nil {
			return "", e
		}
		defer os.RemoveAll(tmp)
		if e = os.CopyFS(tmp, files); e != nil {
			return "", e
		}
		if e = os.Rename(tmp, dest); e != nil {
			return "", e
		}
	}
	// Do not offer an edited or substituted directory for loading.
	err := filepath.WalkDir(dest, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errRegistration
		}
		if d.IsDir() {
			return nil
		}
		name, e := filepath.Rel(dest, path)
		if e != nil {
			return e
		}
		expected, e := fs.ReadFile(files, filepath.ToSlash(name))
		info, statErr := d.Info()
		if e != nil || statErr != nil || !info.Mode().IsRegular() || info.Size() != int64(len(expected)) {
			return errRegistration
		}
		actual, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(actual, expected) {
			return errRegistration
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	err = fs.WalkDir(files, ".", func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		_, e = os.Stat(filepath.Join(dest, name))
		return e
	})
	return dest, err
}
