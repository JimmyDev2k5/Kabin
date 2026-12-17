package control

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"kabin/internal/store"
	"os"
	"path/filepath"
	"sync"
)

func Lock(db string) (*os.File, error) {
	dir := filepath.Dir(db)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "control.lock")
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || lock(f) != nil {
		f.Close()
		return nil, ErrBusy
	}
	return f, nil
}

var ErrBusy = errors.New("Kabin đang bận hoặc chưa xác nhận thao tác trước đã dừng")

type Ticket struct{ Owner, Actor, Worker, Page, ID, Boot, MAC string }
type Gate struct {
	mu            sync.Mutex
	db            *store.SQLiteStore
	owner, record string
	key           []byte
	pending       Ticket
}

func (g *Gate) sign(t Ticket) string {
	t.MAC = ""
	b, _ := json.Marshal(t)
	m := hmac.New(sha256.New, g.key)
	m.Write([]byte("kabin.effect.v2"))
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}
func Open(db *store.SQLiteStore, dir string) *Gate {
	raw, e := db.Setting(context.Background(), "control.pending")
	if e != nil {
		return &Gate{db: db, record: "blocked"}
	}
	return New(db, secret(dir, raw == ""))
}
func New(db *store.SQLiteStore, key []byte) *Gate {
	g := &Gate{db: db}
	raw, e := db.Setting(context.Background(), "control.pending")
	if e != nil {
		g.record = "blocked"
		return g
	}
	g.key = key
	if raw != "" {
		g.record = raw
		var t Ticket
		if len(g.key) == 32 && json.Unmarshal([]byte(raw), &t) == nil && t.ID != "" && hmac.Equal([]byte(t.MAC), []byte(g.sign(t))) {
			g.pending = t
			if restarted(t.Boot) {
				_ = g.Complete(t)
			}
		}
	}
	return g
}
func (g *Gate) Pending() Ticket { g.mu.Lock(); defer g.mu.Unlock(); return g.pending }
func (g *Gate) Ready() bool     { g.mu.Lock(); defer g.mu.Unlock(); return g.record == "" }
func (g *Gate) Reserve(id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if id == "" || g.owner != "" || g.record != "" {
		return ErrBusy
	}
	g.owner = id
	return nil
}
func (g *Gate) Release(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.owner == id {
		g.owner = ""
	}
}
func (g *Gate) Begin(ctx context.Context, t Ticket) (Ticket, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if t.Owner == "" || g.owner != t.Owner || g.record != "" {
		return Ticket{}, ErrBusy
	}
	if e := ctx.Err(); e != nil {
		return Ticket{}, e
	}
	t.ID = rand.Text()
	t.Boot = boot()
	if len(g.key) == 32 {
		t.MAC = g.sign(t)
	}
	b, _ := json.Marshal(t)
	g.record = string(b)
	if e := g.db.Effect(ctx, t.Owner, "", g.record); e != nil {
		raw, err := g.db.Setting(context.Background(), "control.pending")
		if err == nil && raw == "" {
			g.record = ""
		}
		return Ticket{}, e
	}
	g.pending = t
	return t, nil
}
func (g *Gate) Complete(t Ticket) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if t.ID == "" || g.pending != t {
		return ErrBusy
	}
	if e := g.db.Effect(context.Background(), t.Owner, g.record, ""); e != nil {
		return e
	}
	g.pending = Ticket{}
	g.record = ""
	return nil
}
