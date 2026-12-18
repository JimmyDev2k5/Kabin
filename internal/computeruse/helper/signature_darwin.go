package helper

import (
	"crypto/sha256"
	"debug/macho"
	"encoding/hex"
	"io"
	"os/exec"
	"path/filepath"
)

// Filled by the packaging script. Pin the host's sections (including data
// and embedded assets), which do not change when the outer bundle is signed.
var HostDigest string

func Digest(path string) string {
	f, e := macho.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	for _, s := range f.Sections {
		if s.Offset == 0 || s.Size == 0 {
			continue
		}
		if _, e = io.CopyN(h, s.Open(), int64(s.Size)); e != nil {
			return ""
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func validHost(path string) bool {
	if HostDigest == "" || Digest(path) != HostDigest {
		return false
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	return exec.Command("/usr/bin/codesign", "--verify", "--strict", "--deep", bundle).Run() == nil
}
