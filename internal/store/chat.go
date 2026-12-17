package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type ChatReply struct {
	AgentID       string                 `json:"agentId"`
	CLIID         string                 `json:"cliId"`
	Status        string                 `json:"status"`
	Text          string                 `json:"text"`
	ErrorStage    string                 `json:"errorStage,omitempty"`
	ErrorReason   string                 `json:"errorReason,omitempty"`
	LastMessageID int64                  `json:"lastMessageId,omitempty"`
	Thought       bool                   `json:"thought,omitempty"`
	Tools         []ChatTool             `json:"tools,omitempty"`
	Plan          []ChatPlanStep         `json:"plan,omitempty"`
	Clarification *ClarificationQuestion `json:"clarification,omitempty"`
	Files         []GeneratedFileCard    `json:"files,omitempty"`
}

type ChatTool struct {
	ID     string `json:"id"`
	Note   string `json:"note,omitempty"`
	Title  string `json:"title,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type ChatPlanStep struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}

type ChatTurn struct {
	RunID                 string      `json:"runId"`
	Status                string      `json:"status"`
	Prompt                string      `json:"prompt"`
	Attachments           []string    `json:"attachments,omitempty"`
	HasAttachmentPreviews bool        `json:"hasAttachmentPreviews,omitempty"`
	Replies               []ChatReply `json:"replies"`
	LegacyUncertain       bool        `json:"legacyUncertain,omitempty"`
	StartedAt             int64       `json:"startedAt"`
	EndedAt               *int64      `json:"endedAt,omitempty"`
}

type ChatPage struct {
	Turns      []ChatTurn `json:"turns"`
	NextBefore int64      `json:"nextBefore"`
}

// AttachmentPreview contains the local preview of a file sent in a chat turn.
type AttachmentPreview struct {
	Name     string `json:"name"`
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Data     string `json:"data,omitempty"`
}

// GetAttachmentPreviews loads file contents separately from the polled chat history.
func (s *SQLiteStore) GetAttachmentPreviews(ctx context.Context, runID string) ([]AttachmentPreview, error) {
	var payload string
	err := s.db.QueryRowContext(ctx, `SELECT payload_json FROM chat_attachment_previews WHERE run_id = ?`, runID).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var previews []AttachmentPreview
	err = json.Unmarshal([]byte(payload), &previews)
	return previews, err
}

// ChatHistory projects the audit log into messages using a stable, newest-first cursor.
func (s *SQLiteStore) ChatHistory(ctx context.Context, id string, before int64, limit int) (ChatPage, error) {
	page := ChatPage{Turns: []ChatTurn{}}
	rows, err := s.db.QueryContext(ctx, `WITH recent AS (
	 SELECT rowid AS cursor, id, status, chat_stream_bound, created_at, ended_at, chat_attachment_names FROM runs
	 WHERE conversation_id = ? AND (? = 0 OR rowid < ?)
	 ORDER BY rowid DESC LIMIT ?
	), file_cards AS (
	 SELECT f.run_id, f.agent_id, json_group_array(json_object(
	   'id', f.position, 'name', f.name, 'size', f.size, 'mimeType', f.mime_type
	 ) ORDER BY f.position) AS cards
	 FROM recent r JOIN chat_generated_files f ON f.run_id = r.id
	 GROUP BY f.run_id, f.agent_id
	)
	SELECT r.cursor, r.id, r.status, r.created_at, r.ended_at, r.chat_attachment_names,
	  EXISTS (SELECT 1 FROM chat_attachment_previews p WHERE p.run_id = r.id),
	  a.id, a.cli_id, a.status, a.prompt, f.cards, e.id, e.kind,
	  CASE WHEN e.kind = 'acp_update' AND json_valid(e.payload_json) THEN
	    CASE WHEN json_extract(e.payload_json, '$.sessionUpdate') = 'agent_thought_chunk'
	      THEN '{"sessionUpdate":"agent_thought_chunk"}' ELSE e.payload_json END
	    ELSE e.payload_json END,
	  r.chat_stream_bound = 0 AND (SELECT COUNT(*) FROM runs WHERE conversation_id = ? AND chat_stream_bound = 0) > 1
	FROM recent r JOIN agent_sessions a ON a.run_id = r.id
	LEFT JOIN file_cards f ON f.run_id = r.id AND a.id = r.id || '-' || f.agent_id
	LEFT JOIN audit_events e ON e.run_id = r.id AND a.id = r.id || '-' || e.agent_id
	 AND (e.kind = 'agent_error' OR (e.kind = 'acp_update' AND
	 CASE WHEN json_valid(e.payload_json) THEN json_extract(e.payload_json, '$.sessionUpdate')
	   IN ('agent_message_chunk', 'agent_thought_chunk', 'tool_call', 'tool_call_update', 'plan') END))
	ORDER BY r.cursor DESC, a.id, e.id`, id, before, before, limit+1, id)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	var prevRun, prevAgent string
	var lastCursor int64
	var text strings.Builder
	toolIndex := make(map[string]int)
	flush := func() {
		if prevAgent != "" {
			turn := &page.Turns[len(page.Turns)-1]
			reply := &turn.Replies[len(turn.Replies)-1]
			reply.Text = RedactSecrets(text.String())
			if reply.Status == "Done" {
				reply.Clarification = parseClarification(text.String())
			}
			text.Reset()
		}
	}
	for rows.Next() {
		var cursor, startedAt int64
		var endedAt *int64
		var eventID sql.NullInt64
		var run, status, agent, cli, agentStatus, prompt, attachmentsJSON string
		var cards, kind, payload sql.NullString
		var uncertain, hasPreviews bool
		if err := rows.Scan(&cursor, &run, &status, &startedAt, &endedAt, &attachmentsJSON, &hasPreviews, &agent, &cli, &agentStatus, &prompt, &cards, &eventID, &kind, &payload, &uncertain); err != nil {
			return page, err
		}
		if run != prevRun || agent != prevAgent {
			flush()
			prevAgent = ""
			if run != prevRun {
				if len(page.Turns) == limit {
					page.NextBefore = lastCursor
					break
				}
				var attachments []string
				_ = json.Unmarshal([]byte(attachmentsJSON), &attachments)
				page.Turns = append(page.Turns, ChatTurn{RunID: run, Status: status, Prompt: prompt, Attachments: attachments, Replies: []ChatReply{},
					HasAttachmentPreviews: hasPreviews, LegacyUncertain: uncertain, StartedAt: startedAt, EndedAt: endedAt})
				lastCursor, prevRun = cursor, run
			}
			turn := &page.Turns[len(page.Turns)-1]
			reply := ChatReply{AgentID: strings.TrimPrefix(agent, run+"-"), CLIID: cli, Status: agentStatus}
			if cards.Valid {
				if err := json.Unmarshal([]byte(cards.String), &reply.Files); err != nil {
					return page, err
				}
			}
			turn.Replies = append(turn.Replies, reply)
			prevAgent = agent
			clear(toolIndex)
		}
		var event struct {
			Stage   string `json:"stage"`
			Reason  string `json:"reason"`
			Type    string `json:"sessionUpdate"`
			ToolID  string `json:"toolCallId"`
			Title   string `json:"title"`
			Kind    string `json:"kind"`
			Status  string `json:"status"`
			Entries []struct {
				Content string `json:"content"`
				Status  string `json:"status"`
			} `json:"entries"`
			Content   json.RawMessage `json:"content"`
			RawOutput json.RawMessage `json:"rawOutput"`
		}
		if json.Unmarshal([]byte(payload.String), &event) != nil {
			continue
		}
		turn := &page.Turns[len(page.Turns)-1]
		reply := &turn.Replies[len(turn.Replies)-1]
		switch {
		case kind.String == "agent_error":
			reply.ErrorStage, reply.ErrorReason = event.Stage, event.Reason
		case event.Type == "agent_message_chunk":
			var content struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(event.Content, &content) == nil {
				text.WriteString(content.Text)
				reply.LastMessageID = eventID.Int64
			}
		case event.Type == "agent_thought_chunk":
			reply.Thought = true
		case event.Type == "plan":
			reply.Plan = nil
			for _, entry := range event.Entries[:min(len(event.Entries), 16)] {
				if label := shortActivityText(entry.Content); label != "" {
					reply.Plan = append(reply.Plan, ChatPlanStep{Text: label, Status: entry.Status})
				}
			}
		case event.Type == "tool_call" || event.Type == "tool_call_update":
			if event.ToolID == "" {
				continue
			}
			index, found := toolIndex[event.ToolID]
			if !found {
				// A browser run can perform a read and an action on each of 50 steps.
				if len(reply.Tools) >= 128 {
					continue
				}
				index = len(reply.Tools)
				toolIndex[event.ToolID] = index
				// Only public agent messages preceding a new call are progress notes.
				// Keep the final message separate, even when an old tool updates late.
				tool := ChatTool{ID: event.ToolID, Status: "pending"}
				if event.Type == "tool_call" && text.Len() > 0 {
					tool.Note = strings.TrimSpace(RedactSecrets(text.String()))
					text.Reset()
				}
				reply.Tools = append(reply.Tools, tool)
			}
			tool := &reply.Tools[index]
			if event.Title != "" {
				tool.Title = shortActivityText(event.Title)
			}
			if event.Kind != "" {
				tool.Kind = event.Kind
			}
			if event.Status != "" {
				tool.Status = event.Status
				tool.Reason = ""
				if event.Status == "failed" && (toolPermissionDenied(event.RawOutput) || toolPermissionDenied(event.Content)) {
					tool.Reason = "permission_denied"
				}
			}
		}
	}
	flush()
	return page, rows.Err()
}

func toolPermissionDenied(raw json.RawMessage) bool {
	message := strings.ToLower(string(raw))
	return strings.Contains(message, "user denied permission") || strings.Contains(message, "permission denied")
}

func shortActivityText(s string) string {
	s = strings.Join(strings.Fields(RedactSecrets(s)), " ")
	runes := []rune(s)
	if len(runes) > 180 {
		return string(runes[:179]) + "…"
	}
	return s
}

func (s *SQLiteStore) GetConversation(ctx context.Context, id string) (ConversationRecord, error) {
	return readConversation(s.db.QueryRowContext(ctx, `SELECT `+conversationColumns+` FROM conversations WHERE id = ?`, id))
}

// ConversationWorkspace returns the original workspace bindings from the earliest saved turn.
func (s *SQLiteStore) ConversationWorkspace(ctx context.Context, id string) (RunRecord, []AgentSessionRecord, error) {
	var run RunRecord
	err := s.db.QueryRowContext(ctx, `SELECT id, repo_dir, base_ref FROM runs WHERE conversation_id = ?
	 AND EXISTS (SELECT 1 FROM agent_sessions WHERE run_id = runs.id) ORDER BY rowid LIMIT 1`, id).Scan(&run.ID, &run.RepoDir, &run.BaseRef)
	if err != nil {
		return run, nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, cli_id, agent_profile_id, model, effort, worktree_path, branch_name FROM agent_sessions WHERE run_id = ?`, run.ID)
	if err != nil {
		return run, nil, err
	}
	defer rows.Close()
	var agents []AgentSessionRecord
	for rows.Next() {
		var a AgentSessionRecord
		if err := rows.Scan(&a.ID, &a.CLIID, &a.AgentProfileID, &a.Model, &a.Effort, &a.WorktreePath, &a.BranchName); err != nil {
			return run, nil, err
		}
		agents = append(agents, a)
	}
	return run, agents, rows.Err()
}

