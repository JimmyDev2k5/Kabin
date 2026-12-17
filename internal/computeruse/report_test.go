package computeruse

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type qaFixture struct {
	*fakeDevice
	id    string
	verbs []string
	lose  bool
}

func (f *qaFixture) Inspect() (string, error) { return "KB-01 KB-02 KB-03", nil }
func (f *qaFixture) QA(ctx context.Context, run, id, site, verb string) (string, error) {
	if id == "" || f.id != "" && f.id != id {
		return "", errors.New("document changed")
	}
	f.id = id
	f.verbs = append(f.verbs, verb)
	if verb == "send" {
		if f.lose {
			return "", errors.New("lost reply")
		}
		return "accepted", nil
	}
	return reportBody, nil
}
func TestQAApproval(t *testing.T) {
	for _, mode := range []string{"deny", "allow", "lost", "edit"} {
		t.Run(mode, func(t *testing.T) {
			s, d, r := setup(t)
			f := &qaFixture{fakeDevice: d, lose: mode == "lost"}
			s.Web = f
			r.Prompt = "Báo cáo QA http://127.0.0.1:43210/ lưu qa.txt"
			if _, e := s.Start(r); e != nil {
				t.Fatal(e)
			}
			v := waitPhase(t, s, "approval")
			path := filepath.Join(s.Directory, "qa.txt")
			data, e := os.ReadFile(path)
			if e != nil || string(data) != reportBody || !strings.Contains(v.Preview, reportBody) || strings.Join(f.verbs, ",") != "read,draft" {
				t.Fatal("missing preview or early send", e)
			}
			if mode == "edit" {
				if e = os.WriteFile(path, []byte("manual edit"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			decision := "allow"
			if mode == "deny" {
				decision = "deny"
			}
			if e = s.Control(v.ID, decision, v.Revision, v.Approval); e != nil {
				t.Fatal(e)
			}
			phase := "Failed"
			if mode == "allow" {
				phase = "Done"
			}
			result := waitPhase(t, s, phase)
			if mode == "lost" && !strings.Contains(result.Message, "Chưa xác minh") {
				t.Fatal("missing uncertainty")
			}
			expected := "read,draft"
			if mode == "allow" || mode == "lost" {
				expected += ",send"
			}
			if strings.Join(f.verbs, ",") != expected {
				t.Fatal(f.verbs)
			}
		})
	}
}
func TestQALookup(t *testing.T) {
	s, d, r := setup(t)
	f := &qaFixture{fakeDevice: d}
	s.Web = f
	s.Device = f
	r.Prompt = "Tra mã QA http://127.0.0.1:43210/ lưu ma.txt"
	if _, e := s.Start(r); e != nil {
		t.Fatal(e)
	}
	v := waitPhase(t, s, "paused")
	if len(f.verbs) != 0 {
		t.Fatal("early browser action")
	}
	if e := s.Control(v.ID, "resume", v.Revision, ""); e != nil {
		t.Fatal(e)
	}
	waitPhase(t, s, "Done")
	if len(f.verbs) != 1 || f.verbs[0] != "read" {
		t.Fatal(f.verbs)
	}
}
func TestQARejectUnknownOrigin(t *testing.T) {
	for _, site := range []string{"https://example.org/", "http://127.0.0.1:5000/?foo", "http://127.0.0.1:99999/", "http://localhost:5000/", "http://127.0.0.1:5000/path"} {
		if _, e := parseReport("Báo cáo QA " + site + " lưu qa.txt"); e == nil {
			t.Fatal(site)
		}
	}
}
