package orchestrator

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"kabin/internal/store"
	"kabin/internal/worktree"
)

type fileGeneratingWorker struct{ png []byte }

func (w fileGeneratingWorker) RunWorker(_ context.Context, _ string, spec WorkerSpec, dir string, cb WorkerCallbacks) error {
	switch spec.Prompt {
	case "first":
		if err := os.Mkdir(filepath.Join(dir, "kết quả"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "kết quả", "cảnh.png"), w.png, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "kết quả", "ghi chú.txt"), []byte("Tiếng Việt"), 0o644); err != nil {
			return err
		}
		cb.OnStream("acp_update", fmt.Sprintf(`{"sessionUpdate":"agent_message_chunk","content":{"type":"image","data":%q}}`,
			base64.StdEncoding.EncodeToString(w.png)))
	case "second":
		cb.OnStream("acp_update", `{"sessionUpdate":"agent_message_chunk","content":{"type":"resource","resource":{"uri":"file:///summary.txt","text":"Next result"}}}`)
	case "failed":
		if err := os.WriteFile(filepath.Join(dir, "partial.txt"), []byte("Unfinished"), 0o644); err != nil {
			return err
		}
		return errors.New("generation failed")
	}
	return nil
}

func TestGeneratedFilesAppearOnTheirChatReply(t *testing.T) {
	ctx := context.Background()
	repo := initTempRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("*.png\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "chat.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.UpsertProject(ctx, store.ProjectRecord{ID: "project", Name: "Project", RepoDir: repo}); err != nil {
		t.Fatal(err)
	}
	worktrees, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	coord := NewCoordinator(st, worktrees, nil, &recordingEmitter{}, fileGeneratingWorker{png: imageBytes.Bytes()})
	t.Cleanup(coord.Close)
	first, err := coord.SendPrompt(ctx, SendPromptReq{ProjectID: "project", RepoDir: repo, CLIIDs: []string{"gemini"}, Prompt: "first"})
	if err != nil {
		t.Fatal(err)
	}
	waitForReply := func(turn SendPromptResult) store.ChatReply {
		t.Helper()
		for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			page, err := st.ChatHistory(ctx, turn.ConversationID, 0, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Turns) > 0 && page.Turns[0].RunID == turn.RunID && page.Turns[0].EndedAt != nil {
				return page.Turns[0].Replies[0]
			}
		}
		t.Fatalf("turn %s did not finish", turn.RunID)
		return store.ChatReply{}
	}
	firstReply := waitForReply(first)
	if firstReply.Status != "Done" || len(firstReply.Files) != 2 || firstReply.Files[0].Name != "kết quả/cảnh.png" || firstReply.Files[1].Name != "kết quả/ghi chú.txt" {
		t.Fatalf("unexpected first reply: %+v", firstReply)
	}
	second, err := coord.SendPrompt(ctx, SendPromptReq{ConversationID: first.ConversationID, Prompt: "second"})
	if err != nil {
		t.Fatal(err)
	}
	secondReply := waitForReply(second)
	if secondReply.Status != "Done" || len(secondReply.Files) != 1 || secondReply.Files[0].Name != "summary.txt" {
		t.Fatalf("unexpected follow-up reply: %+v", secondReply)
	}
	failed, err := coord.SendPrompt(ctx, SendPromptReq{ConversationID: first.ConversationID, Prompt: "failed"})
	if err != nil {
		t.Fatal(err)
	}
	failedReply := waitForReply(failed)
	if failedReply.Status != "Error" || len(failedReply.Files) != 0 {
		t.Fatalf("failed run published file cards: %+v", failedReply)
	}
	if err := coord.CloseConversation(ctx, first.ConversationID); err != nil {
		t.Fatal(err)
	}
	imagePreview, err := st.GetGeneratedFilePreview(ctx, first.RunID, firstReply.AgentID, firstReply.Files[0].ID)
	if err != nil || imagePreview.MimeType != "image/png" || !bytes.Equal(imagePreview.Data, imageBytes.Bytes()) {
		t.Fatalf("saved image preview: %+v (%v)", imagePreview, err)
	}
	textPreview, err := st.GetGeneratedFilePreview(ctx, first.RunID, firstReply.AgentID, firstReply.Files[1].ID)
	if err != nil || textPreview.Text != "Tiếng Việt" {
		t.Fatalf("saved text preview: %+v (%v)", textPreview, err)
	}
}
