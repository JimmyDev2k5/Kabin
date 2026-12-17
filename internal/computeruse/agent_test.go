package computeruse

import (
	"context"
	"errors"
	"kabin/internal/computeruse/native"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type testRecipient struct {
	mu      sync.Mutex
	events  []native.Segment
	receipt func(native.Segment, *native.Receipt)
}

func (p *testRecipient) Close()                          {}
func (p *testRecipient) open() (native.Recipient, error) { return p, nil }
func (p *testRecipient) Deliver(_ context.Context, seg native.Segment) (native.Receipt, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, seg)
	ack := native.Receipt{Binding: seg.Binding, Released: true, Handled: true, Drained: true}
	if p.receipt != nil {
		p.receipt(seg, &ack)
	}
	return ack, nil
}
func (p *testRecipient) text() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out strings.Builder
	for _, seg := range p.events {
		if seg.Release == "keyUp" {
			out.WriteRune(seg.Character)
		}
	}
	return out.String()
}
func scripted(_ context.Context, _ Request, o Observation) (Proposal, error) {
	a := Proposal{Revision: o.Revision, Kind: o.Allowed[0]}
	if a.Kind == "compose" {
		a.Text = "Bản thử 🎉"
	}
	return a, nil
}
func TestPlannerScopeAndParser(t *testing.T) {
	o := Observation{Revision: "v", Allowed: []string{"count", "compose"}}
	for _, s := range []string{
		`{"revision":"v","kind":"count","kind":"count"}`,
		`{"revision":"v","kind":"count","approval":true}`,
		`{"revision":"v","kind":"count","text":""}`,
		`{"revision":"v","kind":"count"}{}`,
		`{"revision":"other","kind":"count"}`,
		`{"revision":"v","kind":"save"}`,
		`{"revision":"v","kind":"compose","text":null}`,
	} {
		if _, e := decodeProposal(s, o); e == nil {
			t.Error("accepted", s)
		}
	}
	if _, e := decodeProposal(`{"revision":"v","kind":"compose","text":"Xin chào"}`, o); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{"Viết và gửi tin nhắn", "Viết và mở terminal", "Viết và lưu ../a.txt", "Viết và lưu a.txt b.txt", "Viết từ vùng chọn https://name@site", "Viết từ vùng chọn https://site?q=secret"} {
		if _, e := scopeFor(Request{Explicit: true, Prompt: q}, plan{}); e == nil {
			t.Error(q)
		}
	}
}
func TestAgentCrossApp(t *testing.T) {
	s, f, r := setup(t)
	r.Prompt = "Tóm tắt vùng chọn https://example.org/ rồi lưu tin.txt và mở " + native.Editor
	s.Next = scripted
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	b, e := os.ReadFile(filepath.Join(s.Directory, "tin.txt"))
	if e != nil || string(b) != "Bản thử 🎉" || f.calls.Load() != 1 {
		t.Fatal(e, string(b))
	}
}
func TestAgentControlsPad(t *testing.T) {
	s, _, r := setup(t)
	r.Prompt = "Viết bản nháp thử"
	pad := new(testRecipient)
	s.Next = scripted
	s.Recipient = pad.open
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	if pad.text() != "Bản thử 🎉" || !s.Gate.Ready() {
		t.Fatal(pad.text())
	}
}
func TestInputHandoff(t *testing.T) {
	s, _, r := setup(t)
	r.Prompt = "Gõ thử: Chào 🌏"
	pad := new(testRecipient)
	pad.receipt = func(seg native.Segment, ack *native.Receipt) {
		if seg.Release == "keyUp" && seg.Index == 1 {
			_ = s.Control(seg.Ticket.Owner, "pause", 0, "")
		}
	}
	s.Recipient = pad.open
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	v := waitPhase(t, s, "paused")
	time.Sleep(130 * time.Millisecond)
	if pad.text() != "Ch" || !s.Gate.Ready() {
		t.Fatal("continued during takeover")
	}
	if e := s.Control(v.ID, "resume", v.Revision, ""); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	if pad.text() != "Chào 🌏" {
		t.Fatal(pad.text())
	}
	seen := map[string]bool{}
	for _, seg := range pad.events {
		if seg.Nonce == "" || seen[seg.Nonce] {
			t.Fatal("duplicate segment")
		}
		seen[seg.Nonce] = true
	}
}
func TestMissingReleaseBlocksGate(t *testing.T) {
	for _, bad := range []func(*native.Receipt){
		func(r *native.Receipt) { r.Released = false },
		func(r *native.Receipt) { r.Drained = false },
		func(r *native.Receipt) { r.Nonce = "stale" },
		func(r *native.Receipt) { r.Index++ },
	} {
		s, _, r := setup(t)
		r.Prompt = "Gõ thử: Xin chào"
		pad := new(testRecipient)
		pad.receipt = func(seg native.Segment, ack *native.Receipt) { bad(ack) }
		s.Recipient = pad.open
		if _, e := s.Start(r); e != nil {
			t.Fatal(e)
		}
		waitPhase(t, s, "Interrupted")
		if s.Gate.Ready() || pad.text() != "" {
			t.Fatal("missing receiver evidence accepted")
		}
	}
}
func TestPlannerTakeoverInvalidatesSelection(t *testing.T) {
	s, f, r := setup(t)
	r.Prompt = "Tóm tắt vùng chọn " + native.Editor
	arrived := make(chan struct{})
	n := 0
	s.Next = func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		n++
		if n == 2 {
			close(arrived)
			<-ctx.Done()
			return Proposal{Revision: o.Revision, Kind: "compose", Text: "stale"}, nil
		}
		if n == 3 && (o.Selection != "" || len(o.Verified) > 0) {
			return Proposal{}, errors.New("stale selection")
		}
		return scripted(ctx, r, o)
	}
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("planner stalled")
	}
	f.event.Store(native.Takeover)
	v := waitPhase(t, s, "paused")
	if e := s.Control(v.ID, "resume", v.Revision, ""); e != nil {
		t.Fatal(e)
	}
	v = waitPhase(t, s, "Done")
	if v.Message != "Bản thử 🎉" || n != 5 {
		t.Fatal(v, n)
	}
}
