package notes

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Delimiters for AppleScript output parsing.
// These markers separate fields and records in AppleScript output.
const (
	fieldSep      = "<<<F>>>"
	noteSep       = "<<<N>>>"
	attachmentSep = "<<<A>>>"
	attachmentEnd = "<<<E>>>"
)

// appleScriptDateHelpers contains reusable AppleScript functions for date formatting.
// These are appended to scripts that need date serialization.
// Note: We convert to UTC by adjusting for the local timezone offset.
const appleScriptDateHelpers = `
on formatDate(d)
	-- time to GMT returns negative seconds for timezones west of UTC (e.g., -28800 for PST)
	-- To convert local to UTC: UTC = local - (time to GMT)
	-- Example: 1:54 PM PST - (-8 hours) = 1:54 PM + 8 hours = 9:54 PM UTC
	set utcDate to d - (time to GMT)

	set y to year of utcDate as string
	set m to my padNum(month of utcDate as integer)
	set dy to my padNum(day of utcDate)
	set h to my padNum(hours of utcDate)
	set mn to my padNum(minutes of utcDate)
	set s to my padNum(seconds of utcDate)
	return y & "-" & m & "-" & dy & "T" & h & ":" & mn & ":" & s & "Z"
end formatDate

on padNum(n)
	if n < 10 then
		return "0" & (n as string)
	else
		return n as string
	end if
end padNum`

// runAppleScript executes an AppleScript with context support for cancellation/timeout.
func runAppleScript(ctx context.Context, script string) (string, error) {
	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		// Check if context was cancelled
		if ctx.Err() != nil {
			return "", fmt.Errorf("applescript cancelled: %w", ctx.Err())
		}
		// Capture stderr from ExitError for better diagnostics
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// escapeForAppleScript escapes a string for safe embedding in AppleScript.
// It wraps the string in quotes and escapes backslashes and quotes.
func escapeForAppleScript(s string) string {
	// Escape backslashes first, then quotes
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return "\"" + s + "\""
}

// parseTime parses an ISO 8601 date string from AppleScript output.
func parseTime(s string) time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05Z", s)
	return t
}

// parseBool parses a boolean string from AppleScript output.
func parseBool(s string) bool {
	return s == "true"
}

// parseNotes parses AppleScript output into Note structs.
func parseNotes(out string) []Note {
	var notes []Note
	for _, raw := range strings.Split(out, noteSep) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		f := strings.Split(raw, fieldSep)
		if len(f) != 12 {
			continue
		}

		passwordProtected := parseBool(f[10])
		body := f[5]
		plainText := f[6]
		locked := passwordProtected && body == "" && plainText == ""

		notes = append(notes, Note{
			ID:                f[0],
			Title:             f[1],
			FolderName:        f[2],
			FolderID:          f[3],
			Account:           f[4],
			BodyHTML:          body,
			BodyPlain:         plainText,
			CreatedAt:         parseTime(f[7]),
			ModifiedAt:        parseTime(f[8]),
			Shared:            parseBool(f[9]),
			PasswordProtected: passwordProtected,
			Locked:            locked,
			Attachments:       parseAttachments(f[11]),
		})
	}
	return notes
}

// parseAttachments parses the attachments portion of AppleScript output.
func parseAttachments(s string) []Attachment {
	if s == "" {
		return nil
	}

	var attachments []Attachment
	for _, raw := range strings.Split(s, attachmentEnd) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		f := strings.Split(raw, attachmentSep)
		if len(f) != 7 {
			continue
		}

		attachments = append(attachments, Attachment{
			ID:         f[0],
			Name:       f[1],
			ContentID:  f[2],
			FilePath:   f[3],
			URL:        f[4],
			CreatedAt:  parseTime(f[5]),
			ModifiedAt: parseTime(f[6]),
		})
	}
	return attachments
}

// parseManifest parses AppleScript manifest output into ManifestEntry structs.
func parseManifest(out string) []ManifestEntry {
	var entries []ManifestEntry
	for _, raw := range strings.Split(out, noteSep) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		f := strings.Split(raw, fieldSep)
		if len(f) != 2 {
			continue
		}

		entries = append(entries, ManifestEntry{
			ID:         f[0],
			ModifiedAt: parseTime(f[1]),
		})
	}
	return entries
}

// formatIDListForAppleScript formats a slice of IDs for use in AppleScript.
// Returns a comma-separated list of quoted, escaped IDs.
func formatIDListForAppleScript(ids []string) string {
	quotedIDs := make([]string, len(ids))
	for i, id := range ids {
		escaped := strings.ReplaceAll(id, "\"", "\\\"")
		quotedIDs[i] = "\"" + escaped + "\""
	}
	return strings.Join(quotedIDs, ", ")
}
