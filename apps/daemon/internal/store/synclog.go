package store

import (
	"context"
	"time"
)

// SyncLog records a sync operation.
type SyncLog struct {
	ID           int64
	StartedAt    time.Time
	CompletedAt  *time.Time
	NotesAdded   int
	NotesUpdated int
	NotesDeleted int
	Error        string
}

// StartSyncLog creates a new sync log entry and returns its ID.
func (db *DB) StartSyncLog(ctx context.Context) (int64, error) {
	query := `INSERT INTO sync_log (started_at) VALUES (?)`
	result, err := db.ExecContext(ctx, query, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// CompleteSyncLog updates a sync log entry with results.
func (db *DB) CompleteSyncLog(ctx context.Context, id int64, added, updated, deleted int, syncErr error) error {
	var errStr string
	if syncErr != nil {
		errStr = syncErr.Error()
	}
	query := `
		UPDATE sync_log
		SET completed_at = ?, notes_added = ?, notes_updated = ?, notes_deleted = ?, error = ?
		WHERE id = ?
	`
	_, err := db.ExecContext(ctx, query, time.Now().UTC(), added, updated, deleted, errStr, id)
	return err
}
