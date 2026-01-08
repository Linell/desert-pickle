package notes

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// AppleNotesDB provides access to the Apple Notes SQLite database.
type AppleNotesDB struct {
	db       *sql.DB
	storeUUID string
}

// InlineAttachment represents a tag or note link extracted from Apple Notes.
type InlineAttachment struct {
	NotePK       int64  // Z_PK of the parent note
	NoteID       string // x-coredata:// format ID (computed)
	DisplayText  string // e.g., "#daily" or "2026-01-04"
	TokenContent string // Normalized tag or applenotes:// URL
	Type         string // "tag" or "note_link"
}

// NoteLink represents a link from one note to another.
type NoteLink struct {
	TargetNoteID string `json:"target_note_id"` // x-coredata:// format
	TargetGUID   string `json:"target_guid"`    // UUID from URL
	DisplayText  string `json:"display_text"`   // How the link appears in the note
}

// appleEpochOffset is the difference between Unix epoch and Apple's Core Data epoch.
// Core Data uses 2001-01-01 as epoch, Unix uses 1970-01-01.
const appleEpochOffset = 978307200

// DefaultAppleNotesDBPath returns the default path to the Apple Notes database.
func DefaultAppleNotesDBPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Group Containers", "group.com.apple.notes", "NoteStore.sqlite")
}

// OpenAppleNotesDB opens the Apple Notes SQLite database in read-only mode.
func OpenAppleNotesDB(ctx context.Context) (*AppleNotesDB, error) {
	return OpenAppleNotesDBAt(ctx, DefaultAppleNotesDBPath())
}

// OpenAppleNotesDBAt opens the Apple Notes SQLite database at a specific path.
func OpenAppleNotesDBAt(ctx context.Context, path string) (*AppleNotesDB, error) {
	// Open in read-only mode with URI format
	// modernc.org/sqlite uses different query params
	dsn := fmt.Sprintf("file:%s?mode=ro", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open Apple Notes database: %w", err)
	}

	// Test connection and get store UUID
	var storeUUID string
	err = db.QueryRowContext(ctx, "SELECT Z_UUID FROM Z_METADATA").Scan(&storeUUID)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to read Apple Notes metadata: %w", err)
	}

	return &AppleNotesDB{db: db, storeUUID: storeUUID}, nil
}

// Close closes the database connection.
func (adb *AppleNotesDB) Close() error {
	return adb.db.Close()
}

// buildNoteID constructs the x-coredata:// format note ID from a Z_PK.
func (adb *AppleNotesDB) buildNoteID(pk int64) string {
	return fmt.Sprintf("x-coredata://%s/ICNote/p%d", adb.storeUUID, pk)
}

// extractPKFromNoteID extracts the Z_PK from an x-coredata:// format note ID.
func extractPKFromNoteID(noteID string) (int64, error) {
	// Format: x-coredata://UUID/ICNote/p123
	re := regexp.MustCompile(`/ICNote/p(\d+)$`)
	matches := re.FindStringSubmatch(noteID)
	if len(matches) != 2 {
		return 0, fmt.Errorf("invalid note ID format: %s", noteID)
	}
	var pk int64
	_, err := fmt.Sscanf(matches[1], "%d", &pk)
	return pk, err
}

// FetchManifestFast retrieves note IDs and modification dates using SQLite.
// This is much faster than AppleScript (~15ms vs ~800ms).
func (adb *AppleNotesDB) FetchManifestFast(ctx context.Context) ([]ManifestEntry, error) {
	query := `
		SELECT
			n.Z_PK,
			n.ZMODIFICATIONDATE1
		FROM ZICCLOUDSYNCINGOBJECT n
		WHERE n.Z_ENT = 11
		AND n.ZMARKEDFORDELETION = 0
		AND n.ZMODIFICATIONDATE1 IS NOT NULL
	`

	rows, err := adb.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query notes: %w", err)
	}
	defer rows.Close()

	var entries []ManifestEntry
	for rows.Next() {
		var pk int64
		var modifiedRaw float64

		if err := rows.Scan(&pk, &modifiedRaw); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Convert Apple's Core Data timestamp to time.Time
		unixTimestamp := modifiedRaw + appleEpochOffset
		modifiedAt := time.Unix(int64(unixTimestamp), int64((unixTimestamp-float64(int64(unixTimestamp)))*1e9))

		entries = append(entries, ManifestEntry{
			ID:         adb.buildNoteID(pk),
			ModifiedAt: modifiedAt.UTC(),
		})
	}

	return entries, rows.Err()
}

