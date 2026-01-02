package notes

import (
	"context"
	"fmt"
	"time"
)

// ManifestEntry represents lightweight note metadata for diffing.
type ManifestEntry struct {
	ID         string
	ModifiedAt time.Time
}

// FetchManifest retrieves only note IDs and modification dates from Apple Notes.
// This is much faster than FetchAll since it skips body content and attachments.
// Notes in "Recently Deleted" are excluded so they get soft-deleted in our DB.
func FetchManifest(ctx context.Context) ([]ManifestEntry, error) {
	script := `tell application "Notes"
	-- Build list of note IDs in Recently Deleted (container reference fails for these)
	set deletedIds to {}
	repeat with f in folders
		if name of f is "Recently Deleted" then
			repeat with n in notes of f
				set end of deletedIds to id of n
			end repeat
		end if
	end repeat

	set output to ""
	repeat with n in notes
		set noteId to id of n
		if deletedIds does not contain noteId then
			set noteModified to modification date of n
			set modifiedStr to my formatDate(noteModified)
			set output to output & noteId & "<<<F>>>" & modifiedStr & "<<<N>>>"
		end if
	end repeat
	return output
end tell
` + appleScriptDateHelpers

	out, err := runAppleScript(ctx, script)
	if err != nil {
		return nil, fmt.Errorf("applescript failed: %w", err)
	}

	if out == "" {
		return nil, nil
	}

	return parseManifest(out), nil
}
