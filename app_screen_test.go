package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestScreenSuggestionsFilter(t *testing.T) {
	got := parseSuggestions("Here:\n[\"  Tóm tắt  \",\"\",\"Tóm tắt\",\"Dịch\",\"Tạo bảng\",\"More\"]")
	if !reflect.DeepEqual(got, []string{"Tóm tắt", "Dịch", "Tạo bảng"}) {
		t.Fatal(got)
	}
	if parseSuggestions("not an array") != nil {
		t.Fatal("invalid suggestions")
	}
}

func TestCancelOnlyMatchingScreenRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := NewApp()
	a.suggestions = &suggestionJob{"current", cancel}
	a.CancelScreenSuggestions("previous")
	if ctx.Err() != nil {
		t.Fatal("stale cancellation stopped current suggestions")
	}
	a.CancelScreenSuggestions("current")
	if ctx.Err() == nil || a.suggestions != nil {
		t.Fatal("suggestion request still active")
	}
}

func TestShortcutOnlyPresentsAfterSelectionOrIssue(t *testing.T) {
	for _, tc := range []struct {
		name string
		used int64
		png  string
		err  error
		want string
	}{
		{"release", 10, "crop", nil, "select show:crop:"},
		{"escape", 10, "", nil, "select"},
		{"full", 100, "", nil, "show::full"},
		{"denied", 0, "", errors.New("permission"), "select show::permission"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			captureShortcut(100, func() (int64, error) { return tc.used, nil }, func() (string, error) {
				calls = append(calls, "select")
				return tc.png, tc.err
			}, func(png, issue string) { calls = append(calls, "show:"+png+":"+issue) })
			if got := strings.Join(calls, " "); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
