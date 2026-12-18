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

func TestDOMFieldGrants(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	g := control.New(db, make([]byte, 32))
	if err = g.Reserve("run"); err != nil {
		t.Fatal(err)
	}
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	peer := newBridgePeer(client, packet{Worker: "instance"}, g, nil)
	d := &Desktop{peer: peer, gate: g, ctx: context.Background()}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	const site = "https://example.org/"
	for _, verb := range []string{"inspect", "focus", "list"} {
		if _, err := d.DOMField(ctx, "run", "page", site, verb, "", "premature"); err == nil {
			t.Error(verb)
		}
	}
	go func() {
		for _, name := range []string{"mixed_bind", "mixed_install", "mixed_dom_inspect", "mixed_dom_focus", "mixed_dom_fill"} {
			m, err := readPacket(server)
			if err != nil {
				return
			}
			label, text := "", ""
			if name == "mixed_dom_inspect" {
				label = "Chủ đề"
			}
			if name == "mixed_dom_fill" {
				text = "Dự án"
			}
			if m.Command != name || m.URL != site || m.Binding != "page" || m.Grant == "" || m.Label != label || m.Prompt != text {
				t.Errorf("unexpected DOM packet for %s", name)
			}
			m.Status, m.Settled = "ready", true
			if writeJSON(server, m) != nil {
				return
			}
		}
	}()
	for _, op := range []struct{ verb, label, value string }{
		{"inspect", "Chủ đề", ""}, {"focus", "", ""}, {"fill", "", "Dự án"},
	} {
		if _, err = d.DOMField(ctx, "run", "page", site, op.verb, op.label, op.value); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInteractivePageConsumesObservation(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	g := control.New(db, make([]byte, 32))
	if e = g.Reserve("ui"); e != nil {
		t.Fatal(e)
	}
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	peer := newBridgePeer(client, packet{Worker: "instance"}, g, nil)
	desktop := &Desktop{peer: peer, gate: g, ctx: context.Background()}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go func() {
		var binding, revision string
		for _, verb := range []string{"bind", "observe", "click", "observe", "fill"} {
			m, err := readPacket(server)
			if err != nil {
				return
			}
			if m.Command != "mixed_ui_"+verb || m.URL != "" || m.Grant == "" || m.Binding == "" || binding != "" && binding != m.Binding || verb != "fill" && m.Prompt != "" {
				t.Error("incorrect scope", verb)
			}
			binding = m.Binding
			m.Status, m.Settled = "ready", true
			switch verb {
			case "bind":
				m.Message = "https://example.org"
			case "observe":
				if m.Challenge == "" || revision == m.Challenge {
					t.Error("reused revision")
				}
				if revision == "" {
					m.Message = `[{"role":"button","label":"New","action":"click"}]`
				} else {
					m.Message = `[{"role":"textbox","label":"Title","state":"empty","action":"fill"}]`
				}
				revision = m.Challenge
			case "click", "fill":
				if revision != m.Challenge || m.Label != "0" || verb == "fill" && m.Prompt != "Xin chào" {
					t.Error("wrong capability", verb)
				}
			}
			if writeJSON(server, m) != nil {
				return
			}
		}
	}()
	p, origin, e := desktop.BindPage(ctx, "ui")
	if e != nil || origin != "https://example.org" {
		t.Fatal(e, origin)
	}
	defer p.Close()
	for _, a := range []struct{ kind, value string }{{"click", ""}, {"fill", "Xin chào"}} {
		controls, err := p.Observe(ctx)
		if err != nil || len(controls) != 1 || controls[0].Action != a.kind {
			t.Fatal(controls, err)
		}
		if err = p.Apply(ctx, 0, a.kind, a.value); err != nil {
			t.Fatal(err)
		}
		if err = p.Apply(ctx, 0, a.kind, a.value); err == nil {
			t.Fatal("replayed action")
		}
	}
}