// LatestConversationAgents returns the agent_sessions from the most recent run of a conversation.
func (s *SQLiteStore) LatestConversationAgents(ctx context.Context, id string) ([]AgentSessionRecord, error) {
	var runID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM runs WHERE conversation_id = ?
	 AND EXISTS (SELECT 1 FROM agent_sessions WHERE run_id = runs.id) ORDER BY rowid DESC LIMIT 1`, id).Scan(&runID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, cli_id, agent_profile_id, model, effort, worktree_path, branch_name FROM agent_sessions WHERE run_id = ?`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var agents []AgentSessionRecord
	for rows.Next() {
		var a AgentSessionRecord
		if err := rows.Scan(&a.ID, &a.CLIID, &a.AgentProfileID, &a.Model, &a.Effort, &a.WorktreePath, &a.BranchName); err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	return agents, rows.Err()
}

// CreateChatTurn commits the conversation, run, and worktree bindings before dispatch.
func (s *SQLiteStore) CreateChatTurn(ctx context.Context, conversation *ConversationRecord, run RunRecord, agents []AgentSessionRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertChatTurn(ctx, tx, conversation, run, agents); err != nil {
		return err
	}
	return tx.Commit()
}
func insertChatTurn(ctx context.Context, tx *sql.Tx, conversation *ConversationRecord, run RunRecord, agents []AgentSessionRecord) error {
	now := time.Now().UnixMilli()
	if conversation != nil {
		c := *conversation
		c.CreatedAt, c.UpdatedAt = now, now
		if err := insertConversation(ctx, tx, c); err != nil {
			return err
		}
	}
	names, _ := json.Marshal(run.AttachmentNames)
	if _, err := tx.ExecContext(ctx, `INSERT INTO runs (id, conversation_id, repo_dir, base_ref, status, created_at, chat_stream_bound, chat_attachment_names) VALUES (?, ?, ?, ?, ?, ?, 1, ?)`,
		run.ID, run.ConversationID, run.RepoDir, run.BaseRef, run.Status, now, string(names)); err != nil {
		return err
	}
	if len(run.AttachmentPreviews) > 0 {
		previews := make([]AttachmentPreview, len(run.AttachmentPreviews))
		for i, preview := range run.AttachmentPreviews {
			preview.Text = RedactSecrets(preview.Text)
			previews[i] = preview
		}
		payload, err := json.Marshal(previews)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO chat_attachment_previews (run_id, payload_json) VALUES (?, ?)`, run.ID, string(payload)); err != nil {
			return err
		}
	}
	for _, a := range agents {
		if _, err := tx.ExecContext(ctx, `INSERT INTO agent_sessions (id, run_id, cli_id, agent_profile_id, model, effort, worktree_path, branch_name, status, prompt, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, a.ID, run.ID, a.CLIID, a.AgentProfileID, a.Model, a.Effort, a.WorktreePath, a.BranchName, a.Status, RedactSecrets(a.Prompt), now); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE conversations SET updated_at = ?, capability_preset = COALESCE(NULLIF(?, ''), capability_preset) WHERE id = ?`, now, run.CapabilityPreset, run.ConversationID); err != nil {
		return err
	}
	return nil
}

// DeleteConversation removes a conversation, its runs, and all dependent child rows in a single transaction,
// returning any browser screenshot paths that should be unlinked from disk.
func (s *SQLiteStore) DeleteConversation(ctx context.Context, convID string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var paths []string
	rows, err := tx.QueryContext(ctx, `SELECT path FROM browser_chat_attachments WHERE run_id IN (SELECT id FROM runs WHERE conversation_id = ?)`, convID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil && p != "" {
			paths = append(paths, p)
		}
	}
	_ = rows.Close()

	for _, table := range []string{"audit_events", "file_diffs", "permission_decisions", "agent_sessions"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE run_id IN (SELECT id FROM runs WHERE conversation_id = ?)`, convID); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE conversation_id = ?`, convID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM conversations WHERE id = ?`, convID); err != nil {
		return nil, err
	}
	if err := rotateGeneration(ctx, tx); err != nil {
		return nil, err
	}
	return paths, tx.Commit()
}

