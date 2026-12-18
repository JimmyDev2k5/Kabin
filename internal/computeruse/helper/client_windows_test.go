package helper

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

func TestPrivatePipePeers(t *testing.T) {
	var id [16]byte
	rand.Read(id[:])
	name := pipePrefix + hex.EncodeToString(id[:])
	srv, err := listenPipe(name)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(srv)
	if second, err := listenPipe(name); err == nil {
		windows.CloseHandle(second)
		t.Fatal("second listener accepted")
	}
	w, err := windows.UTF16PtrFromString(name)
	if err != nil {
		t.Fatal(err)
	}
	client, err := windows.CreateFile(w, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(client)
	if err = acceptPipe(srv); err != nil {
		t.Fatal(err)
	}
	var owner, caller uint32
	if err = windows.GetNamedPipeServerProcessId(client, &owner); err != nil {
		t.Fatal(err)
	}
	if err = windows.GetNamedPipeClientProcessId(srv, &caller); err != nil {
		t.Fatal(err)
	}
	if int(owner) != os.Getpid() || owner != caller {
		t.Fatal(owner, caller)
	}
	if validHost(owner) {
		t.Fatal("accepted unsigned test process")
	}
}
