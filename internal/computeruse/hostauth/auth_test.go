package hostauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestHostAttestation(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	orig := PublicKey
	defer func() { PublicKey = orig }()
	dir := t.TempDir()
	for _, name := range []string{"kabin.app/Contents/MacOS/kabin", "kabin.exe"} {
		exe := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(exe), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(exe, []byte("dev"), 0600); err != nil {
			t.Fatal(err)
		}
		proof := ProofPath(exe)
		if filepath.Dir(proof) != dir {
			t.Fatal(proof)
		}
		PublicKey = hex.EncodeToString(pub)
		if Verify(exe) {
			t.Fatal("missing proof")
		}
		for _, build := range []string{"dev", "production", "reload"} {
			if err = os.WriteFile(exe, []byte(build), 0600); err != nil {
				t.Fatal(err)
			}
			if Verify(exe) {
				t.Fatal("replayed old proof")
			}
			msg, e := Message(exe)
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(proof, ed25519.Sign(key, msg), 0600); e != nil {
				t.Fatal(e)
			}
			if !Verify(exe) {
				t.Fatal("valid signed host rejected")
			}
		}
		other, _, _ := ed25519.GenerateKey(rand.Reader)
		PublicKey = hex.EncodeToString(other)
		if Verify(exe) {
			t.Fatal("untrusted signing key")
		}
	}
}
