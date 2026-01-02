package notes

import (
	"context"
	"fmt"
)

// CreateNote creates a new note in Apple Notes.
// Account and folder are required - the caller should provide defaults from config.
// The body is structured with an <h1> title to match native Apple Notes format.
func CreateNote(ctx context.Context, title, bodyHTML, folder, account string) error {
	// Build body with proper Apple Notes structure:
	// <div><h1>Title</h1></div><div><br></div>{content}
	fullBody := formatNoteBody(title, bodyHTML)

	script := fmt.Sprintf(`tell application "Notes"
	tell account %s
		make new note at folder %s with properties {body:%s}
	end tell
end tell`,
		escapeForAppleScript(account),
		escapeForAppleScript(folder),
		escapeForAppleScript(fullBody),
	)

	_, err := runAppleScript(ctx, script)
	if err != nil {
		return fmt.Errorf("create note: %w", err)
	}
	return nil
}

// formatNoteBody builds a properly structured note body with <h1> title.
// This matches the format used by native Apple Notes apps.
func formatNoteBody(title, content string) string {
	return "<div><h1>" + title + "</h1></div><div><br></div>" + content
}