// FetchInlineAttachments retrieves all tags and note links from Apple Notes.
// Returns a map keyed by note ID for easy lookup.
func (adb *AppleNotesDB) FetchInlineAttachments(ctx context.Context) (map[string][]InlineAttachment, error) {
	query := `
		SELECT
			ia.ZNOTE1 as note_pk,
			ia.ZALTTEXT,
			ia.ZTOKENCONTENTIDENTIFIER,
			ia.ZTYPEUTI1
		FROM ZICCLOUDSYNCINGOBJECT ia
		WHERE ia.Z_ENT = 8
		AND ia.ZNOTE1 IS NOT NULL
		AND ia.ZTYPEUTI1 IN (
			'com.apple.notes.inlinetextattachment.hashtag',
			'com.apple.notes.inlinetextattachment.link'
		)
	`

	rows, err := adb.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query inline attachments: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]InlineAttachment)

	for rows.Next() {
		var notePK int64
		var displayText, tokenContent, typeUTI sql.NullString

		if err := rows.Scan(&notePK, &displayText, &tokenContent, &typeUTI); err != nil {
			return nil, fmt.Errorf("failed to scan inline attachment: %w", err)
		}

		noteID := adb.buildNoteID(notePK)

		ia := InlineAttachment{
			NotePK:       notePK,
			NoteID:       noteID,
			DisplayText:  displayText.String,
			TokenContent: tokenContent.String,
		}

		// Classify the attachment type
		switch typeUTI.String {
		case "com.apple.notes.inlinetextattachment.hashtag":
			ia.Type = "tag"
		case "com.apple.notes.inlinetextattachment.link":
			ia.Type = "note_link"
		}

		result[noteID] = append(result[noteID], ia)
	}

	return result, rows.Err()
}

// FetchInlineAttachmentsForNotes retrieves inline attachments only for specific notes.
// More efficient when you only need data for a few notes.
func (adb *AppleNotesDB) FetchInlineAttachmentsForNotes(ctx context.Context, noteIDs []string) (map[string][]InlineAttachment, error) {
	if len(noteIDs) == 0 {
		return make(map[string][]InlineAttachment), nil
	}

	// Extract PKs from note IDs
	pks := make([]int64, 0, len(noteIDs))
	for _, noteID := range noteIDs {
		pk, err := extractPKFromNoteID(noteID)
		if err != nil {
			continue // Skip invalid IDs
		}
		pks = append(pks, pk)
	}

	if len(pks) == 0 {
		return make(map[string][]InlineAttachment), nil
	}

	// Build placeholders for IN clause
	placeholders := make([]string, len(pks))
	args := make([]any, len(pks))
	for i, pk := range pks {
		placeholders[i] = "?"
		args[i] = pk
	}

	query := fmt.Sprintf(`
		SELECT
			ia.ZNOTE1 as note_pk,
			ia.ZALTTEXT,
			ia.ZTOKENCONTENTIDENTIFIER,
			ia.ZTYPEUTI1
		FROM ZICCLOUDSYNCINGOBJECT ia
		WHERE ia.Z_ENT = 8
		AND ia.ZNOTE1 IN (%s)
		AND ia.ZTYPEUTI1 IN (
			'com.apple.notes.inlinetextattachment.hashtag',
			'com.apple.notes.inlinetextattachment.link'
		)
	`, strings.Join(placeholders, ","))

	rows, err := adb.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query inline attachments: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]InlineAttachment)

	for rows.Next() {
		var notePK int64
		var displayText, tokenContent, typeUTI sql.NullString

		if err := rows.Scan(&notePK, &displayText, &tokenContent, &typeUTI); err != nil {
			return nil, fmt.Errorf("failed to scan inline attachment: %w", err)
		}

		noteID := adb.buildNoteID(notePK)

		ia := InlineAttachment{
			NotePK:       notePK,
			NoteID:       noteID,
			DisplayText:  displayText.String,
			TokenContent: tokenContent.String,
		}

		switch typeUTI.String {
		case "com.apple.notes.inlinetextattachment.hashtag":
			ia.Type = "tag"
		case "com.apple.notes.inlinetextattachment.link":
			ia.Type = "note_link"
		}

		result[noteID] = append(result[noteID], ia)
	}

	return result, rows.Err()
}

