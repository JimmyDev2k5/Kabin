package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type BrowserChatUpdate struct {
	ID             int64  `json:"id"`
	ConversationID string `json:"conversationId"`
	RunID          string `json:"runId"`
}

func (s *SQLiteStore) StartBrowserChat(ctx context.Context, convID, taskID, host, prompt, cliID string) (BrowserChatUpdate, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return BrowserChatUpdate{}, err
	}
	defer tx.Rollback()
	update, err := ensureBrowserTurn(ctx, tx, convID, taskID, host, prompt, cliID, true)
	if err != nil {
		return BrowserChatUpdate{}, err
	}
	return update, tx.Commit()
}

func (s *SQLiteStore) FinishBrowserChat(ctx context.Context, runID, status, message string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	if _, err := tx.ExecContext(ctx, `UPDATE runs SET status = ?, ended_at = ? WHERE id = ?`, status, now, runID); err != nil {
		return err
	}
	agentStatus := "Done"
	if status == "Failed" {
		agentStatus = "Error"
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_sessions SET status = ? WHERE id = ?`, agentStatus, runID+"-browser"); err != nil {
		return err
	}
	if message != "" {
		payload, _ := json.Marshal(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": message}})
		if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events (run_id, agent_id, kind, payload_json, created_at)
			VALUES (?, 'browser', 'acp_update', ?, ?)`, runID, RedactAuditPayload(string(payload)), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func ensureBrowserTurn(ctx context.Context, tx *sql.Tx, convID, taskID, host, prompt, cliID string, running bool) (BrowserChatUpdate, error) {
	now := time.Now().UnixMilli()
	conversationID := convID
	if conversationID == "" {
		conversationID = "chat-" + taskID
	}
	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	update := BrowserChatUpdate{ConversationID: conversationID, RunID: runID}

	var existingConv string
	err := tx.QueryRowContext(ctx, `SELECT id FROM conversations WHERE id = ?`, conversationID).Scan(&existingConv)
	if err == sql.ErrNoRows {
		ids, _ := json.Marshal([]string{cliID})
		title := host
		if title == "" {
			title = "Browser Chat"
		}
		if err := insertConversation(ctx, tx, ConversationRecord{
			ID: conversationID, ProjectID: "", Title: title, Mode: "single",
			CLIIDsJSON: string(ids), CapabilityPreset: "ask_all", Status: "active", CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return update, err
		}
	} else if err != nil {
		return update, err
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE conversations SET updated_at = ? WHERE id = ?`, now, conversationID); err != nil {
			return update, err
		}
	}

	runStatus, agentStatus := "Done", "Done"
	var ended any = now
	if running {
		runStatus, agentStatus, ended = "WaitingWorkers", "Thinking", nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO runs (id, conversation_id, repo_dir, base_ref, status, created_at, ended_at, chat_stream_bound)
		VALUES (?, ?, '', '', ?, ?, ?, 1)`, runID, conversationID, runStatus, now, ended); err != nil {
		return update, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO agent_sessions (id, run_id, cli_id, worktree_path, branch_name, status, prompt, created_at)
		VALUES (?, ?, ?, '', '', ?, ?, ?)`, runID+"-browser", runID, cliID, agentStatus, RedactSecrets(prompt), now)
	return update, err
}

// ImportBrowserImage publishes the downloaded bytes to the Chat turn. Retries
// of the same browser task and Chrome download reuse the committed file card.
func (s *SQLiteStore) ImportBrowserImage(ctx context.Context, runID, taskID string, downloadID int, host, prompt, cliID string, file GeneratedFilePreview) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var convID string
	if runID != "" {
		_ = tx.QueryRowContext(ctx, `SELECT COALESCE(conversation_id, '') FROM runs WHERE id = ?`, runID).Scan(&convID)
	}
	if runID == "" && taskID != "" {
		_ = tx.QueryRowContext(ctx, `SELECT id, COALESCE(conversation_id, '') FROM runs WHERE conversation_id = ? ORDER BY rowid DESC LIMIT 1`, "chat-"+taskID).Scan(&runID, &convID)
	}
	if runID == "" {
		update, err := ensureBrowserTurn(ctx, tx, "", taskID, host, prompt, cliID, false)
		if err != nil {
			return err
		}
		runID = update.RunID
		convID = update.ConversationID
	}
	inserted, err := tx.ExecContext(ctx, `INSERT INTO browser_image_imports (run_id, download_id) VALUES (?, ?)
		ON CONFLICT(run_id, download_id) DO NOTHING`, runID, downloadID)
	if err != nil {
		return err
	}
	if count, err := inserted.RowsAffected(); err != nil || count == 0 {
		return err
	}
	var position int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position)+1, 0) FROM chat_generated_files WHERE run_id = ? AND agent_id = 'browser'`, runID).Scan(&position); err != nil {
		return err
	}
	if err := insertGeneratedFile(ctx, tx, runID, "browser", position, file); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE conversations SET updated_at = ? WHERE id = ?`, time.Now().UnixMilli(), convID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) LatestBrowserChatUpdate(ctx context.Context) (*BrowserChatUpdate, error) {
	var update BrowserChatUpdate
	err := s.db.QueryRowContext(ctx, `SELECT i.id, r.conversation_id, r.id FROM browser_image_imports i
		JOIN runs r ON r.id = i.run_id ORDER BY i.id DESC LIMIT 1`).Scan(&update.ID, &update.ConversationID, &update.RunID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &update, err
}

func (s *SQLiteStore) AddBrowserChatAttachment(ctx context.Context, runID, path, sourceURL string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO browser_chat_attachments (run_id, path, source_url, created_at) VALUES (?, ?, ?, ?)`,
		runID, path, sourceURL, time.Now().UnixMilli(),
	)
	return err
}

func (s *SQLiteStore) ListBrowserChatAttachments(ctx context.Context, runID string) ([]BrowserChatAttachment, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_id, path, source_url, created_at FROM browser_chat_attachments WHERE run_id = ? ORDER BY id ASC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []BrowserChatAttachment
	for rows.Next() {
		var item BrowserChatAttachment
		if err := rows.Scan(&item.ID, &item.RunID, &item.Path, &item.SourceURL, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *SQLiteStore) ListConversationDownloads(ctx context.Context, convID string) ([]BrowserChatAttachment, error) {
	if strings.TrimSpace(convID) == "" {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT a.id, a.run_id, a.path, a.source_url, a.created_at
		 FROM browser_chat_attachments a
		 JOIN turns t ON t.run_id = a.run_id
		 WHERE t.conversation_id = ?
		 ORDER BY a.id ASC`,
		convID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []BrowserChatAttachment
	for rows.Next() {
		var item BrowserChatAttachment
		if err := rows.Scan(&item.ID, &item.RunID, &item.Path, &item.SourceURL, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
