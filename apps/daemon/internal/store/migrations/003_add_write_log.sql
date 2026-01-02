-- +goose Up
CREATE TABLE write_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp DATETIME NOT NULL,
    operation TEXT NOT NULL,
    note_id TEXT,
    note_title TEXT,
    folder TEXT,
    body_hash TEXT,
    mode TEXT,
    error TEXT
);

CREATE INDEX idx_write_log_timestamp ON write_log(timestamp);
CREATE INDEX idx_write_log_note_id ON write_log(note_id);

-- +goose Down
DROP INDEX IF EXISTS idx_write_log_note_id;
DROP INDEX IF EXISTS idx_write_log_timestamp;
DROP TABLE IF EXISTS write_log;
