package sync

import (
	"encoding/json"
	"time"

	"desert-pickle/internal/notes"
	"desert-pickle/internal/store"
)

// Diff represents the changes between Apple Notes and the database.
type Diff struct {
	ToFetch []string // IDs of new or updated notes to fetch
	Deleted []string // IDs of deleted notes
}

// ComputeDiff compares manifest entries against the database state.
// Returns IDs of notes that need full fetching and IDs of deleted notes.
func ComputeDiff(manifest []notes.ManifestEntry, dbManifests []store.NoteManifest) Diff {
	// Build maps for quick lookup
	dbByID := make(map[string]store.NoteManifest)
	for _, m := range dbManifests {
		// Only consider active (non-deleted) notes
		if m.DeletedAt == nil {
			dbByID[m.ID] = m
		}
	}

	manifestByID := make(map[string]notes.ManifestEntry)
	for _, e := range manifest {
		manifestByID[e.ID] = e
	}

	var diff Diff

	// Find created and updated notes
	for _, e := range manifest {
		dbNote, exists := dbByID[e.ID]
		if !exists {
			// New note - need to fetch
			diff.ToFetch = append(diff.ToFetch, e.ID)
		} else if e.ModifiedAt.After(dbNote.ModifiedAt) {
			// Updated note - need to fetch
			diff.ToFetch = append(diff.ToFetch, e.ID)
		}
	}

	// Find deleted notes (in DB but not in manifest)
	for id := range dbByID {
		if _, exists := manifestByID[id]; !exists {
			diff.Deleted = append(diff.Deleted, id)
		}
	}

	return diff
}

// ToStoreNote converts a notes.Note to a store.Note.
func ToStoreNote(n notes.Note, syncedAt time.Time) store.Note {
	// Collect attachment IDs for content hash
	attachmentIDs := make([]string, len(n.Attachments))
	for i, a := range n.Attachments {
		attachmentIDs[i] = a.ID
	}

	// Serialize tags to JSON
	var tagsJSON *string
	if len(n.Tags) > 0 {
		if data, err := json.Marshal(n.Tags); err == nil {
			s := string(data)
			tagsJSON = &s
		}
	}

	// Serialize note links to JSON
	var noteLinksJSON *string
	if len(n.NoteLinks) > 0 {
		if data, err := json.Marshal(n.NoteLinks); err == nil {
			s := string(data)
			noteLinksJSON = &s
		}
	}

	return store.Note{
		ID:                n.ID,
		Title:             n.Title,
		BodyHTML:          n.BodyHTML,
		BodyPlain:         n.BodyPlain,
		ContentHash:       store.ComputeContentHash(n.BodyHTML, attachmentIDs),
		FolderID:          n.FolderID,
		FolderName:        n.FolderName,
		Account:           n.Account,
		CreatedAt:         n.CreatedAt,
		ModifiedAt:        n.ModifiedAt,
		SyncedAt:          syncedAt,
		Shared:            n.Shared,
		PasswordProtected: n.PasswordProtected,
		Locked:            n.Locked,
		Tags:              tagsJSON,
		NoteLinks:         noteLinksJSON,
	}
}

// ToStoreAttachment converts a notes.Attachment to a store.Attachment.
func ToStoreAttachment(a notes.Attachment, noteID string, managedPath string, mimeType string, size int64, syncedAt time.Time) store.Attachment {
	return store.Attachment{
		ID:          a.ID,
		NoteID:      noteID,
		Name:        a.Name,
		ContentID:   a.ContentID,
		MimeType:    mimeType,
		Size:        size,
		SourcePath:  a.FilePath,
		ManagedPath: managedPath,
		CreatedAt:   a.CreatedAt,
		ModifiedAt:  a.ModifiedAt,
		SyncedAt:    syncedAt,
	}
}

// AttachmentDiff represents changes to a note's attachments.
// This is pure data that can be computed without side effects.
type AttachmentDiff struct {
	ToCreate []string // Attachment IDs that are new
	ToUpdate []string // Attachment IDs that have been modified
	ToDelete []string // Attachment IDs that were removed
}

// ComputeAttachmentDiff determines what attachments changed for a note.
// This is a pure function that can be easily unit tested.
//
// existing: map of attachment ID -> store.Attachment from database
// current: map of attachment ID -> notes.Attachment from Apple Notes
func ComputeAttachmentDiff(existing map[string]store.Attachment, current map[string]notes.Attachment) AttachmentDiff {
	var diff AttachmentDiff

	// Find new and updated attachments
	for id, curr := range current {
		if ex, exists := existing[id]; !exists {
			diff.ToCreate = append(diff.ToCreate, id)
		} else if curr.ModifiedAt.After(ex.ModifiedAt) {
			diff.ToUpdate = append(diff.ToUpdate, id)
		}
		// else: unchanged, nothing to do
	}

	// Find deleted attachments (in DB but not in current note)
	for id := range existing {
		if _, stillExists := current[id]; !stillExists {
			diff.ToDelete = append(diff.ToDelete, id)
		}
	}

	return diff
}

// BuildExistingAttachmentMap creates a map of attachment ID to store.Attachment.
func BuildExistingAttachmentMap(attachments []store.Attachment) map[string]store.Attachment {
	m := make(map[string]store.Attachment, len(attachments))
	for _, a := range attachments {
		m[a.ID] = a
	}
	return m
}

// BuildCurrentAttachmentMap creates a map of attachment ID to notes.Attachment.
func BuildCurrentAttachmentMap(attachments []notes.Attachment) map[string]notes.Attachment {
	m := make(map[string]notes.Attachment, len(attachments))
	for _, a := range attachments {
		m[a.ID] = a
	}
	return m
}

// BuildExistingNoteIDSet creates a set of existing (non-deleted) note IDs.
func BuildExistingNoteIDSet(manifests []store.NoteManifest) map[string]bool {
	result := make(map[string]bool, len(manifests))
	for _, m := range manifests {
		if m.DeletedAt == nil {
			result[m.ID] = true
		}
	}
	return result
}
