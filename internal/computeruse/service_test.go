package computeruse

import (
	"context"
	"crypto/rand"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"kabin/internal/store"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDevice struct{ calls, event atomic.Int32 }

func (f *fakeDevice) Open(string) (native.Panel, error) { return f, nil }
func (f *fakeDevice) Event() int                        { return int(f.event.Swap(0)) }
func (f *fakeDevice) Update(string, bool)               {}
func (f *fakeDevice) Close()                            {}
func (f *fakeDevice) Launch(string) error               { f.calls.Add(1); return nil }
func (f *fakeDevice) Inspect() (string, error)          { return "Xin chào", nil }
func (f *fakeDevice) Connected() bool                   { return true }
func (f *fakeDevice) ReadSelection(context.Context, string, string) (string, error) {
	return "Một hai ba", nil
}
func setup(t *testing.T) (*Service, *fakeDevice, Request) {
	t.Helper()
	dir := t.TempDir()
	db, e := store.Open(filepath.Join(dir, "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	gen, e := db.Generation(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	f := &fakeDevice{}
	key := make([]byte, 32)
	rand.Read(key)
	s := &Service{DB: db, Gate: control.New(db, key), Device: f, Web: f, Directory: dir, Key: key}
	t.Cleanup(func() { s.StopFor(""); db.Close() })
	if e = s.Enable(true); e != nil {
		t.Fatal(e)
	}
	return s, f, Request{ID: rand.Text(), Explicit: true, Generation: gen, Prompt: "Mở " + native.Editor}
}
func waitPhase(t *testing.T, s *Service, phase string) *Snapshot {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		v := s.Snapshot("")
		if v != nil && v.Phase == phase {
			return v
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("wanted %s got %+v", phase, s.Snapshot(""))
	return nil
}
func TestReplayAfterTakeover(t *testing.T) {
	s, f, r := setup(t)
	f.event.Store(native.Takeover)
	v, e := s.Start(r)
	if e != nil {
		t.Fatal(e)
	}
	snap := waitPhase(t, s, "paused")
	if e = s.Control(v.ID, "resume", snap.Revision-1, ""); e == nil {
		t.Fatal("stale resume")
	}
	time.Sleep(330 * time.Millisecond)
	if f.calls.Load() != 0 {
		t.Fatal("dispatch while paused")
	}
	if e = s.Control(v.ID, "resume", snap.Revision, ""); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	dup, e := s.Start(r)
	if e != nil || dup.ID != v.ID || f.calls.Load() != 1 {
		t.Fatal(e, dup)
	}
	r.Prompt = "Save other.txt: unsafe"
	if _, e = s.Start(r); e == nil {
		t.Fatal("changed retry")
	}
	r.Prompt = "Mở " + native.Editor
	if _, e = s.DB.DeleteConversation(context.Background(), v.Conversation); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Start(r); e == nil {
		t.Fatal("recreated deleted turn")
	}
}
func TestChromeReport(t *testing.T) {
	s, f, r := setup(t)
	r.Prompt = "Lưu tin.txt từ vùng chọn https://example.org/"
	if Route(r) != "mixed" {
		t.Fatal("route")
	}
	v, e := s.Start(r)
	if e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	b, e := os.ReadFile(filepath.Join(s.Directory, "tin.txt"))
	if string(b) != "Một hai ba" || e != nil || f.calls.Load() != 1 {
		t.Fatal(string(b), e)
	}
	h, e := s.DB.ChatHistory(context.Background(), v.Conversation, 0, 5)
	if e != nil || len(h.Turns) != 1 || len(h.Turns[0].Replies) != 1 || !strings.Contains(h.Turns[0].Replies[0].Text, "tin.txt") {
		t.Fatal(h, e)
	}
}
func TestApprovalCannotTransfer(t *testing.T) {
	s, f, r := setup(t)
	r.Prompt = "Ghi đè note.txt: new"
	path := filepath.Join(s.Directory, "note.txt")
	if e := os.WriteFile(path, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	v, e := s.Start(r)
	if e != nil {
		t.Fatal(e)
	}
	a := waitPhase(t, s, "approval")
	if e = s.Control(v.ID, "allow", a.Revision, "wrong"); e == nil {
		t.Fatal("accepted stale decision")
	}
	if e = os.WriteFile(path, []byte("user edit"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = s.Control(v.ID, "allow", a.Revision, a.Approval); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Failed")
	b, _ := os.ReadFile(path)
	if string(b) != "user edit" || f.calls.Load() != 0 {
		t.Fatal("changed target lost")
	}
}
func TestExcluded(t *testing.T) {
	s, _, r := setup(t)
	for _, r.Prompt = range []string{"Mở Terminal", "Save ../escape.txt: no", "Send to QA", "Lưu x.txt từ vùng chọn https://u:p@example.org", "Tóm tắt vùng chọn " + native.Editor, "Mở " + native.Editor + " && whoami"} {
		if _, e := s.Start(r); e == nil {
			t.Fatal("unexpected admission", r.Prompt)
		}
	}
}
func TestStopBeforeLaunch(t *testing.T) {
	s, f, r := setup(t)
	v, e := s.Start(r)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Control(v.ID, "stop", 0, ""); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Cancelled")
	if f.calls.Load() != 0 {
		t.Fatal("issued input after Stop")
	}
}
