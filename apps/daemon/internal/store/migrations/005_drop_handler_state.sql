-- +goose Up
DROP TABLE IF EXISTS handler_state;

-- +goose Down
CREATE TABLE IF NOT EXISTS handler_state (
    handler_name TEXT NOT NULL,
    note_id TEXT NOT NULL,
    last_processed_hash TEXT NOT NULL,
    processed_at TEXT NOT NULL,
    PRIMARY KEY (handler_name, note_id)
);
