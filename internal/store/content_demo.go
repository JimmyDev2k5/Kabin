package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *SQLiteStore) LoadContentDemo(ctx context.Context) ([]byte, error) {
	var snapshot []byte
	err := s.db.QueryRowContext(ctx, `SELECT snapshot_json FROM content_demo WHERE slot = 1`).Scan(&snapshot)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return snapshot, err
}

func (s *SQLiteStore) SaveContentDemo(ctx context.Context, snapshot []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO content_demo (slot, snapshot_json) VALUES (1, ?)
		ON CONFLICT(slot) DO UPDATE SET snapshot_json = excluded.snapshot_json`, snapshot)
	return err
}
