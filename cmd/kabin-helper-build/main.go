// Wails runs these hooks from build/bin. Keep the build key out of the
// application, the source tree and the per-user helper installation.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"kabin/internal/computeruse/hostauth"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 3 {
		return errors.New("expected prepare or sign and target platform")
	}
	platform, arch, ok := strings.Cut(os.Args[2], "/")
	if !ok || (platform != "darwin" && platform != "windows") || (arch != "arm64" && arch != "amd64") {
		return errors.New("unsupported Computer Use target")
	}
	if err := os.Chdir("../.."); err != nil {
		return err
	}
	if _, err := os.Stat("wails.json"); err != nil {
		return err
	}
	key, err := buildKey()
	if err != nil {
		return err
	}
	identity := os.Getenv("KABIN_MAC_SIGN_IDENTITY")
	if identity == "" {
		identity = "-"
	}
	switch os.Args[1] {
	case "prepare":
		return prepare(platform, arch, identity, hex.EncodeToString(key.Public().(ed25519.PublicKey)))
	case "sign":
		if len(os.Args) != 4 || !filepath.IsAbs(os.Args[3]) {
			return errors.New("missing Wails executable")
		}
		exe := os.Args[3]
		if platform == "darwin" {
			bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
			if err := command(nil, "/usr/bin/codesign", "--force", "--options", "runtime", "--sign", identity, bundle); err != nil {
				return err
			}
			if err := command(nil, "/usr/bin/codesign", "--verify", "--strict", "--deep", bundle); err != nil {
				return err
			}
		}
		msg, err := hostauth.Message(exe)
		if err != nil {
			return err
		}
		return publish(hostauth.ProofPath(exe), ed25519.Sign(key, msg))
	}
	return errors.New("unknown build hook")
}

func buildKey() (ed25519.PrivateKey, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "Kabin", "build")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "host.ed25519")
	if _, err = os.Lstat(path); os.IsNotExist(err) {
		_, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		_, err = f.Write(key.Seed())
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return nil, err
		}
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != ed25519.SeedSize || (runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0) {
		return nil, errors.New("invalid or unprotected Kabin build key")
	}
	seed, err := os.ReadFile(path)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("cannot read Kabin build key")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func command(env []string, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Env = env
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func publish(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".kabin-sign-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
