package store

import (
	"context"
	"encoding/json"
	"errors"
)

// Screen conversations use a dedicated ID namespace, independent of agent and title.
const ScreenPrefix = "conv-screen-"

func (s *SQLiteStore) ScreenUsage(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(sum(length(json_extract(j.value,'$.data'))),0)
 FROM chat_attachment_previews p JOIN runs r ON r.id=p.run_id, json_each(p.payload_json) j WHERE r.conversation_id GLOB 'conv-screen-*'`).Scan(&n)
	return n, err
}

func (s *SQLiteStore) ScreenCaptures(ctx context.Context, id string) ([]AttachmentPreview, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.payload_json FROM chat_attachment_previews p JOIN runs r ON r.id=p.run_id WHERE r.conversation_id=? AND r.conversation_id GLOB 'conv-screen-*' ORDER BY r.rowid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var captures []AttachmentPreview
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var files []AttachmentPreview
		if err := json.Unmarshal([]byte(raw), &files); err != nil {
			return nil, err
		}
		captures = append(captures, files...)
	}
	return captures, rows.Err()
}

type ScreenImage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Bytes int64  `json:"bytes"`
}

// Keep the original capture's legacy ID. Other files use stable names so
// removing a sibling never shifts the ID of a remaining image.
const screenFiles = `SELECT CASE WHEN j.value ->> 'name'='Screen.png' AND r.rowid=(SELECT min(rowid) FROM runs WHERE conversation_id=c.id)
 THEN c.id ELSE r.id || ':' || (j.value ->> 'name') END AS image_id,
 c.title, length(j.value ->> 'data') AS bytes, r.id AS run_id, j.key AS idx, c.id AS conversation, r.rowid AS seq, j.value ->> 'name' AS filename
 FROM chat_attachment_previews p JOIN runs r ON r.id=p.run_id JOIN conversations c ON c.id=r.conversation_id, json_each(p.payload_json) j WHERE c.id GLOB 'conv-screen-*'`

func (s *SQLiteStore) ScreenImages(ctx context.Context) ([]ScreenImage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT image_id, CASE WHEN filename='Screen.png' THEN title ELSE filename || ' · ' || title END, bytes FROM (`+screenFiles+`) ORDER BY seq DESC,idx`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	images := []ScreenImage{}
	for rows.Next() {
		var x ScreenImage
		if err := rows.Scan(&x.ID, &x.Title, &x.Bytes); err != nil {
			return nil, err
		}
		images = append(images, x)
	}
	return images, rows.Err()
}

func (s *SQLiteStore) RemoveScreenImage(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var run string
	var index int
	var busy bool
	err = tx.QueryRowContext(ctx, `SELECT run_id,idx,EXISTS(SELECT 1 FROM runs WHERE conversation_id=conversation AND status='WaitingWorkers') FROM (`+screenFiles+`) WHERE image_id=?`, id).Scan(&run, &index, &busy)
	if err != nil {
		return err
	}
	if busy {
		return errors.New("screen image in use")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE chat_attachment_previews SET payload_json=json_remove(payload_json,'$[' || ? || ']') WHERE run_id=?`, index, run); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM chat_attachment_previews WHERE run_id=? AND payload_json='[]'`, run); err != nil {
		return err
	}
	return tx.Commit()
}
