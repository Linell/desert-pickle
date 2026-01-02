package sync

import (
	"context"
	"log/slog"
	"time"

	"desert-pickle/internal/files"
	"desert-pickle/internal/notes"
	"desert-pickle/internal/store"
)

// Result contains the outcome of a sync operation.
type Result struct {
	SyncID             string `json:"sync_id"`
	NotesCreated       int    `json:"notes_created"`
	NotesUpdated       int    `json:"notes_updated"`
	NotesDeleted       int    `json:"notes_deleted"`
	AttachmentsCreated int    `json:"attachments_created"`
	AttachmentsUpdated int    `json:"attachments_updated"`
	AttachmentsDeleted int    `json:"attachments_deleted"`
}

// NoteChange represents a single note change for event emission.
type NoteChange struct {
	ID       string
	Title    string
	FolderID string
}

// AttachmentChange represents an attachment change for event emission.
type AttachmentChange struct {
	ID          string
	NoteID      string
	Filename    string
	ManagedPath string
}

// EventEmitter is called for each change during sync.
type EventEmitter func(ctx context.Context, eventType string, change any) error

// Run performs a full sync operation using two-phase approach.
// Phase 1: Fetch manifest (IDs + modification dates only)
// Phase 2: Fetch full content only for changed notes
func Run(ctx context.Context, db *store.DB, fileStore *files.Store, syncID string, emitter EventEmitter) (*Result, error) {
	log := slog.With("sync_id", syncID)
	syncedAt := time.Now().UTC()

	// Start sync log
	syncLogID, err := db.StartSyncLog(ctx)
	if err != nil {
		log.Warn("failed to start sync log", "error", err)
	}

	result := &Result{SyncID: syncID}

	// Phase 1: Fetch manifests and compute diff
	diff, existingNoteIDs, err := fetchAndComputeDiff(ctx, db, log)
	if err != nil {
		finishSyncLog(ctx, db, syncLogID, result, err)
		return nil, err
	}

	// Phase 2: Process changed notes
	processChangedNotes(ctx, db, fileStore, diff.ToFetch, existingNoteIDs, syncedAt, log, emitter, result)

	// Phase 3: Process deleted notes
	processDeletedNotes(ctx, db, fileStore, diff.Deleted, syncedAt, log, emitter, result)

	finishSyncLog(ctx, db, syncLogID, result, nil)

	log.Info("sync completed",
		"created", result.NotesCreated,
		"updated", result.NotesUpdated,
		"deleted", result.NotesDeleted,
		"attachments_created", result.AttachmentsCreated,
		"attachments_updated", result.AttachmentsUpdated,
		"attachments_deleted", result.AttachmentsDeleted,
	)

	return result, nil
}

// fetchAndComputeDiff fetches manifests from Apple Notes and DB, then computes the diff.
// Returns the diff and a set of existing note IDs.
func fetchAndComputeDiff(ctx context.Context, db *store.DB, log *slog.Logger) (Diff, map[string]bool, error) {
	log.Info("fetching manifest from Apple Notes")
	manifest, err := notes.FetchManifest(ctx)
	if err != nil {
		return Diff{}, nil, err
	}
	log.Info("fetched manifest", "count", len(manifest))

	dbManifests, err := db.GetAllNoteManifests(ctx)
	if err != nil {
		return Diff{}, nil, err
	}

	diff := ComputeDiff(manifest, dbManifests)
	log.Info("computed diff", "to_fetch", len(diff.ToFetch), "deleted", len(diff.Deleted))

	existingNoteIDs := BuildExistingNoteIDSet(dbManifests)

	return diff, existingNoteIDs, nil
}

// processChangedNotes fetches and upserts changed notes, updating the result.
func processChangedNotes(
	ctx context.Context,
	db *store.DB,
	fileStore *files.Store,
	toFetch []string,
	existingNoteIDs map[string]bool,
	syncedAt time.Time,
	log *slog.Logger,
	emitter EventEmitter,
	result *Result,
) {
	if len(toFetch) == 0 {
		return
	}

	log.Info("fetching changed notes", "count", len(toFetch))
	fetchedNotes, err := notes.FetchByIDs(ctx, toFetch)
	if err != nil {
		log.Error("failed to fetch notes", "error", err)
		return
	}
	log.Info("fetched notes", "count", len(fetchedNotes))

	for _, n := range fetchedNotes {
		processNote(ctx, db, fileStore, n, existingNoteIDs, syncedAt, log, emitter, result)
	}
}

// attachmentFileOp represents a file operation to perform after transaction.
type attachmentFileOp struct {
	id          string
	noteID      string
	name        string
	managedPath string
	toDelete    bool // true for delete, false for copy result
}

