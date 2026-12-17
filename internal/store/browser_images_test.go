package store

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
)

func TestBrowserImageAppearsOnceInChatHistory(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "kabin.db")
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	importer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { importer.Close() })
	key := "11111111-2222-3333-4444-555555555555"
	image := GeneratedFilePreview{
		GeneratedFileCard: GeneratedFileCard{Name: "ảnh tải về.png", MimeType: "image/png", Size: 4},
		Data:              []byte{0, 1, 2, 3},
	}
	turnID, err := importer.StartBrowserChat(ctx, "", key, "gemini.google.com", "Tạo ảnh", "codex")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := importer.ImportBrowserImage(ctx, turnID.RunID, turnID.ConversationID, 37, "gemini.google.com", "Tạo ảnh", "codex", image); err != nil {
			t.Fatal(err)
		}
	}
	if err := importer.FinishBrowserChat(ctx, turnID.RunID, "Done", ""); err != nil {
		t.Fatal(err)
	}
	if err := importer.ImportBrowserImage(ctx, "", key, 37, "", "", "", image); err == nil {
		t.Fatal("unowned import")
	}
	update, err := reader.LatestBrowserChatUpdate(ctx)
	if err != nil || update == nil || update.ConversationID != "chat-"+key {
		t.Fatalf("browser update = %+v, %v", update, err)
	}
	history, err := reader.ChatHistory(ctx, update.ConversationID, 0, 10)
	if err != nil || len(history.Turns) != 1 {
		t.Fatalf("history = %+v, %v", history, err)
	}
	turn := history.Turns[0]
	if turn.Status != "Done" || turn.Prompt != "Tạo ảnh" || len(turn.Replies) != 1 || len(turn.Replies[0].Files) != 1 {
		t.Fatalf("unexpected Chat turn: %+v", turn)
	}
	reply := turn.Replies[0]
	file, err := reader.GetGeneratedFilePreview(ctx, turn.RunID, reply.AgentID, reply.Files[0].ID)
	if err != nil || file.Name != image.Name || file.MimeType != image.MimeType || !bytes.Equal(file.Data, image.Data) {
		t.Fatalf("preview = %+v, %v", file, err)
	}
}
