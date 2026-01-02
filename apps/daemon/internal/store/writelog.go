package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// WriteLog records a write operation (create or update).
type WriteLog struct {
	ID        int64
	Timestamp time.Time
	Operation string // "create" or "update"
	NoteID    string // Apple Notes ID (empty for creates until sync)
	NoteTitle string
	Folder    string
	BodyHash  string // SHA256 of body written
	Mode      string // "replace" or "append" (for updates)
	Error     string
}

// LogWrite records a write operation to the write_log table.
func (db *DB) LogWrite(ctx context.Context, log WriteLog) (int64, error) {
	query := `
		INSERT INTO write_log (timestamp, operation, note_id, note_title, folder, body_hash, mode, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := db.ExecContext(ctx, query,
		log.Timestamp.UTC(),
		log.Operation,
		log.NoteID,
		log.NoteTitle,
		log.Folder,
		log.BodyHash,
		log.Mode,
		log.Error,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// HashBody computes SHA256 hash of the body for write logging.
func HashBody(body string) string {
	h := sha256.Sum256([]byte(body))
	return hex.EncodeToString(h[:])
}
