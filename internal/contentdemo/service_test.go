package contentdemo

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kabin/internal/store"
)

func TestParallelHandoffsStopAfterTwoRevisions(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "kabin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	initial := make(chan string, 2)
	release := make(chan struct{})
	var written, reviewed int
	demo := New(db, func(ctx context.Context, prompt string) (string, error) {
		switch {
		case strings.Contains(prompt, "Role: Writer"):
			written++
			if written == 1 {
				initial <- "writer"
				select {
				case <-release:
				case <-ctx.Done():
					return "", ctx.Err()
				}
			} else if !strings.Contains(prompt, fmt.Sprintf("Sửa bản %d", written-1)) {
				return "", errors.New("writer did not receive previous findings")
			}
			return fmt.Sprintf(`{"title":"Giới thiệu Kabin","body":"Bản %d"}`, written), nil
		case strings.Contains(prompt, "No draft is available yet"):
			initial <- "auditor"
			select {
			case <-release:
			case <-ctx.Done():
				return "", ctx.Err()
			}
			return "```json\n{\"criteria\":[\"Đúng tính năng\",\"Rõ tiếng Việt\",\"Ngắn gọn\"]}\n```", nil
		case strings.Contains(prompt, "Review the supplied draft"):
			reviewed++
			if !strings.Contains(prompt, fmt.Sprintf(`"version":%d`, reviewed)) ||
				!strings.Contains(prompt, fmt.Sprintf("Bản %d", reviewed)) ||
				!strings.Contains(prompt, "Đúng tính năng") {
				return "", errors.New("audit did not receive the matching draft and checklist")
			}
			return fmt.Sprintf(`{"verdict":"revise","findings":["Sửa bản %d"]}`, reviewed), nil
		}
		return "", errors.New("unexpected prompt")
	})
	defer demo.Close()

	run, err := demo.Start("Giới thiệu Kabin")
	if err != nil || run.Prepare != "running" || run.Rounds[0].Write != "running" {
		t.Fatalf("start: %+v, %v", run, err)
	}
	roles := make(map[string]bool)
	for range 2 {
		select {
		case role := <-initial:
			roles[role] = true
		case <-time.After(3 * time.Second):
			t.Fatal("the initial writer and auditor did not overlap")
		}
	}
	if !roles["writer"] || !roles["auditor"] {
		t.Fatalf("unexpected initial roles: %v", roles)
	}
	if _, err := demo.Start("Giới thiệu Kabin"); err == nil {
		t.Fatal("second run started while the first was active")
	}
	close(release)
	final := waitForDemo(t, demo)
	if final.Status != "needs_review" || written != 3 || reviewed != 3 ||
		final.Rounds[2].Draft == nil || final.Rounds[2].Draft.Body != "Bản 3" {
		t.Fatalf("unexpected revision outcome: %+v, writes=%d reviews=%d", final, written, reviewed)
	}
	reopened := New(db, nil)
	restored, err := reopened.Latest()
	if err != nil || restored.ID != run.ID || restored.Rounds[2].Draft == nil || restored.Rounds[2].Review.Verdict != "revise" {
		t.Fatalf("failed to restore final draft: %+v, %v", restored, err)
	}
}

func TestDemoPassStopsAndMalformedAuditKeepsDraft(t *testing.T) {
	for _, tc := range []struct{ name, reply, status, errorCode string }{
		{"pass", `{"verdict":"pass","findings":[]}`, "approved", ""},
		{"malformed", "could not review", "failed", "invalid_reply"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := store.Open(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			demo := New(db, func(_ context.Context, prompt string) (string, error) {
				switch {
				case strings.Contains(prompt, "Role: Writer"):
					return `{"title":"Giới thiệu Kabin","body":"Không gian làm việc với agent."}`, nil
				case strings.Contains(prompt, "No draft is available yet"):
					return `{"criteria":["Đúng","Rõ","Gọn"]}`, nil
				default:
					return tc.reply, nil
				}
			})
			defer demo.Close()
			if _, err := demo.Start("Giới thiệu Kabin"); err != nil {
				t.Fatal(err)
			}
			final := waitForDemo(t, demo)
			if final.Status != tc.status || final.Error != tc.errorCode ||
				final.Rounds[0].Draft == nil || final.Rounds[1].Write != "" {
				t.Fatalf("unexpected outcome: %+v", final)
			}
		})
	}
}

func waitForDemo(t *testing.T, demo *Service) *Run {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		run, err := demo.Latest()
		if err != nil {
			t.Fatal(err)
		}
		if run != nil && run.Status != "running" {
			return run
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("demo did not finish")
	return nil
}
