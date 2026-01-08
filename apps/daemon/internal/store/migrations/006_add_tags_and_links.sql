-- +goose Up
-- Add columns to store extracted tags and note links
-- These are stored as JSON arrays to avoid additional tables
ALTER TABLE notes ADD COLUMN tags TEXT;
ALTER TABLE notes ADD COLUMN note_links TEXT;

-- +goose Down
-- SQLite doesn't support DROP COLUMN in older versions,
-- but modern SQLite (3.35+) does. For compatibility, we'll just leave them.
-- The columns will be ignored if not used.