// ClearAllChats deletes all conversations and their dependent records in a single transaction,
// returning any browser screenshot paths to unlink from disk.
func (s *SQLiteStore) ClearAllChats(ctx context.Context) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var paths []string
	rows, err := tx.QueryContext(ctx, `SELECT path FROM browser_chat_attachments`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil && p != "" {
			paths = append(paths, p)
		}
	}
	_ = rows.Close()

	for _, table := range []string{"audit_events", "file_diffs", "permission_decisions", "agent_sessions"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE run_id IN (SELECT id FROM runs WHERE conversation_id IS NOT NULL)`); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE conversation_id IS NOT NULL`); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM conversations`); err != nil {
		return nil, err
	}
	if err := rotateGeneration(ctx, tx); err != nil {
		return nil, err
	}
	return paths, tx.Commit()
}

func (s *SQLiteStore) RenameConversation(ctx context.Context, convID, title string) error {
	trimmed := strings.TrimSpace(title)
	if convID == "" || trimmed == "" {
		return errors.New("conversation title cannot be empty")
	}
	if len([]rune(trimmed)) > 200 {
		trimmed = string([]rune(trimmed)[:200])
	}
	_, err := s.db.ExecContext(ctx, `UPDATE conversations SET title = ?, updated_at = ? WHERE id = ?`,
		trimmed, time.Now().UnixMilli(), convID)
	return err
}
