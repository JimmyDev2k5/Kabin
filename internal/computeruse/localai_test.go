package computeruse

import (
	"context"
	"kabin/internal/store"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestOllamaLive(t *testing.T) {
	if os.Getenv("KABIN_TEST_OLLAMA") != "1" {
		t.Skip()
	}
	for i, q := range []string{"Bạn giúp mình tính 24 nhân 7, sau đó mở Paint chọn bút chì và mở thư mục Tải xuống nhé.", "Mở máy tính rồi tính 125 + 36 giúp tôi", "Hãy soạn lời chào ngắn cho nhóm dự án trong Notepad", "Mở Paint rồi chọn tẩy giúp tôi"} {
		a, e := OllamaPlan(context.Background(), q)
		t.Log(q, a, e)
		if e != nil {
			t.Fatal(e)
		}
		expected := []string{"calculate,pencil,downloads", "calculate", "write", "eraser"}
		var names []string
		for _, step := range a {
			names = append(names, step.Action)
		}
		if strings.Join(names, ",") != expected[i] {
			t.Error("unexpected actions", a)
		}
		if _, _, err := localPlan(a, store.ComputerPreferences{Editor: true}); err != nil {
			t.Error(err)
		}
	}
}

type fakeApps struct {
	*fakeDevice
	actions atomic.Int32
}

func (f *fakeApps) WindowsAction(ctx context.Context, a, v string) (string, error) {
	f.actions.Add(1)
	return a + " " + v, nil
}

func TestPlanApproval(t *testing.T) {
	for _, decision := range []string{"allow", "deny", "revoke"} {
		t.Run(decision, func(t *testing.T) {
			s, f, r := setup(t)
			device := &fakeApps{fakeDevice: f}
			s.Device = device
			s.LocalAI = func(context.Context, string) ([]localAction, error) {
				return []localAction{{"calculate", "24*7"}, {"pencil", ""}}, nil
			}
			r.Prompt = "Tính 24 nhân 7 rồi chọn bút chì trong Paint"
			if _, err := s.Start(r); err != nil {
				t.Fatal(err)
			}
			v := waitPhase(t, s, "approval")
			if !strings.Contains(v.Preview, "24*7") || !strings.Contains(v.Preview, "bút chì") || device.actions.Load() != 0 {
				t.Fatal(v)
			}
			if s.Control(v.ID, "allow", v.Revision, "stale") == nil {
				t.Fatal("stale approval accepted")
			}
			if decision == "revoke" {
				if err := s.SetPreference("paint", false); err != nil {
					t.Fatal(err)
				}
				waitPhase(t, s, "Cancelled")
			} else {
				if err := s.Control(v.ID, decision, v.Revision, v.Approval); err != nil {
					t.Fatal(err)
				}
				if decision == "allow" {
					waitPhase(t, s, "Done")
					if device.actions.Load() != 2 {
						t.Fatal("missing actions")
					}
					return
				}
				waitPhase(t, s, "Failed")
			}
			if device.actions.Load() != 0 {
				t.Fatal("executed without permission")
			}
		})
	}
}
func TestRejectInvalidPlan(t *testing.T) {
	for _, a := range []localAction{{"calculate", "1/0"}, {"calculate", "1+2;cmd"}, {"paint", "C:/test"}, {"write", "password: 123"}, {"shell", "test"}, {"documents", "../"}, {"unsupported", ""}} {
		if _, _, e := localPlan([]localAction{{"paint", ""}, a}, store.ComputerPreferences{Editor: true}); e == nil {
			t.Error(a)
		}
	}
	if _, _, e := localPlan([]localAction{{"pencil", ""}}, store.ComputerPreferences{DisablePaint: true}); e == nil {
		t.Fatal("disabled paint")
	}
}
