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
	run := RunRecord{ID: "turn", ConversationID: conversation.ID, RepoDir: "/tmp/project", BaseRef: "HEAD", Status: "WaitingWorkers"}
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
