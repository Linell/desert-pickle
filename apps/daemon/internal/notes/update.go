package notes

import (
	"context"
	"fmt"
	"strings"

	apperrors "desert-pickle/internal/errors"
)

// UpdateMode specifies how the note body should be updated.
type UpdateMode string

const (
	ModeReplace UpdateMode = "replace"
	ModeAppend  UpdateMode = "append"
)

// UpdateNote updates an existing note in Apple Notes.
// For replace mode, it preserves the title block and replaces the content after it.
// For append mode, it appends new content to the end.
// The separator is inserted between existing and new content (empty by default for append).
func UpdateNote(ctx context.Context, noteID, bodyHTML string, mode UpdateMode, separator string) error {
	currentBody, err := fetchNoteBody(ctx, noteID)
	if err != nil {
		return fmt.Errorf("fetch current body: %w", err)
	}

	var finalBody string
	switch mode {
	case ModeReplace:
		// Preserve title block, replace everything after
		titleBlock := extractTitleBlock(currentBody)
		finalBody = titleBlock + bodyHTML
	case ModeAppend:
		finalBody = currentBody + separator + bodyHTML
	default:
		return fmt.Errorf("invalid mode: %s", mode)
	}

	script := fmt.Sprintf(`tell application "Notes"
	set targetNote to note id %s
	set body of targetNote to %s
end tell`,
		escapeForAppleScript(noteID),
		escapeForAppleScript(finalBody),
	)

	_, err = runAppleScript(ctx, script)
	if err != nil {
		if strings.Contains(err.Error(), "Can't get note id") {
			return apperrors.ErrNoteNotFoundInNotes
		}
		if strings.Contains(err.Error(), "password") || strings.Contains(err.Error(), "locked") {
			return apperrors.ErrNoteLocked
		}
		return fmt.Errorf("update note: %w", err)
	}
	return nil
}

// extractTitleBlock extracts the title portion of a note body.
// Apple Notes format: <div><h1>Title</h1></div><div><br></div>{content}
// Returns the title block including the trailing separator.
func extractTitleBlock(body string) string {
	// Look for the standard Apple Notes title format: <div><h1>...</h1></div><div><br></div>
	marker := "</h1></div><div><br></div>"
	if idx := strings.Index(body, marker); idx != -1 {
		return body[:idx+len(marker)]
	}

	// Fallback: look for simpler format <div>...</div><div><br></div>
	marker = "</div><div><br></div>"
	if idx := strings.Index(body, marker); idx != -1 {
		return body[:idx+len(marker)]
	}

	// Last resort: preserve first div only
	marker = "</div>"
	if idx := strings.Index(body, marker); idx != -1 {
		return body[:idx+len(marker)]
	}

	// No recognizable structure, return empty (full replace)
	return ""
}

// fetchNoteBody retrieves the current HTML body of a note directly from Apple Notes.
// This is used for append mode to avoid drift from the database.
func fetchNoteBody(ctx context.Context, noteID string) (string, error) {
	script := fmt.Sprintf(`tell application "Notes"
	set targetNote to note id %s
	return body of targetNote
end tell`, escapeForAppleScript(noteID))

	body, err := runAppleScript(ctx, script)
	if err != nil {
		if strings.Contains(err.Error(), "Can't get note id") {
			return "", apperrors.ErrNoteNotFoundInNotes
		}
		return "", err
	}
	return body, nil
}
