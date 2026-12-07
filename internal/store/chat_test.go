package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatHistoryProjectsPublicActivityAndMessageCursor(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.UpsertProject(ctx, ProjectRecord{ID: "project", RepoDir: "/tmp/project", Name: "Test"}); err != nil {
		t.Fatal(err)
	}
	conversation := &ConversationRecord{ID: "chat", ProjectID: "project", Title: "Prompt", Mode: "single", CLIIDsJSON: `["agy"]`, CapabilityPreset: "ask_all", Status: "active"}
	run := RunRecord{ID: "turn", ConversationID: conversation.ID, RepoDir: "/tmp/project", BaseRef: "HEAD", Status: "WaitingWorkers",
		AttachmentNames: []string{"sample.txt"}, CapabilityPreset: "worktree_edits"}
	agent := AgentSessionRecord{ID: "turn-agy-1", CLIID: "agy", Status: "Coding", Prompt: "Prompt"}
	if err := db.CreateChatTurn(ctx, conversation, run, []AgentSessionRecord{agent}); err != nil {
		t.Fatal(err)
	}
	var id int64
	for _, update := range []string{
		`{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"sealed thinking"}}`,
		`{"sessionUpdate":"plan","entries":[{"content":"Read the entry point","status":"in_progress"}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"a","title":"Read app.go","status":"pending","kind":"read","rawOutput":{"text":"sealed tool output"}}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"a","status":"completed","content":[{"type":"content","content":{"type":"text","text":"sealed tool output"}}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"b","title":"List files","kind":"execute","status":"in_progress"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"b","status":"failed","content":[{"type":"content","content":{"type":"text","text":"user denied permission: sealed tool output"}}]}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Public answer"}}`,
	} {
		id, err = db.AppendAuditEvent(ctx, AuditEvent{RunID: run.ID, AgentID: "agy-1", Kind: "acp_update", PayloadJSON: update})
		if err != nil {
			t.Fatal(err)
		}
	}
	page, err := db.ChatHistory(ctx, conversation.ID, 0, 10)
	if err != nil || len(page.Turns) != 1 || len(page.Turns[0].Replies) != 1 {
		t.Fatalf("chat history %v %v", page, err)
	}
	r := page.Turns[0].Replies[0]
	if names := page.Turns[0].Attachments; len(names) != 1 || names[0] != "sample.txt" {
		t.Fatalf("unexpected attachment names: %v", names)
	}
	if page.Turns[0].HasAttachmentPreviews {
		t.Fatal("a name-only attachment should not advertise a preview")
	}
	saved, err := db.GetConversation(ctx, conversation.ID)
	if err != nil || saved.CapabilityPreset != "worktree_edits" {
		t.Fatalf("permission preset was not saved: %+v %v", saved, err)
	}
	if !r.Thought || r.Text != "Public answer" || r.LastMessageID != id || page.Turns[0].StartedAt == 0 {
		t.Fatalf("unexpected reply projection: %+v", r)
	}
	if len(r.Tools) != 2 || r.Tools[0].Status != "completed" || r.Tools[0].Title != "Read app.go" ||
		r.Tools[1].Status != "failed" || r.Tools[1].Reason != "permission_denied" ||
		len(r.Plan) != 1 || r.Plan[0].Text != "Read the entry point" {
		t.Fatalf("unexpected activity: %+v", r)
	}
	serialized, _ := json.Marshal(page)
	if strings.Contains(string(serialized), "sealed") {
		t.Fatal("chat returned thought text or raw tool output")
	}
}

func TestChatAttachmentPreviewsSurviveReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "chat.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	project := ProjectRecord{ID: "project", RepoDir: "/tmp/project", Name: "Test"}
	if err := db.UpsertProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	conversation := &ConversationRecord{ID: "chat", ProjectID: project.ID, Title: "Previews"}
	run := RunRecord{ID: "turn", ConversationID: conversation.ID, RepoDir: project.RepoDir, Status: "Done",
		AttachmentNames: []string{"notes.txt", "image.png"},
		AttachmentPreviews: []AttachmentPreview{
			{Name: "notes.txt", Text: "Line 1\npassword=example-value"},
			{Name: "image.png", MimeType: "image/png", Data: "aW1hZ2U="},
		},
	}
	if err := db.CreateChatTurn(ctx, conversation, run, []AgentSessionRecord{{ID: "turn-agent"}}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	page, err := db.ChatHistory(ctx, conversation.ID, 0, 1)
	if err != nil || len(page.Turns) != 1 || !page.Turns[0].HasAttachmentPreviews {
		t.Fatalf("saved preview availability: %+v, %v", page, err)
	}
	serialized, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "aW1hZ2U=") || strings.Contains(string(serialized), "Line 1") {
		t.Fatal("attachment contents should be loaded separately from chat history")
	}
	previews, err := db.GetAttachmentPreviews(ctx, run.ID)
	if err != nil || len(previews) != 2 || previews[0].Text != "Line 1\n[REDACTED]" || previews[1] != run.AttachmentPreviews[1] {
		t.Fatalf("saved preview contents: %+v, %v", previews, err)
	}
}
