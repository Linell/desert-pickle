package notes

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// ManifestEntry represents lightweight note metadata for diffing.
type ManifestEntry struct {
	ID         string
	ModifiedAt time.Time
}

// FetchManifestFast retrieves note IDs and modification dates using SQLite.
// This is significantly faster than AppleScript (~15ms vs ~800ms).
// Falls back to AppleScript if SQLite access fails.
func FetchManifestFast(ctx context.Context) ([]ManifestEntry, error) {
	adb, err := OpenAppleNotesDB(ctx)
	if err != nil {
		slog.Warn("failed to open Apple Notes database, falling back to AppleScript", "error", err)
		return FetchManifest(ctx)
	}
	defer adb.Close()

	entries, err := adb.FetchManifestFast(ctx)
	if err != nil {
		slog.Warn("failed to fetch manifest via SQLite, falling back to AppleScript", "error", err)
		return FetchManifest(ctx)
	}

	return entries, nil
}

// FetchManifest retrieves only note IDs and modification dates from Apple Notes via AppleScript.
// This is the fallback method when SQLite access fails.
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
