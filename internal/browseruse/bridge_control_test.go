package browseruse

import (
	"bytes"
	"context"
	"kabin/internal/control"
	"kabin/internal/store"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLegacyRejected(t *testing.T) {
	for _, typ := range []string{"start", "import_image", "desktop_bridge"} {
		var in, out bytes.Buffer
		if e := writeJSON(&in, request{Type: typ, Prompt: "example"}); e != nil {
			t.Fatal(e)
		}
		if e := Serve(&in, &out); e != nil || !strings.Contains(out.String(), "error") {
			t.Fatal(typ, e)
		}
	}
}
func TestMixedRoundtrip(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	g := control.New(db, make([]byte, 32))
	if e = g.Reserve("run"); e != nil {
		t.Fatal(e)
	}
	client, server := net.Pipe()
	defer server.Close()
	peer := newBridgePeer(client, packet{Worker: "instance"}, g, nil)
	d := &Desktop{peer: peer, gate: g, ctx: context.Background()}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	go func() {
		var binding string
		for _, name := range []string{"mixed_bind", "mixed_install", "mixed_read"} {
			m, e := readPacket(server)
			if e != nil {
				return
			}
			if m.Binding == "" || binding != "" && binding != m.Binding || m.Command != name || m.Grant == "" || m.CaptureImage {
				t.Error("invalid command")
				return
			}
			binding = m.Binding
			m.Status = "ready"
			m.Settled = true
			m.Message = "sample"
			if writeJSON(server, m) != nil {
				return
			}
		}
	}()
	text, e := d.ReadSelection(ctx, "run", "https://example.org")
	if e != nil || text != "sample" || !g.Ready() {
		t.Fatal(e, text)
	}
}
func TestReceiverCountsRetries(t *testing.T) {
	r := newReceiver()
	for range 2 {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/send?id=A", nil))
	}
	if r.attempts["A"] != 2 || r.accepted["A"] != 1 || r.uploads != 0 {
		t.Fatal("failed to count delivery")
	}
}
