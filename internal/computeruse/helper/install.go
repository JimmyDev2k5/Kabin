package helper

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	buildassets "kabin/build"
)

var errInstallation = errors.New("Kabin Computer Use đã cài khác bản đi kèm. Hãy kiểm tra bản cài đặt trước khi cập nhật helper.")

// Only materialize the embedded, signed build on first use. Never replace
// an existing installation, silently downgrade it or trust an arbitrary path.
func ensureInstalled() (string, error) {
	dest, err := installPath()
	if err != nil {
		return "", err
	}
	files, err := fs.Sub(buildassets.Helper, buildassets.HelperRoot)
	if err != nil {
		return "", ErrHelper
	}
	if _, err = fs.Stat(files, "."); err != nil {
		return "", ErrHelper
	}
	if err = install(files, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func install(files fs.FS, dest string) error {
	if _, err := os.Lstat(dest); os.IsNotExist(err) {
		parent := filepath.Dir(dest)
		if err = os.MkdirAll(parent, 0700); err != nil {
			return err
		}
		dir, err := os.MkdirTemp(parent, ".kabin-helper-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		if err = os.CopyFS(dir, files); err != nil {
			return err
		}
		if err = os.Chmod(filepath.Join(dir, agentBinary), 0700); err != nil {
			return err
		}
		if err = publishInstall(dir, dest); err != nil && !os.IsExist(err) {
			return err
		}
	} else if err != nil {
		return err
	}
	return verifyFiles(files, dest)
}

func verifyFiles(files fs.FS, dest string) error {
	// Walk from disk to reject links and unexpected files before opening them.
	err := filepath.WalkDir(dest, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 || (!entry.IsDir() && !entry.Type().IsRegular()) {
			return errInstallation
		}
		name, err := filepath.Rel(dest, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		st, err := fs.Stat(files, name)
		if err != nil || st.IsDir() != entry.IsDir() {
			return errInstallation
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil || info.Size() != st.Size() {
			return errInstallation
		}
		expected, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		actual, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(actual, expected) {
			return errInstallation
		}
		return nil
	})
	if err != nil {
		return err
	}
	return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if _, err = os.Lstat(filepath.Join(dest, name)); err != nil {
			return errInstallation
		}
		return nil
	})
}
