package winproc

import (
	"context"
	"golang.org/x/sys/windows"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestPlannerContainerChild(t *testing.T) {
	if len(os.Args) < 4 || os.Args[len(os.Args)-2] != "--probe-container" {
		return
	}
	const tokenIsAppContainer = windows.TokenLogonSid + 1
	var confined, n uint32
	if windows.GetTokenInformation(windows.GetCurrentProcessToken(), tokenIsAppContainer, (*byte)(unsafe.Pointer(&confined)), 4, &n) != nil || confined != 1 {
		os.Exit(10)
	}
	if os.Getenv("KABIN_OUTSIDE_ENV") != "" {
		os.Exit(11)
	}
	path := os.Args[len(os.Args)-1]
	if _, e := os.ReadFile(path); e == nil {
		os.Exit(12)
	}
	if e := os.WriteFile(path+".write", []byte("test"), 0600); e == nil {
		os.Exit(13)
	}
	if exec.Command(filepath.Join(windowsSystemRoot(), "System32", "whoami.exe")).Run() == nil {
		os.Exit(14)
	}
	if e := os.WriteFile("inside", []byte("test"), 0600); e != nil {
		os.Exit(15)
	}
	os.Stdout.WriteString("restricted")
	os.Exit(0)
}
func TestPlannerWindowsBoundary(t *testing.T) {
	t.Setenv("KABIN_OUTSIDE_ENV", "private")
	home := t.TempDir()
	dir := t.TempDir()
	file := filepath.Join(home, "outside")
	if e := os.WriteFile(file, []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(exe)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "sample.exe")
	if e = os.WriteFile(path, data, 0700); e != nil {
		t.Fatal(e)
	}
	pg, e := NewPlannerGroup()
	if e != nil {
		t.Fatal(e)
	}
	defer pg.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { pg.Close() })
	defer stop()
	sp, e := SpawnPlanner(ctx, path, []string{"-test.run=^TestPlannerContainerChild$", "--", "--probe-container", file}, dir, home, pg)
	if e != nil {
		t.Fatal(e)
	}
	defer sp.Stdout.Close()
	defer sp.Stderr.Close()
	defer sp.Stdin.Close()
	out, _ := io.ReadAll(sp.Stdout)
	code, e := sp.Wait()
	if e != nil || code != 0 || strings.TrimSpace(string(out)) != "restricted" {
		t.Fatalf("isolation probe failed %d %v", code, e)
	}
	if _, e = os.Stat(file + ".write"); !os.IsNotExist(e) {
		t.Fatal("write escaped")
	}
}
