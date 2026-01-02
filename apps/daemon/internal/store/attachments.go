package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperrors "desert-pickle/internal/errors"
)

// Attachment represents an attachment stored in the database.
type Attachment struct {
	ID          string
	NoteID      string
	Name        string
	ContentID   string
	MimeType    string
	Size        int64
	SourcePath  string
	ManagedPath string
	CreatedAt   time.Time
	ModifiedAt  time.Time
	SyncedAt    time.Time
	DeletedAt   *time.Time
}

// AttachmentManifest is a lightweight representation for diffing.
type AttachmentManifest struct {
	ID         string
	NoteID     string
	ModifiedAt time.Time
	DeletedAt  *time.Time
}

// UpsertAttachment inserts or updates an attachment.
func (db *DB) UpsertAttachment(ctx context.Context, a *Attachment) error {
	query := `
		INSERT INTO attachments (
			id, note_id, name, content_id, mime_type, size,
			source_path, managed_path,
			created_at, modified_at, synced_at, deleted_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			note_id = excluded.note_id,
			name = excluded.name,
			content_id = excluded.content_id,
			mime_type = excluded.mime_type,
			size = excluded.size,
			source_path = excluded.source_path,
			managed_path = excluded.managed_path,
			created_at = excluded.created_at,
			modified_at = excluded.modified_at,
			synced_at = excluded.synced_at,
			deleted_at = excluded.deleted_at
	`
	_, err := db.ExecContext(ctx, query,
		a.ID, a.NoteID, a.Name, a.ContentID, a.MimeType, a.Size,
		a.SourcePath, a.ManagedPath,
		a.CreatedAt, a.ModifiedAt, a.SyncedAt, a.DeletedAt,
	)
	return err
}

// SoftDeleteAttachment marks an attachment as deleted.
func (db *DB) SoftDeleteAttachment(ctx context.Context, id string, deletedAt time.Time) error {
	query := `UPDATE attachments SET deleted_at = ?, synced_at = ? WHERE id = ?`
	_, err := db.ExecContext(ctx, query, deletedAt, deletedAt, id)
	return err
}

// SoftDeleteAttachmentsByNoteID marks all attachments for a note as deleted.
func (db *DB) SoftDeleteAttachmentsByNoteID(ctx context.Context, noteID string, deletedAt time.Time) error {
	query := `UPDATE attachments SET deleted_at = ?, synced_at = ? WHERE note_id = ? AND deleted_at IS NULL`
	_, err := db.ExecContext(ctx, query, deletedAt, deletedAt, noteID)
	return err
}

// UpsertAttachment inserts or updates an attachment within a transaction.
func (tx *Tx) UpsertAttachment(ctx context.Context, a *Attachment) error {
	query := `
		INSERT INTO attachments (
			id, note_id, name, content_id, mime_type, size,
			source_path, managed_path,
			created_at, modified_at, synced_at, deleted_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			note_id = excluded.note_id,
			name = excluded.name,
			content_id = excluded.content_id,
			mime_type = excluded.mime_type,
			size = excluded.size,
			source_path = excluded.source_path,
			managed_path = excluded.managed_path,
			created_at = excluded.created_at,
			modified_at = excluded.modified_at,
			synced_at = excluded.synced_at,
			deleted_at = excluded.deleted_at
	`
	_, err := tx.ExecContext(ctx, query,
		a.ID, a.NoteID, a.Name, a.ContentID, a.MimeType, a.Size,
		a.SourcePath, a.ManagedPath,
		a.CreatedAt, a.ModifiedAt, a.SyncedAt, a.DeletedAt,
	)
	return err
}

// SoftDeleteAttachment marks an attachment as deleted within a transaction.
func (tx *Tx) SoftDeleteAttachment(ctx context.Context, id string, deletedAt time.Time) error {
	query := `UPDATE attachments SET deleted_at = ?, synced_at = ? WHERE id = ?`
	_, err := tx.ExecContext(ctx, query, deletedAt, deletedAt, id)
	return err
}

// SoftDeleteAttachmentsByNoteID marks all attachments for a note as deleted within a transaction.
func (tx *Tx) SoftDeleteAttachmentsByNoteID(ctx context.Context, noteID string, deletedAt time.Time) error {
	query := `UPDATE attachments SET deleted_at = ?, synced_at = ? WHERE note_id = ? AND deleted_at IS NULL`
	_, err := tx.ExecContext(ctx, query, deletedAt, deletedAt, noteID)
	return err
}

// GetAttachment retrieves an attachment by ID.
func (db *DB) GetAttachment(ctx context.Context, id string) (*Attachment, error) {
	query := `
		SELECT id, note_id, name, content_id, mime_type, size,
			source_path, managed_path,
			created_at, modified_at, synced_at, deleted_at
		FROM attachments WHERE id = ?
	`
	var a Attachment
	err := db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.NoteID, &a.Name, &a.ContentID, &a.MimeType, &a.Size,
		&a.SourcePath, &a.ManagedPath,
		&a.CreatedAt, &a.ModifiedAt, &a.SyncedAt, &a.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrAttachmentNotFound
	}
	return &a, err
}

// GetAttachmentsByNoteID returns all active attachments for a note.
func (db *DB) GetAttachmentsByNoteID(ctx context.Context, noteID string) ([]Attachment, error) {
	query := `
		SELECT id, note_id, name, content_id, mime_type, size,
			source_path, managed_path,
			created_at, modified_at, synced_at, deleted_at
		FROM attachments WHERE note_id = ? AND deleted_at IS NULL
	`
	rows, err := db.QueryContext(ctx, query, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attachments []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(
			&a.ID, &a.NoteID, &a.Name, &a.ContentID, &a.MimeType, &a.Size,
			&a.SourcePath, &a.ManagedPath,
			&a.CreatedAt, &a.ModifiedAt, &a.SyncedAt, &a.DeletedAt,
		); err != nil {
			return nil, err
		}
		attachments = append(attachments, a)
	}
	return attachments, rows.Err()
}

// GetAttachmentManifestsByNoteID returns lightweight attachment data for diffing.
func (db *DB) GetAttachmentManifestsByNoteID(ctx context.Context, noteID string) ([]AttachmentManifest, error) {
	query := `SELECT id, note_id, modified_at, deleted_at FROM attachments WHERE note_id = ?`
	rows, err := db.QueryContext(ctx, query, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var manifests []AttachmentManifest
	for rows.Next() {
		var m AttachmentManifest
		if err := rows.Scan(&m.ID, &m.NoteID, &m.ModifiedAt, &m.DeletedAt); err != nil {
			return nil, err
		}
		manifests = append(manifests, m)
	}
	return manifests, rows.Err()
}