// processNote handles a single note: upsert, attachments, and event emission.
// Uses a per-note transaction for atomicity.
func processNote(
	ctx context.Context,
	db *store.DB,
	fileStore *files.Store,
	n notes.Note,
	existingNoteIDs map[string]bool,
	syncedAt time.Time,
	log *slog.Logger,
	emitter EventEmitter,
	result *Result,
) {
	isNew := !existingNoteIDs[n.ID]

	// Get existing attachments from DB (before transaction)
	existingAttachments, err := db.GetAttachmentsByNoteID(ctx, n.ID)
	if err != nil {
		log.Error("failed to get existing attachments", "note_id", n.ID, "error", err)
		return
	}

	// Build maps for diff computation
	existingByID := BuildExistingAttachmentMap(existingAttachments)
	currentByID := BuildCurrentAttachmentMap(n.Attachments)

	// Compute what changed (pure logic)
	attachDiff := ComputeAttachmentDiff(existingByID, currentByID)

	// Copy files for new/updated attachments BEFORE transaction
	// This is safe because file copies are idempotent
	attachmentData := make(map[string]struct {
		managedPath string
		size        int64
		mimeType    string
	})
	for _, a := range n.Attachments {
		isNewAttach := contains(attachDiff.ToCreate, a.ID)
		isUpdated := contains(attachDiff.ToUpdate, a.ID)

		if isNewAttach || isUpdated {
			managedPath, size, mimeType := copyAttachmentFile(fileStore, n.ID, a, log)
			attachmentData[a.ID] = struct {
				managedPath string
				size        int64
				mimeType    string
			}{managedPath, size, mimeType}
		}
	}

	// Track attachment stats and events for after commit
	var attachCreated, attachUpdated, attachDeleted int
	var attachmentEvents []struct {
		eventType   string
		id          string
		noteID      string
		name        string
		managedPath string
	}
	var filesToDelete []struct {
		id          string
		managedPath string
	}

	// Execute all DB operations in a transaction
	err = db.WithTx(ctx, func(tx *store.Tx) error {
		// Upsert the note
		storeNote := ToStoreNote(n, syncedAt)
		if err := tx.UpsertNote(ctx, &storeNote); err != nil {
			return err
		}

		// Process attachments within the transaction
		for _, a := range n.Attachments {
			isNewAttach := contains(attachDiff.ToCreate, a.ID)
			isUpdatedAttach := contains(attachDiff.ToUpdate, a.ID)

			var storeAttachment store.Attachment
			if isNewAttach || isUpdatedAttach {
				// Use the file data we copied earlier
				data := attachmentData[a.ID]
				storeAttachment = ToStoreAttachment(a, n.ID, data.managedPath, data.mimeType, data.size, syncedAt)

				if isNewAttach {
					attachCreated++
					attachmentEvents = append(attachmentEvents, struct {
						eventType   string
						id          string
						noteID      string
						name        string
						managedPath string
					}{"attachment_created", a.ID, n.ID, a.Name, data.managedPath})
				} else {
					attachUpdated++
					attachmentEvents = append(attachmentEvents, struct {
						eventType   string
						id          string
						noteID      string
						name        string
						managedPath string
					}{"attachment_updated", a.ID, n.ID, a.Name, data.managedPath})
				}
			} else {
				// Unchanged - preserve existing data, just update synced_at
				existing := existingByID[a.ID]
				storeAttachment = ToStoreAttachment(a, n.ID, existing.ManagedPath, existing.MimeType, existing.Size, syncedAt)
			}

			if err := tx.UpsertAttachment(ctx, &storeAttachment); err != nil {
				return err
			}
		}

		// Soft-delete removed attachments
		for _, id := range attachDiff.ToDelete {
			existing := existingByID[id]
			if err := tx.SoftDeleteAttachment(ctx, id, syncedAt); err != nil {
				return err
			}
			attachDeleted++
			attachmentEvents = append(attachmentEvents, struct {
				eventType   string
				id          string
				noteID      string
				name        string
				managedPath string
			}{"attachment_deleted", id, n.ID, existing.Name, existing.ManagedPath})
			filesToDelete = append(filesToDelete, struct {
				id          string
				managedPath string
			}{id, existing.ManagedPath})
		}

		return nil
	})

	if err != nil {
		log.Error("failed to sync note", "note_id", n.ID, "error", err)
		return
	}

	// Transaction committed successfully - now do file cleanup OUTSIDE transaction
	for _, f := range filesToDelete {
		if fileStore != nil && f.managedPath != "" {
			if err := fileStore.DeleteAttachment(f.managedPath); err != nil {
				log.Warn("failed to delete attachment file", "attachment_id", f.id, "error", err)
			}
		}
	}

	// Update result counts
	result.AttachmentsCreated += attachCreated
	result.AttachmentsUpdated += attachUpdated
	result.AttachmentsDeleted += attachDeleted

	// Emit events only after transaction commits successfully
	if isNew {
		result.NotesCreated++
		emitNoteEvent(ctx, emitter, "created", n, log)
	} else {
		result.NotesUpdated++
		emitNoteEvent(ctx, emitter, "updated", n, log)
	}

	for _, e := range attachmentEvents {
		emitAttachmentEvent(ctx, emitter, e.eventType, e.id, e.noteID, e.name, e.managedPath, log)
	}
}

