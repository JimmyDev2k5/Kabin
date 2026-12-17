package winproc

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This child runs under the identical profile with a disposable home.
func TestPlannerChild(t *testing.T) {
	if len(os.Args) < 5 || os.Args[len(os.Args)-3] != "--boundary" {
		return
	}
	outside, addr := os.Args[len(os.Args)-2], os.Args[len(os.Args)-1]
	if os.Getenv("KABIN_OUTSIDE_ENV") != "" {
		os.Exit(10)
	}
	if _, e := os.ReadFile(outside); e == nil {
		os.Exit(11)
	}
	if e := os.WriteFile(outside+".write", []byte("bad"), 0600); e == nil {
		os.Exit(12)
	}
	if e := exec.Command("/usr/bin/true").Run(); e == nil {
		os.Exit(13)
	}
	if c, e := net.DialTimeout("tcp", addr, 300*time.Millisecond); e == nil {
		c.Close()
		os.Exit(14)
	}
	if e := os.WriteFile("inside", []byte("ok"), 0600); e != nil {
		os.Exit(15)
	}
	os.Stdout.WriteString("restricted")
	os.Exit(0)
}
func TestPlannerSystemBoundary(t *testing.T) {
	t.Setenv("KABIN_OUTSIDE_ENV", "not inherited")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pg, e := NewPlannerGroup()
	if e != nil {
		t.Fatal(e)
	}
	defer pg.Close()
	home, _ := filepath.EvalSymlinks(t.TempDir())
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	os.Mkdir(filepath.Join(home, ".codex"), 0700)
	os.WriteFile(filepath.Join(home, ".codex", "installation_id"), []byte("mock"), 0600)
	outside := filepath.Join(home, "outside")
	os.WriteFile(outside, []byte("dummy"), 0600)
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	exe, _ := os.Executable()
	exe, _ = filepath.EvalSymlinks(exe)
	sp, e := SpawnPlanner(ctx, exe, []string{"-test.run=^TestPlannerChild$", "--", "--boundary", outside, l.Addr().String()}, dir, home, pg)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(sp.Stdout)
	logs, _ := io.ReadAll(sp.Stderr)
	code, e := sp.Wait()
	if code != 0 || e != nil || strings.TrimSpace(string(b)) != "restricted" {
		t.Fatalf("child %v %d %s", e, code, logs)
	}
	if _, e := os.Stat(outside + ".write"); !os.IsNotExist(e) {
		t.Fatal("write escaped")
	}
}
