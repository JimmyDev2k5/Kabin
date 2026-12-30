package store

import (
	"path/filepath"
	"testing"
)

func TestSessionLabels(t *testing.T) {
	ctx := t.Context()
	db, err := Open(filepath.Join(t.TempDir(), "titles.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const question = "đây là gì?"
	const id = "conv-screen-music"
	conv := &ConversationRecord{ID: id, Title: question, Mode: "single", Status: "active"}
	if err = db.CreateChatTurn(ctx, conv, RunRecord{ID: "song", ConversationID: id, Status: "Done"}, []AgentSessionRecord{{ID: "song-test", Prompt: question}}); err != nil {
		t.Fatal(err)
	}
	_, err = db.AppendAuditEvent(ctx, AuditEvent{RunID: "song", AgentID: "test", Kind: "acp_update", PayloadJSON: `{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Đây là ảnh chụp màn hình **danh sách phát** của bài hát “Vườn Hoa Con Cá” trên YouTube."}}`})
	if err != nil {
		t.Fatal(err)
	}
	old, err := db.StartBrowserChat(ctx, "", "old", "www.youtube.com", "Tìm nhạc thư giãn", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.RenameConversation(ctx, old.ConversationID, "www.youtube.com"); err != nil {
		t.Fatal(err)
	}
	fresh, err := db.StartBrowserChat(ctx, "", "fresh", "go.dev", "Mở Google Chrome, tìm hướng dẫn cài Go", "test")
	if err != nil {
		t.Fatal(err)
	}
	list, err := db.ListConversations(ctx, "")
	if err != nil || len(list) != 3 {
		t.Fatal(list, err)
	}
	if err = db.SessionLabels(ctx, list); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{id: "Vườn Hoa Con Cá", old.ConversationID: "Tìm nhạc thư giãn · youtube.com", fresh.ConversationID: "tìm hướng dẫn cài Go · go.dev"}
	for _, c := range list {
		if c.Title != want[c.ID] {
			t.Errorf("got %q, want %q", c.Title, want[c.ID])
		}
	}
	if err = db.RenameConversation(ctx, id, "Nhạc của tôi"); err != nil {
		t.Fatal(err)
	}
	if db.SetScreenTitle(ctx, id, question, "Một tên khác") {
		t.Fatal("manual rename overwritten")
	}
}
