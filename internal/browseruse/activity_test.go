package browseruse

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"kabin/internal/store"
)

func TestBrowserToolChatProgress(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	d := Desktop{db: db}
	turn, err := db.StartBrowserChat(ctx, "", "task", "example.org", "Read the page", "agy")
	if err != nil {
		t.Fatal(err)
	}
	reply := func() store.ChatReply {
		t.Helper()
		page, err := db.ChatHistory(ctx, turn.ConversationID, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		return page.Turns[0].Replies[0]
	}
	_, err = d.browserTool(ctx, turn.RunID, "observe", func() (packet, error) {
		r := reply()
		if len(r.Tools) != 1 || r.Tools[0].Kind != "browser.observe" || r.Tools[0].Status != "in_progress" {
			t.Fatalf("missing live call: %+v", r)
		}
		return packet{Status: "ready", Image: "private image", Message: "private content"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.browserTool(ctx, turn.RunID, "click", func() (packet, error) {
		return packet{Status: "retry", Label: "private label"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.FinishBrowserChat(ctx, turn.RunID, "Done", "Result"); err != nil {
		t.Fatal(err)
	}
	r := reply()
	data, _ := json.Marshal(r)
	if len(r.Tools) != 2 || r.Tools[0].Status != "completed" || r.Tools[1].Status != "failed" ||
		r.Text != "Result" || strings.Contains(string(data), "private") {
		t.Fatalf("unexpected history: %s", data)
	}
}
