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
		`{"sessionUpdate":"agent_message_chunk","content":{"text":"Checking "}}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"text":"the entry point."}}`,
		`{"sessionUpdate":"plan","entries":[{"content":"Read the entry point","status":"in_progress"}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"a","title":"Read app.go","status":"pending","kind":"read","rawOutput":{"text":"sealed tool output"}}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"a","status":"completed","content":[{"type":"content","content":{"type":"text","text":"sealed tool output"}}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"b","title":"List files","kind":"execute","status":"in_progress"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"b","status":"failed","content":[{"type":"content","content":{"type":"text","text":"user denied permission: sealed tool output"}}]}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Public answer"}}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"a","status":"completed"}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"text":"."}}`,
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
	if !r.Thought || r.Text != "Public answer." || r.LastMessageID != id || page.Turns[0].StartedAt == 0 {
		t.Fatalf("unexpected reply projection: %+v", r)
	}
	if len(r.Tools) != 2 || r.Tools[0].Status != "completed" || r.Tools[0].Title != "Read app.go" ||
		r.Tools[0].Note != "Checking the entry point." || r.Tools[1].Note != "" ||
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

func TestPerTurnAgentConfigAndBrowserAttachments(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "kabin.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	project := ProjectRecord{ID: "proj", Name: "Kabin", RepoDir: t.TempDir()}
	if err := db.UpsertProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	conv := &ConversationRecord{
		ID: "conv-switch", ProjectID: project.ID, Title: "Switch", Mode: "single",
		CLIIDsJSON: `["codex"]`, Status: "active",
	}
	run1 := RunRecord{ID: "run-1", ConversationID: conv.ID, RepoDir: project.RepoDir, Status: "Done"}
	sess1 := AgentSessionRecord{
		ID: "run-1-codex-1", RunID: run1.ID, CLIID: "codex",
		AgentProfileID: "prof-a", Model: "gpt-5", Effort: "medium",
		WorktreePath: "/wt/primary", BranchName: "kabin/conv-switch/primary", Status: "Done", Prompt: "turn 1",
	}
	if err := db.CreateChatTurn(ctx, conv, run1, []AgentSessionRecord{sess1}); err != nil {
		t.Fatal(err)
	}

	run2 := RunRecord{ID: "run-2", ConversationID: conv.ID, RepoDir: project.RepoDir, Status: "Done"}
	sess2 := AgentSessionRecord{
		ID: "run-2-claude-1", RunID: run2.ID, CLIID: "claude",
		AgentProfileID: "prof-b", Model: "claude-sonnet", Effort: "high",
		WorktreePath: "/wt/primary", BranchName: "kabin/conv-switch/primary", Status: "Done", Prompt: "turn 2",
	}
	if err := db.CreateChatTurn(ctx, nil, run2, []AgentSessionRecord{sess2}); err != nil {
		t.Fatal(err)
	}

	latest, err := db.LatestConversationAgents(ctx, conv.ID)
	if err != nil || len(latest) != 1 {
		t.Fatalf("LatestConversationAgents: %+v, %v", latest, err)
	}
	if latest[0].CLIID != "claude" || latest[0].AgentProfileID != "prof-b" || latest[0].Model != "claude-sonnet" || latest[0].Effort != "high" {
		t.Fatalf("unexpected latest agent config: %+v", latest[0])
	}

	if err := db.AddBrowserChatAttachment(ctx, run2.ID, "/tmp/shot1.jpg", "https://example.com"); err != nil {
		t.Fatal(err)
	}
	attachments, err := db.ListBrowserChatAttachments(ctx, run2.ID)
	if err != nil || len(attachments) != 1 || attachments[0].Path != "/tmp/shot1.jpg" || attachments[0].SourceURL != "https://example.com" {
		t.Fatalf("ListBrowserChatAttachments: %+v, %v", attachments, err)
	}
}

func TestGeneralChatNullProjectDeleteAndDefaultACP(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "kabin.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Default ACP roundtrip
	if cfg, err := db.GetDefaultACP(ctx); err != nil || cfg != nil {
		t.Fatalf("expected nil default ACP initially, got %+v, %v", cfg, err)
	}
	want := DefaultACPConfig{CLIID: "codex", Model: "gpt-5", Effort: "high"}
	if err := db.SetDefaultACP(ctx, want); err != nil {
		t.Fatal(err)
	}
	if got, err := db.GetDefaultACP(ctx); err != nil || got == nil || *got != want {
		t.Fatalf("GetDefaultACP = %+v, %v; want %+v", got, err, want)
	}

	// General Chat with empty ProjectID (NULL in SQLite)
	conv := &ConversationRecord{
		ID: "conv-general", ProjectID: "", Title: "General", Mode: "single",
		CLIIDsJSON: `["codex"]`, CapabilityPreset: "ask_all", Status: "active",
	}
	run := RunRecord{ID: "run-gen-1", ConversationID: conv.ID, RepoDir: "", Status: "Done"}
	sess := AgentSessionRecord{ID: "run-gen-1-codex-1", RunID: run.ID, CLIID: "codex", Status: "Done", Prompt: "hi"}
	if err := db.CreateChatTurn(ctx, conv, run, []AgentSessionRecord{sess}); err != nil {
		t.Fatal(err)
	}
	if err := db.AddBrowserChatAttachment(ctx, run.ID, "/tmp/shot-del.jpg", "https://example.com"); err != nil {
		t.Fatal(err)
	}
	list, err := db.ListConversations(ctx, "")
	if err != nil || len(list) != 1 || list[0].ProjectID != "" {
		t.Fatalf("ListConversations = %+v, %v", list, err)
	}

	// DeleteConversation returns screenshot paths and cleans child rows without FK error
	paths, err := db.DeleteConversation(ctx, conv.ID)
	if err != nil || len(paths) != 1 || paths[0] != "/tmp/shot-del.jpg" {
		t.Fatalf("DeleteConversation = %v, %v", paths, err)
	}
	if list, err := db.ListConversations(ctx, ""); err != nil || len(list) != 0 {
		t.Fatalf("expected 0 conversations after delete, got %+v, %v", list, err)
	}

	// ClearAllChats
	if err := db.CreateChatTurn(ctx, conv, run, []AgentSessionRecord{sess}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ClearAllChats(ctx); err != nil {
		t.Fatal(err)
	}
	if list, err := db.ListConversations(ctx, ""); err != nil || len(list) != 0 {
		t.Fatalf("expected 0 conversations after ClearAllChats, got %+v, %v", list, err)
	}
}
