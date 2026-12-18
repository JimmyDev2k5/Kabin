package main

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// The helper has a separate build lifecycle. Normal Wails rebuilds only
// sign a new host. Removing the build cache explicitly rebuilds the helper.
func prepare(platform, arch, identity, pub string) error {
	if platform == "darwin" {
		if err := preserveLegacyBundle(); err != nil {
			return err
		}
	}
	root := filepath.Join("build", ".computer-use")
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	dest := filepath.Join(root, platform)
	stamp := strings.Join([]string{arch, identity, pub}, "\n")
	if data, err := os.ReadFile(filepath.Join(dest, "identity")); err == nil {
		if string(data) == stamp {
			return nil
		}
		return errors.New("helper signing identity or target changed, move build/.computer-use/" + platform + " aside before rebuilding")
	}
	dir, err := os.MkdirTemp(root, "stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "app")
	if platform == "darwin" {
		out += ".app"
	}
	if err = os.Mkdir(out, 0700); err != nil {
		return err
	}
	flags := "-s -w -X kabin/internal/computeruse/hostauth.PublicKey=" + pub
	env := append(os.Environ(), "GOOS="+platform, "GOARCH="+arch)
	exe := filepath.Join(out, "Kabin Computer Use.exe")
	if platform == "windows" {
		env = append(env, "CGO_ENABLED=0")
		flags += " -H windowsgui"
	} else {
		env = append(env, "CGO_ENABLED=1", "CGO_CFLAGS=-mmacosx-version-min=13.0", "CGO_LDFLAGS=-mmacosx-version-min=13.0")
		contents := filepath.Join(out, "Contents")
		exe = filepath.Join(contents, "MacOS", "Kabin Computer Use")
		if err = os.MkdirAll(filepath.Dir(exe), 0700); err != nil {
			return err
		}
		res := filepath.Join(contents, "Resources")
		if err = os.Mkdir(res, 0700); err != nil {
			return err
		}
		plist, err := os.ReadFile("build/darwin/ComputerUse.plist")
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(contents, "Info.plist"), plist, 0600); err != nil {
			return err
		}
		// The existing 1024px PNG is the ic10 element of an ICNS file.
		png, e := os.ReadFile("build/appicon.png")
		if e != nil {
			return e
		}
		icon := make([]byte, 16)
		copy(icon, "icns")
		binary.BigEndian.PutUint32(icon[4:], uint32(len(png)+16))
		copy(icon[8:], "ic10")
		binary.BigEndian.PutUint32(icon[12:], uint32(len(png)+8))
		if err = os.WriteFile(filepath.Join(res, "iconfile.icns"), append(icon, png...), 0600); err != nil {
			return err
		}
	}
	if err = command(env, "go", "build", "-buildvcs=false", "-trimpath", "-ldflags", flags, "-o", exe, "./cmd/kabin-computer-use"); err != nil {
		return err
	}
	if platform == "darwin" {
		if err = command(nil, "/usr/bin/codesign", "--force", "--options", "runtime", "--sign", identity, out); err != nil {
			return err
		}
		if err = command(nil, "/usr/bin/codesign", "--verify", "--strict", out); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(dir, "identity"), []byte(stamp), 0600); err != nil {
		return err
	}
	return os.Rename(dir, dest)
}

// Wails reuses the output directory across builds. Preserve older releases
// intact instead of leaving an obsolete nested AX agent in the next bundle.
func preserveLegacyBundle() error {
	bundle := filepath.Join("build", "bin", "kabin.app")
	_, err := os.Lstat(filepath.Join(bundle, "Contents", "Helpers", "Kabin Computer Use.app"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	backup, err := os.MkdirTemp(filepath.Dir(bundle), "legacy-")
	if err != nil {
		return err
	}
	return os.Rename(bundle, filepath.Join(backup, "kabin.app"))
}
