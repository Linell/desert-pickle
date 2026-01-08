package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"sort"
	"time"

	apperrors "desert-pickle/internal/errors"
)

// Note represents a note stored in the database.
type Note struct {
	ID                string
	Title             string
	BodyHTML          string
	BodyPlain         string
	ContentHash       string
	FolderID          string
	FolderName        string
	Account           string
	CreatedAt         time.Time
	ModifiedAt        time.Time
	SyncedAt          time.Time
	DeletedAt         *time.Time
	Shared            bool
	PasswordProtected bool
	Locked            bool
	Tags              *string // JSON array of tag strings
	NoteLinks         *string // JSON array of note link objects
}

// NoteManifest is a lightweight representation for diffing.
type NoteManifest struct {
	ID         string
	ModifiedAt time.Time
	DeletedAt  *time.Time
}

// ComputeContentHash computes a SHA256 hash of the note's content.
func ComputeContentHash(bodyHTML string, attachmentIDs []string) string {
	h := sha256.New()
	h.Write([]byte(bodyHTML))

	// Sort attachment IDs for deterministic hashing
	sorted := make([]string, len(attachmentIDs))
	copy(sorted, attachmentIDs)
	sort.Strings(sorted)
	for _, id := range sorted {
		h.Write([]byte(id))
	}

	return hex.EncodeToString(h.Sum(nil))
}

// UpsertNote inserts or updates a note.
func (db *DB) UpsertNote(ctx context.Context, n *Note) error {
	query := `
		INSERT INTO notes (
			id, title, body_html, body_plain, content_hash,
			folder_id, folder_name, account,
			created_at, modified_at, synced_at, deleted_at,
			shared, password_protected, locked,
			tags, note_links
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			body_html = excluded.body_html,
			body_plain = excluded.body_plain,
			content_hash = excluded.content_hash,
			folder_id = excluded.folder_id,
			folder_name = excluded.folder_name,
			account = excluded.account,
			created_at = excluded.created_at,
			modified_at = excluded.modified_at,
			synced_at = excluded.synced_at,
			deleted_at = excluded.deleted_at,
			shared = excluded.shared,
			password_protected = excluded.password_protected,
			locked = excluded.locked,
			tags = excluded.tags,
			note_links = excluded.note_links
	`
	_, err := db.ExecContext(ctx, query,
		n.ID, n.Title, n.BodyHTML, n.BodyPlain, n.ContentHash,
		n.FolderID, n.FolderName, n.Account,
		n.CreatedAt, n.ModifiedAt, n.SyncedAt, n.DeletedAt,
		n.Shared, n.PasswordProtected, n.Locked,
		n.Tags, n.NoteLinks,
	)
	return err
}

// SoftDeleteNote marks a note as deleted.
func (db *DB) SoftDeleteNote(ctx context.Context, id string, deletedAt time.Time) error {
	query := `UPDATE notes SET deleted_at = ?, synced_at = ? WHERE id = ?`
	_, err := db.ExecContext(ctx, query, deletedAt, deletedAt, id)
	return err
}

// UpsertNote inserts or updates a note within a transaction.
func (tx *Tx) UpsertNote(ctx context.Context, n *Note) error {
	query := `
		INSERT INTO notes (
			id, title, body_html, body_plain, content_hash,
			folder_id, folder_name, account,
			created_at, modified_at, synced_at, deleted_at,
			shared, password_protected, locked,
			tags, note_links
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			body_html = excluded.body_html,
			body_plain = excluded.body_plain,
			content_hash = excluded.content_hash,
			folder_id = excluded.folder_id,
			folder_name = excluded.folder_name,
			account = excluded.account,
			created_at = excluded.created_at,
			modified_at = excluded.modified_at,
			synced_at = excluded.synced_at,
			deleted_at = excluded.deleted_at,
			shared = excluded.shared,
			password_protected = excluded.password_protected,
			locked = excluded.locked,
			tags = excluded.tags,
			note_links = excluded.note_links
	`
	_, err := tx.ExecContext(ctx, query,
		n.ID, n.Title, n.BodyHTML, n.BodyPlain, n.ContentHash,
		n.FolderID, n.FolderName, n.Account,
		n.CreatedAt, n.ModifiedAt, n.SyncedAt, n.DeletedAt,
		n.Shared, n.PasswordProtected, n.Locked,
		n.Tags, n.NoteLinks,
	)
	return err
}

// SoftDeleteNote marks a note as deleted within a transaction.
func (tx *Tx) SoftDeleteNote(ctx context.Context, id string, deletedAt time.Time) error {
	query := `UPDATE notes SET deleted_at = ?, synced_at = ? WHERE id = ?`
	_, err := tx.ExecContext(ctx, query, deletedAt, deletedAt, id)
	return err
}

// GetNote retrieves a note by ID.
func (db *DB) GetNote(ctx context.Context, id string) (*Note, error) {
	query := `
		SELECT id, title, body_html, body_plain, content_hash,
			folder_id, folder_name, account,
			created_at, modified_at, synced_at, deleted_at,
			shared, password_protected, locked,
			tags, note_links
		FROM notes WHERE id = ?
	`
	var n Note
	err := db.QueryRowContext(ctx, query, id).Scan(
		&n.ID, &n.Title, &n.BodyHTML, &n.BodyPlain, &n.ContentHash,
		&n.FolderID, &n.FolderName, &n.Account,
		&n.CreatedAt, &n.ModifiedAt, &n.SyncedAt, &n.DeletedAt,
		&n.Shared, &n.PasswordProtected, &n.Locked,
		&n.Tags, &n.NoteLinks,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrNoteNotFoundInDB
	}
	return &n, err
}

// GetAllNoteManifests returns lightweight note data for diffing.
func (db *DB) GetAllNoteManifests(ctx context.Context) ([]NoteManifest, error) {
	query := `SELECT id, modified_at, deleted_at FROM notes`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var manifests []NoteManifest
	for rows.Next() {
		var m NoteManifest
		if err := rows.Scan(&m.ID, &m.ModifiedAt, &m.DeletedAt); err != nil {
			return nil, err
		}
		manifests = append(manifests, m)
	}
	return manifests, rows.Err()
}

// GetActiveNotes returns all non-deleted notes.
func (db *DB) GetActiveNotes(ctx context.Context) ([]Note, error) {
	query := `
		SELECT id, title, body_html, body_plain, content_hash,
			folder_id, folder_name, account,
			created_at, modified_at, synced_at, deleted_at,
			shared, password_protected, locked,
			tags, note_links
		FROM notes WHERE deleted_at IS NULL
	`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(
			&n.ID, &n.Title, &n.BodyHTML, &n.BodyPlain, &n.ContentHash,
			&n.FolderID, &n.FolderName, &n.Account,
			&n.CreatedAt, &n.ModifiedAt, &n.SyncedAt, &n.DeletedAt,
			&n.Shared, &n.PasswordProtected, &n.Locked,
			&n.Tags, &n.NoteLinks,
		); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}
