-- +goose Up
CREATE TABLE handler_state (
    handler_name TEXT NOT NULL,
    note_id TEXT NOT NULL,
    last_processed_hash TEXT NOT NULL,
    processed_at DATETIME NOT NULL,
    PRIMARY KEY (handler_name, note_id)
);

CREATE INDEX idx_handler_state_note_id ON handler_state(note_id);

-- +goose Down
DROP INDEX IF EXISTS idx_handler_state_note_id;
DROP TABLE IF EXISTS handler_state;
