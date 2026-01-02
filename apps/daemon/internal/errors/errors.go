// Package errors provides consolidated error types for the apple-note-tool.
package errors

import "errors"

// Database errors
var (
	// ErrNoteNotFoundInDB is returned when a note cannot be found in the database.
	ErrNoteNotFoundInDB = errors.New("note not found in database")

	// ErrAttachmentNotFound is returned when an attachment cannot be found in the database.
	ErrAttachmentNotFound = errors.New("attachment not found in database")

	// ErrHandlerStateNotFound is returned when handler state cannot be found for a note.
	ErrHandlerStateNotFound = errors.New("handler state not found")
)

// Apple Notes errors
var (
	// ErrNoteNotFoundInNotes is returned when a note cannot be found in Apple Notes.
	ErrNoteNotFoundInNotes = errors.New("note not found in Apple Notes")

	// ErrNoteLocked is returned when attempting to access a locked or password-protected note.
	ErrNoteLocked = errors.New("note is locked or password protected")
)
