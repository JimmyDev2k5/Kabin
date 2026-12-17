package control

import (
	"context"
	"crypto/rand"
	"kabin/internal/store"
	"path/filepath"
	"testing"
)

func TestOwnershipAndRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	f, e := Lock(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if other, e := Lock(path); e == nil {
		other.Close()
		t.Fatal("second publisher")
	}
	db, e := store.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	key := make([]byte, 32)
	rand.Read(key)
	g := New(db, key)
	if g.Reserve("one") != nil || g.Reserve("other") == nil {
		t.Fatal("concurrent reservation")
	}
	ticket, e := g.Begin(context.Background(), Ticket{Owner: "one", Actor: "launch", Worker: "abc"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.ClearAllChats(context.Background()); e != nil {
		t.Fatal(e)
	}
	if New(db, make([]byte, 32)).Ready() {
		t.Fatal("copied database enabled")
	}
	g = New(db, key)
	if g.Ready() || g.Pending() != ticket {
		t.Fatal("lost ticket")
	}
	wrong := ticket
	wrong.ID = rand.Text()
	if g.Complete(wrong) == nil || g.Ready() {
		t.Fatal("stale reply")
	}
	if g.Complete(ticket) != nil || !g.Ready() {
		t.Fatal("failed settlement")
	}
}
