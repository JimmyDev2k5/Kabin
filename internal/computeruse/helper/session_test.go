package helper

import (
	"context"
	"errors"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"testing"
	"time"

	"kabin/internal/computeruse/native"
	"kabin/internal/uicontrol"
)

func TestPermissionRequiresHelperCallback(t *testing.T) {
	s := &server{}
	for _, allowed := range []bool{false, true} {
		var reply Response
		if err := s.Call(Request{Op: "permission"}, &reply); err != nil || (reply.Err == "") != allowed {
			t.Fatalf("helper permission callback enabled=%v, response=%q, error=%v", allowed, reply.Err, err)
		}
		s.requestAccess = func() bool { return true }
	}
}

func TestDisconnectedSessionDoesNotReplay(t *testing.T) {
	local, remote := net.Pipe()
	go Serve(remote, nil)
	p := &peer{client: jsonrpc.NewClient(local)}
	defer p.client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := p.call(ctx, Request{Op: "apply"}); !errors.Is(err, native.ErrRevoked) {
		t.Fatalf("apply before open: %v", err)
	}
	remote.Close()
	for op, want := range map[string]error{"front": ErrHelper, "apply": native.ErrUnconfirmed, "activate": native.ErrUnconfirmed} {
		if _, err := p.call(ctx, Request{Op: op}); !errors.Is(err, want) {
			t.Errorf("%s: %v", op, err)
		}
	}
}

type testPanel struct{}

func (testPanel) Event() int                { return 7 }
func (testPanel) Close()                    {}
func (testPanel) Update(native.CursorPhase) {}

type blockingSurface struct{ started chan struct{} }

func (f blockingSurface) Observe(ctx context.Context) ([]uicontrol.Control, error) {
	close(f.started)
	<-ctx.Done()
	return nil, ctx.Err()
}
func (blockingSurface) Apply(context.Context, int, string, string) error { return nil }
func (blockingSurface) Close()                                           {}

func TestSessionInterruption(t *testing.T) {
	for _, disconnect := range []bool{false, true} {
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		f := blockingSurface{make(chan struct{})}
		s := &server{ctx: ctx, jobs: make(chan job), panel: testPanel{}, surfaces: map[uint64]uicontrol.Surface{1: f}}
		r := rpc.NewServer()
		if err := r.RegisterName("Desktop", s); err != nil {
			t.Fatal(err)
		}
		local, remote := net.Pipe()
		go s.worker()
		go r.ServeCodec(jsonrpc.NewServerCodec(sessionConn{remote, stop}))
		p := &peer{client: jsonrpc.NewClient(local)}
		defer p.client.Close()
		work, cancel := context.WithCancel(ctx)
		defer cancel()
		done := make(chan error, 1)
		go func() { _, e := p.call(work, Request{Op: "observe", Handle: 1}); done <- e }()
		select {
		case <-f.started:
		case <-ctx.Done():
			t.Fatal("worker did not start")
		}
		if reply, err := p.call(ctx, Request{Op: "event"}); err != nil || reply.Event != 7 {
			t.Fatal("cannot pause during observation", err)
		}
		if disconnect {
			p.client.Close()
			select {
			case <-ctx.Done():
				if ctx.Err() != context.Canceled {
					t.Fatal("worker survived disconnect")
				}
			case <-time.After(time.Second):
				t.Fatal("worker still active")
			}
			<-done
			continue
		}
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if _, err := p.call(ctx, Request{Op: "release", Handle: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := p.call(ctx, Request{Op: "apply", Handle: 1}); !errors.Is(err, native.ErrChanged) {
			t.Fatalf("released handle: %v", err)
		}
		stop()
	}
}
