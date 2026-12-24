package store

import (
	"path/filepath"
	"testing"
)

func TestRemoveScreenImage(t *testing.T) {
	ctx := t.Context()
	db, err := Open(filepath.Join(t.TempDir(), "images.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	project := ProjectRecord{ID: "p", RepoDir: "/tmp/example", Name: "Test"}
	if err := db.UpsertProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"conv-screen-test", "conv-screen-other", "conv-normal"} {
		conv := &ConversationRecord{ID: id, ProjectID: project.ID, Title: "Sample"}
		run := RunRecord{ID: "run-" + id, ConversationID: id, RepoDir: project.RepoDir, Status: "WaitingWorkers", AttachmentNames: []string{"Screen.png"}, AttachmentPreviews: []AttachmentPreview{{Name: "Screen.png", MimeType: "image/png", Data: "aW1hZ2U="}}}
		if err := db.CreateChatTurn(ctx, conv, run, []AgentSessionRecord{{ID: "agent-" + id}}); err != nil {
			t.Fatal(err)
		}
		if err := db.RemoveScreenImage(ctx, id); err == nil {
			t.Fatal("active image deleted")
		}
		if err := db.UpdateRunStatus(ctx, run.ID, "ReadyForApply", nil); err != nil {
			t.Fatal(err)
		}
	}
	const id = "conv-screen-test"
	if err := db.RemoveScreenImage(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := db.RemoveScreenImage(ctx, id); err == nil {
		t.Fatal("missing image reported success")
	}
	if err := db.RemoveScreenImage(ctx, "conv-normal"); err == nil {
		t.Fatal("non-screen image reported success")
	}
	if files, err := db.ScreenImages(ctx); err != nil || len(files) != 1 || files[0].ID != "conv-screen-other" {
		t.Fatal(files, err)
	}
	if n, err := db.ScreenUsage(ctx); err != nil || n != 8 {
		t.Fatal(n, err)
	}
	if page, err := db.ChatHistory(ctx, id, 0, 10); err != nil || len(page.Turns) != 1 || page.Turns[0].HasAttachmentPreviews {
		t.Fatal(page, err)
	}
}