// ExtractTags returns normalized tag names from inline attachments.
func ExtractTags(attachments []InlineAttachment) []string {
	seen := make(map[string]bool)
	var tags []string

	for _, ia := range attachments {
		if ia.Type != "tag" {
			continue
		}

		// TokenContent contains the normalized tag name (uppercase)
		// DisplayText contains the original with # prefix
		tag := strings.ToLower(strings.TrimSpace(ia.TokenContent))
		if tag == "" {
			// Fall back to display text
			tag = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ia.DisplayText), "#"))
		}

		if tag != "" && !seen[tag] {
			seen[tag] = true
			tags = append(tags, tag)
		}
	}

	return tags
}

// noteLinksGUIDRegex extracts the GUID from an applenotes:// URL.
var noteLinkGUIDRegex = regexp.MustCompile(`^applenotes:note/([a-fA-F0-9-]+)`)

// ExtractNoteLinks returns note link information from inline attachments.
// This is a standalone function as it doesn't require database access.
func ExtractNoteLinks(attachments []InlineAttachment) []NoteLink {
	var links []NoteLink

	for _, ia := range attachments {
		if ia.Type != "note_link" {
			continue
		}

		// TokenContent is like: applenotes:note/c50640fe-310b-4dd5-808f-e1428f3d8f60?ownerIdentifier=...
		matches := noteLinkGUIDRegex.FindStringSubmatch(ia.TokenContent)
		if len(matches) != 2 {
			continue
		}

		guid := strings.ToUpper(matches[1])

		links = append(links, NoteLink{
			TargetGUID:  guid,
			DisplayText: ia.DisplayText,
			// TargetNoteID will be resolved later when we have the full mapping
		})
	}

	return links
}

// ResolveNoteLinkTargets looks up the x-coredata:// IDs for note links by GUID.
func (adb *AppleNotesDB) ResolveNoteLinkTargets(ctx context.Context, links []NoteLink) ([]NoteLink, error) {
	if len(links) == 0 {
		return links, nil
	}

	// Collect unique GUIDs
	guids := make([]string, 0, len(links))
	seen := make(map[string]bool)
	for _, link := range links {
		if !seen[link.TargetGUID] {
			seen[link.TargetGUID] = true
			guids = append(guids, link.TargetGUID)
		}
	}

	// Build query
	placeholders := make([]string, len(guids))
	args := make([]any, len(guids))
	for i, guid := range guids {
		placeholders[i] = "?"
		args[i] = guid
	}

	query := fmt.Sprintf(`
		SELECT Z_PK, ZIDENTIFIER
		FROM ZICCLOUDSYNCINGOBJECT
		WHERE Z_ENT = 11 AND UPPER(ZIDENTIFIER) IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := adb.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve note links: %w", err)
	}
	defer rows.Close()

	// Build GUID -> note ID mapping
	guidToNoteID := make(map[string]string)
	for rows.Next() {
		var pk int64
		var identifier string
		if err := rows.Scan(&pk, &identifier); err != nil {
			return nil, err
		}
		guidToNoteID[strings.ToUpper(identifier)] = adb.buildNoteID(pk)
	}

	// Update links with resolved IDs
	resolved := make([]NoteLink, len(links))
	for i, link := range links {
		resolved[i] = link
		if noteID, ok := guidToNoteID[link.TargetGUID]; ok {
			resolved[i].TargetNoteID = noteID
		}
	}

	return resolved, rows.Err()
}
