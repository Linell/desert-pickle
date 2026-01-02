-- +goose Up
CREATE TABLE notes (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    body_html TEXT,
    body_plain TEXT,
    content_hash TEXT,
    folder_id TEXT,
    folder_name TEXT,
    account TEXT,
    created_at DATETIME,
    modified_at DATETIME,
    synced_at DATETIME,
    deleted_at DATETIME,
    shared INTEGER DEFAULT 0,
    password_protected INTEGER DEFAULT 0,
    locked INTEGER DEFAULT 0
);

CREATE INDEX idx_notes_modified_at ON notes(modified_at);
CREATE INDEX idx_notes_deleted_at ON notes(deleted_at);
CREATE INDEX idx_notes_folder_id ON notes(folder_id);

CREATE TABLE sync_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    started_at DATETIME NOT NULL,
    completed_at DATETIME,
    notes_added INTEGER DEFAULT 0,
    notes_updated INTEGER DEFAULT 0,
    notes_deleted INTEGER DEFAULT 0,
    error TEXT
);

-- +goose Down
DROP TABLE IF EXISTS sync_log;
DROP TABLE IF EXISTS notes;
