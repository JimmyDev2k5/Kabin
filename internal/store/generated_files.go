package store

import (
	"context"
	"database/sql"
)

type GeneratedFileCard struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
}

type GeneratedFilePreview struct {
	GeneratedFileCard
	Text      string `json:"text,omitempty"`
	Data      []byte `json:"data,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// FinishChatAgent publishes the file cards and final agent status together.
func (s *SQLiteStore) FinishChatAgent(ctx context.Context, runID, agentID, status string, files []GeneratedFilePreview) error {
	if len(files) == 0 {
		return s.UpdateAgentStatus(ctx, runID+"-"+agentID, status)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, file := range files {
		if err := insertGeneratedFile(ctx, tx, runID, agentID, i, file); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_sessions SET status = ? WHERE id = ?`, status, runID+"-"+agentID); err != nil {
		return err
	}
	return tx.Commit()
}

func insertGeneratedFile(ctx context.Context, tx *sql.Tx, runID, agentID string, position int, file GeneratedFilePreview) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO chat_generated_files
		(run_id, agent_id, position, name, size, mime_type, preview_text, preview_data, truncated)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, runID, agentID, position, file.Name, file.Size, file.MimeType,
		RedactSecrets(file.Text), file.Data, file.Truncated)
	return err
}

func (s *SQLiteStore) GetGeneratedFilePreview(ctx context.Context, runID, agentID string, id int) (GeneratedFilePreview, error) {
	file := GeneratedFilePreview{GeneratedFileCard: GeneratedFileCard{ID: id}}
	err := s.db.QueryRowContext(ctx, `SELECT name, size, mime_type, preview_text, preview_data, truncated
		FROM chat_generated_files WHERE run_id = ? AND agent_id = ? AND position = ?`, runID, agentID, id).
		Scan(&file.Name, &file.Size, &file.MimeType, &file.Text, &file.Data, &file.Truncated)
	return file, err
}
