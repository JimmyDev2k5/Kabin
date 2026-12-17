package computeruse

import (
	"context"
	"kabin/internal/store"
	"os"
	"strings"
	"testing"
)

func TestWordPlan(t *testing.T) {
	a, e := OllamaPlan(context.Background(), "Gõ vào Word: Xin chào.")
	if e != nil || len(a) != 1 || a[0].Action != "word_write" {
		t.Fatal(a, e)
	}
	if _, _, e = localPlan(a, store.ComputerPreferences{DisableWord: true}); e == nil {
		t.Fatal("blocked Word")
	}
	if fitWordCount("One two. Three four five. Six.", 3) != "One two. Six." || fitWordCount("No period", 2) != "" {
		t.Fatal("sentence selection")
	}
	if _, e = wordPlan(context.Background(), "Mở Word và viết 1001 từ"); e == nil {
		t.Fatal("length")
	}
}
func TestLongWordText(t *testing.T) {
	text := strings.TrimSpace(strings.Repeat("tương lai ", 500))
	if !validWordText(text) || validWordText(text+" AI") {
		t.Fatal("length limit")
	}
}
func TestWordApproval(t *testing.T) {
	s, f, r := setup(t)
	d := &fakeApps{fakeDevice: f}
	s.Device = d
	s.Next = func(context.Context, Request, Observation) (Proposal, error) { return Proposal{}, ErrHelp }
	s.LocalAI = OllamaPlan
	r.Prompt = "Gõ vào Word: Một ngày mới."
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	v := waitPhase(t, s, "approval")
	if !strings.Contains(v.Preview, "Một ngày mới.") || d.actions.Load() != 0 {
		t.Fatal(v)
	}
	if e := s.Control(v.ID, "allow", v.Revision, v.Approval); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	if d.actions.Load() != 1 {
		t.Fatal("word action count")
	}
}
func TestWordModelLive(t *testing.T) {
	if os.Getenv("KABIN_TEST_MODEL_WORD") != "1" {
		t.Skip()
	}
	a, e := OllamaPlan(context.Background(), "Mở Word và viết 100 từ về một buổi sáng ở Sài Gòn")
	if e != nil || len(a) != 1 || len(strings.Fields(a[0].Value)) != 100 {
		t.Fatal(a, e)
	}
	t.Log(a[0].Value)
}
