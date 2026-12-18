package computeruse

import (
	"context"
	"crypto/rand"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"kabin/internal/store"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDevice struct{ event atomic.Int32 }

func (f *fakeDevice) Open(string) (native.Panel, error) { return f, nil }
func (f *fakeDevice) Event() int                        { return int(f.event.Swap(0)) }
func (f *fakeDevice) Update(native.CursorPhase)         {}
func (f *fakeDevice) Close()                            {}
func (f *fakeDevice) Connected() bool                   { return true }
func (f *fakeDevice) Applications() []native.Application {
	return []native.Application{{Key: "chrome", Name: "Chrome", Path: "/test/Chrome.app"}}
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
	s := &Service{DB: db, Gate: control.New(db, key), Device: f, Web: f, Key: key}
	t.Cleanup(func() { s.StopFor(""); db.Close() })
	if e = db.SaveComputerPreferences(context.Background(), store.ComputerPreferences{
		Allowed: map[string]bool{"editor": true, "chrome": true, "paint": true, "word": true},
	}); e != nil {
		t.Fatal(e)
	}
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
	s, f, r := liveSetup(t)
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
	if len(f.actions) != 0 {
		t.Fatal("dispatch while paused")
	}
	if e = s.Control(v.ID, "resume", snap.Revision, ""); e != nil {
		t.Fatal(e)
	}
	approveLive(t, s)
	waitPhase(t, s, "Done")
	dup, e := s.Start(r)
	if e != nil || dup.ID != v.ID || len(f.actions) != 2 {
		t.Fatal(e, dup)
	}
	original := r.Prompt
	r.Prompt = "different"
	if _, e = s.Start(r); e == nil {
		t.Fatal("changed retry")
	}
	r.Prompt = original
	if _, e = s.DB.DeleteConversation(context.Background(), v.Conversation); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Start(r); e == nil {
		t.Fatal("recreated deleted turn")
	}
}
func TestApprovalCannotTransfer(t *testing.T) {
	s, d, r := liveSetup(t)
	var minimized atomic.Bool
	s.Compact = func(hide bool) {
		if hide {
			minimized.Store(true)
		}
	}
	v, err := s.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	a := waitPhase(t, s, "approval")
	if s.Control(v.ID, "allow", a.Revision, "wrong") == nil || s.Control(v.ID, "allow", a.Revision-1, a.Approval) == nil {
		t.Fatal("accepted stale decision")
	}
	if err = s.Control(v.ID, "deny", a.Revision, a.Approval); err != nil {
		t.Fatal(err)
	}
	waitPhase(t, s, "Failed")
	if minimized.Load() {
		t.Fatal("Chat was minimized before the user allowed the task")
	}
	if d.reads != 0 || len(d.actions) > 0 {
		t.Fatal("read or acted without approval")
	}
}
func TestExcluded(t *testing.T) {
	s, _, r := liveSetup(t)
	for _, r.Prompt = range []string{"", "   ", "mật khẩu của tôi", "abc\x00def", "API key", "security code"} {
		if _, e := s.Start(r); e == nil {
			t.Fatal("unexpected admission", r.Prompt)
		}
	}
	r.Explicit = false
	r.Prompt = "Mở TextEdit"
	if _, e := s.Start(r); e == nil {
		t.Fatal("implicit grant")
	}
}
func TestStopBeforeLaunch(t *testing.T) {
	s, f, r := liveSetup(t)
	v, e := s.Start(r)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Control(v.ID, "stop", 0, ""); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Cancelled")
	if len(f.actions) != 0 {
		t.Fatal("issued input after Stop")
	}
}
