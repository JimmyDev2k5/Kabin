// Package hostauth verifies build attestations for the executable at the
// kernel-reported peer path. The helper contains only the build public key.
package hostauth

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

var PublicKey string // set once when compiling the independent helper

func ProofPath(exe string) string {
	if filepath.Base(filepath.Dir(exe)) == "MacOS" {
		return filepath.Dir(filepath.Dir(filepath.Dir(exe))) + ".sig"
	}
	return exe + ".sig"
}

func Message(exe string) ([]byte, error) {
	f, err := os.Open(exe)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	h.Write([]byte("Kabin desktop host v1\x00"))
	if _, err = io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func Verify(exe string) bool {
	pub, err := hex.DecodeString(PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return false
	}
	proof := ProofPath(exe)
	st, err := os.Lstat(proof)
	if err != nil || !st.Mode().IsRegular() || st.Size() != ed25519.SignatureSize {
		return false
	}
	sig, err := os.ReadFile(proof)
	if err != nil {
		return false
	}
	msg, err := Message(exe)
	return err == nil && ed25519.Verify(pub, msg, sig)
}
