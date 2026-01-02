-- +goose Up
CREATE TABLE attachments (
    id TEXT PRIMARY KEY,
    note_id TEXT NOT NULL,
    name TEXT NOT NULL,
    content_id TEXT,
    mime_type TEXT,
    size INTEGER,
    source_path TEXT,
    managed_path TEXT,
    created_at DATETIME,
    modified_at DATETIME,
    synced_at DATETIME,
    deleted_at DATETIME,
    FOREIGN KEY (note_id) REFERENCES notes(id)
);

CREATE INDEX idx_attachments_note_id ON attachments(note_id);
CREATE INDEX idx_attachments_deleted_at ON attachments(deleted_at);

-- +goose Down
DROP INDEX IF EXISTS idx_attachments_deleted_at;
DROP INDEX IF EXISTS idx_attachments_note_id;
DROP TABLE IF EXISTS attachments;
