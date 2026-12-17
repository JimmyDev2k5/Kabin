package browseruse

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"
)

type receiver struct {
	mu                 sync.Mutex
	attempts, accepted map[string]int
	uploads, bytes     int64
	hold               chan struct{}
	stop               chan struct{}
	token              string
}

func newReceiver() *receiver {
	return &receiver{attempts: map[string]int{}, accepted: map[string]int{}, stop: make(chan struct{}), token: rand.Text()}
}
func (r *receiver) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if q.Method == "GET" && q.URL.Path == "/" {
		http.ServeFile(w, q, "../../chrome-extension/tests/computer-use.html")
		return
	}
	if q.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	if q.URL.Path == "/upload" {
		n, _ := io.Copy(io.Discard, io.LimitReader(q.Body, 1<<20))
		r.mu.Lock()
		r.uploads++
		r.bytes += n
		r.mu.Unlock()
		return
	}
	if q.URL.Path == "/send" {
		id := q.URL.Query().Get("id")
		if len(id) < 1 || len(id) > 80 {
			http.Error(w, "id", 400)
			return
		}
		r.mu.Lock()
		r.attempts[id]++
		r.accepted[id] = 1
		wait := r.hold
		r.mu.Unlock()
		if wait != nil {
			select {
			case <-wait:
			case <-q.Context().Done():
				return
			}
		}
		fmt.Fprint(w, "accepted")
		return
	}
	if q.Header.Get("Authorization") != "Bearer "+r.token {
		http.Error(w, "denied", 403)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch q.URL.Path {
	case "/hold":
		if r.hold == nil {
			r.hold = make(chan struct{})
		}
	case "/counts":
		json.NewEncoder(w).Encode(map[string]any{"attempts": r.attempts, "accepted": r.accepted, "uploads": r.uploads, "bytes": r.bytes})
	case "/release", "/stop", "/reset":
		if r.hold != nil {
			close(r.hold)
			r.hold = nil
		}
		if q.URL.Path == "/reset" {
			clear(r.attempts)
			clear(r.accepted)
			r.uploads = 0
			r.bytes = 0
		}
		if q.URL.Path == "/stop" {
			select {
			case <-r.stop:
			default:
				close(r.stop)
			}
		}
	default:
		http.NotFound(w, q)
	}
}
func TestComputerUseReceiver(t *testing.T) {
	if os.Getenv("KABIN_COMPUTER_FIXTURE") != "1" {
		t.Skip("opt-in local receiver")
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	r := newReceiver()
	s := http.Server{Handler: r, ReadHeaderTimeout: 3 * time.Second}
	t.Logf("http://%s/ • control token %s", l.Addr(), r.token)
	go func() { <-r.stop; _ = s.Shutdown(context.Background()) }()
	if e = s.Serve(l); e != http.ErrServerClosed {
		t.Fatal(e)
	}
}