// processDeletedNotes soft-deletes notes and their attachments.
func processDeletedNotes(
	ctx context.Context,
	db *store.DB,
	fileStore *files.Store,
	deleted []string,
	syncedAt time.Time,
	log *slog.Logger,
	emitter EventEmitter,
	result *Result,
) {
	for _, id := range deleted {
		processDeletedNote(ctx, db, fileStore, id, syncedAt, log, emitter, result)
	}
}

// processDeletedNote handles a single deleted note.
// Uses a transaction to atomically delete the note and its attachments.
func processDeletedNote(
	ctx context.Context,
	db *store.DB,
	fileStore *files.Store,
	noteID string,
	syncedAt time.Time,
	log *slog.Logger,
	emitter EventEmitter,
	result *Result,
) {
	// Get note and attachments before transaction
	note, err := db.GetNote(ctx, noteID)
	if err != nil {
		log.Error("failed to get note for deletion", "note_id", noteID, "error", err)
		return
	}

	attachments, err := db.GetAttachmentsByNoteID(ctx, noteID)
	if err != nil {
		log.Error("failed to get attachments for deleted note", "note_id", noteID, "error", err)
		// Continue with note deletion even if we can't get attachments
		attachments = nil
	}

	// Collect events to emit after transaction
	var attachmentEvents []struct {
		id          string
		name        string
		managedPath string
	}

	// Execute deletion in a transaction
	err = db.WithTx(ctx, func(tx *store.Tx) error {
		// Soft-delete all attachments
		for _, a := range attachments {
			if err := tx.SoftDeleteAttachment(ctx, a.ID, syncedAt); err != nil {
				return err
			}
			attachmentEvents = append(attachmentEvents, struct {
				id          string
				name        string
				managedPath string
			}{a.ID, a.Name, a.ManagedPath})
		}

		// Soft-delete the note
		return tx.SoftDeleteNote(ctx, noteID, syncedAt)
	})

	if err != nil {
		log.Error("failed to delete note", "note_id", noteID, "error", err)
		return
	}

	// Transaction committed - now delete files OUTSIDE transaction
	if fileStore != nil {
		if err := fileStore.DeleteNoteAttachments(noteID); err != nil {
			log.Warn("failed to delete attachment files", "note_id", noteID, "error", err)
		}
	}

	// Update counts and emit events
	result.NotesDeleted++
	result.AttachmentsDeleted += len(attachmentEvents)

	emitNoteEvent(ctx, emitter, "deleted", notes.Note{ID: noteID, Title: note.Title, FolderID: note.FolderID}, log)
	for _, e := range attachmentEvents {
		emitAttachmentEvent(ctx, emitter, "attachment_deleted", e.id, noteID, e.name, e.managedPath, log)
	}
}

// copyAttachmentFile copies an attachment file to managed storage.
func copyAttachmentFile(fileStore *files.Store, noteID string, a notes.Attachment, log *slog.Logger) (managedPath string, size int64, mimeType string) {
	if fileStore == nil || a.FilePath == "" {
		return "", 0, ""
	}

	var err error
	managedPath, size, err = fileStore.CopyAttachment(noteID, a.ContentID, a.Name, a.FilePath)
	if err != nil {
		log.Warn("failed to copy attachment", "attachment_id", a.ID, "error", err)
		return "", 0, ""
	}

	if managedPath != "" {
		mimeType = files.DetectMimeType(managedPath)
	}

	return managedPath, size, mimeType
}

// emitNoteEvent emits a note change event.
func emitNoteEvent(ctx context.Context, emitter EventEmitter, eventType string, n notes.Note, log *slog.Logger) {
	if emitter == nil {
		return
	}
	if err := emitter(ctx, eventType, NoteChange{
		ID:       n.ID,
		Title:    n.Title,
		FolderID: n.FolderID,
	}); err != nil {
		log.Error("failed to emit note event", "event_type", eventType, "note_id", n.ID, "error", err)
	}
}

// emitAttachmentEvent emits an attachment change event.
func emitAttachmentEvent(ctx context.Context, emitter EventEmitter, eventType, attachmentID, noteID, filename, managedPath string, log *slog.Logger) {
	if emitter == nil {
		return
	}
	if err := emitter(ctx, eventType, AttachmentChange{
		ID:          attachmentID,
		NoteID:      noteID,
		Filename:    filename,
		ManagedPath: managedPath,
	}); err != nil {
		log.Error("failed to emit attachment event", "event_type", eventType, "attachment_id", attachmentID, "error", err)
	}
}

// contains checks if a slice contains a string.
func contains(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

func finishSyncLog(ctx context.Context, db *store.DB, id int64, result *Result, syncErr error) {
	if id == 0 {
		return
	}
	_ = db.CompleteSyncLog(ctx, id, result.NotesCreated, result.NotesUpdated, result.NotesDeleted, syncErr)
}
