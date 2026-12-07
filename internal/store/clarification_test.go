package store

import (
	"context"
	"encoding/json"
	"testing"
)

func TestChatHistoryProjectsCompletedClarification(t *testing.T) {
	ctx := context.Background()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.UpsertProject(ctx, ProjectRecord{ID: "project", RepoDir: "/tmp/project", Name: "Test"}); err != nil {
		t.Fatal(err)
	}
	conversation := &ConversationRecord{ID: "chat", ProjectID: "project"}
	run := RunRecord{ID: "turn", ConversationID: conversation.ID, Status: "WaitingWorkers"}
	const agentSession = "turn-codex-1"
	if err := db.CreateChatTurn(ctx, conversation, run, []AgentSessionRecord{{ID: agentSession, Status: "Coding"}}); err != nil {
		t.Fatal(err)
	}
	for _, chunk := range []string{
		ClarificationFence + "\r\n",
		`{"question":"Bạn muốn sửa phần nào?", "options":[{"label":"Thanh bên","description":"token=example-value"},{"label":"Ô soạn tin"}]}`,
		"\r\n```",
	} {
		payload, err := json.Marshal(map[string]any{
			"sessionUpdate": "agent_message_chunk", "content": map[string]string{"text": chunk},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.AppendAuditEvent(ctx, AuditEvent{RunID: run.ID, AgentID: "codex-1", Kind: "acp_update", PayloadJSON: string(payload)}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := db.ChatHistory(ctx, conversation.ID, 0, 1)
	if err != nil || len(page.Turns) != 1 || len(page.Turns[0].Replies) != 1 || page.Turns[0].Replies[0].Clarification != nil {
		t.Fatalf("clarification exposed before the agent finished: %+v (%v)", page, err)
	}
	if err := db.UpdateAgentStatus(ctx, agentSession, "Done"); err != nil {
		t.Fatal(err)
	}
	page, err = db.ChatHistory(ctx, conversation.ID, 0, 1)
	if err != nil || len(page.Turns) != 1 || len(page.Turns[0].Replies) != 1 {
		t.Fatalf("chat page %+v (%v)", page, err)
	}
	question := page.Turns[0].Replies[0].Clarification
	if question == nil || question.Question != "Bạn muốn sửa phần nào?" || len(question.Options) != 2 ||
		question.Options[0].Label != "Thanh bên" || question.Options[0].Description != "[REDACTED]" {
		t.Fatalf("unexpected clarification %+v", question)
	}
}

func TestParseClarificationRejectsEmbeddedAndDuplicateOptions(t *testing.T) {
	valid := ClarificationFence + "\n{\"question\":\"Which one?\",\"options\":[{\"label\":\"A\"},{\"label\":\"B\"}]}\n```"
	duplicate := ClarificationFence + "\n{\"question\":\"Which one?\",\"options\":[{\"label\":\"A\"},{\"label\":\" a \"}]}\n```"
	for _, text := range []string{"Example:\n" + valid, duplicate, ClarificationFence + "\n{}\n```", valid + "\nMore text"} {
		if question := parseClarification(text); question != nil {
			t.Fatalf("unexpected clarification %+v for %q", question, text)
		}
	}
}
