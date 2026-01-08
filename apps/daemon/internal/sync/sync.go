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
// Note: Tags and NoteLinks are stored in the database, not sent in events.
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
	log.Info("fetching manifest from Apple Notes (fast)")
	manifest, err := notes.FetchManifestFast(ctx)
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

	// Fetch inline attachments (tags and note links) for the changed notes
	inlineAttachments := fetchInlineAttachments(ctx, toFetch, log)

	// Attach tags and note links to each note (batched for efficiency)
	attachInlineDataBatched(ctx, fetchedNotes, inlineAttachments, log)

	for _, n := range fetchedNotes {
		processNote(ctx, db, fileStore, n, existingNoteIDs, syncedAt, log, emitter, result)
	}
}

// fetchInlineAttachments retrieves tags and note links from Apple Notes database.
func fetchInlineAttachments(ctx context.Context, noteIDs []string, log *slog.Logger) map[string][]notes.InlineAttachment {
	adb, err := notes.OpenAppleNotesDB(ctx)
	if err != nil {
		log.Warn("failed to open Apple Notes database for inline attachments", "error", err)
		return nil
	}
	defer adb.Close()

	attachments, err := adb.FetchInlineAttachmentsForNotes(ctx, noteIDs)
	if err != nil {
		log.Warn("failed to fetch inline attachments", "error", err)
		return nil
	}

	log.Info("fetched inline attachments", "notes_with_attachments", len(attachments))
	return attachments
}

// attachInlineDataBatched extracts tags and note links for all notes in a single pass.
// Opens the Apple Notes database once for resolving all note links.
func attachInlineDataBatched(ctx context.Context, fetchedNotes []notes.Note, inlineAttachments map[string][]notes.InlineAttachment, log *slog.Logger) {
	if inlineAttachments == nil {
		return
	}

	// First pass: extract tags and collect raw note links
	allRawLinks := make(map[string][]notes.NoteLink) // noteID -> raw links
	for i := range fetchedNotes {
		n := &fetchedNotes[i]
		attachments, ok := inlineAttachments[n.ID]
		if !ok || len(attachments) == 0 {
			continue
		}

		// Extract tags (no DB needed)
		n.Tags = notes.ExtractTags(attachments)

		// Extract raw note links (no DB needed)
		rawLinks := notes.ExtractNoteLinks(attachments)
		if len(rawLinks) > 0 {
			allRawLinks[n.ID] = rawLinks
		}
	}

	// If no note links to resolve, we're done
	if len(allRawLinks) == 0 {
		return
	}

	// Open database once to resolve all note links
	adb, err := notes.OpenAppleNotesDB(ctx)
	if err != nil {
		log.Warn("failed to open Apple Notes database for resolving links", "error", err)
		// Fall back to unresolved links
		for i := range fetchedNotes {
			if rawLinks, ok := allRawLinks[fetchedNotes[i].ID]; ok {
				fetchedNotes[i].NoteLinks = rawLinks
			}
		}
		return
	}
	defer adb.Close()

	// Collect all unique GUIDs across all notes
	allGUIDs := make(map[string]bool)
	for _, rawLinks := range allRawLinks {
		for _, link := range rawLinks {
			allGUIDs[link.TargetGUID] = true
		}
	}

	// Batch resolve all GUIDs to note IDs
	guidToNoteID := make(map[string]string)
	if len(allGUIDs) > 0 {
		guids := make([]string, 0, len(allGUIDs))
		for guid := range allGUIDs {
			guids = append(guids, guid)
		}

		// Use the database to resolve GUIDs
		resolved, err := adb.ResolveNoteLinkTargets(ctx, guidsToLinks(guids))
		if err != nil {
			log.Warn("failed to resolve note link targets", "error", err)
		} else {
			for _, link := range resolved {
				if link.TargetNoteID != "" {
					guidToNoteID[link.TargetGUID] = link.TargetNoteID
				}
			}
		}
	}

	// Second pass: attach resolved links to notes
	for i := range fetchedNotes {
		n := &fetchedNotes[i]
		rawLinks, ok := allRawLinks[n.ID]
		if !ok {
			continue
		}

		// Resolve the links using our cached mapping
		resolvedLinks := make([]notes.NoteLink, len(rawLinks))
		for j, link := range rawLinks {
			resolvedLinks[j] = link
			if noteID, ok := guidToNoteID[link.TargetGUID]; ok {
				resolvedLinks[j].TargetNoteID = noteID
			}
		}
		n.NoteLinks = resolvedLinks

		if len(n.Tags) > 0 || len(n.NoteLinks) > 0 {
			log.Debug("attached inline data", "note_id", n.ID, "tags", len(n.Tags), "links", len(n.NoteLinks))
		}
	}
}

// guidsToLinks converts a list of GUIDs to NoteLinks for resolution.
func guidsToLinks(guids []string) []notes.NoteLink {
	links := make([]notes.NoteLink, len(guids))
	for i, guid := range guids {
		links[i] = notes.NoteLink{TargetGUID: guid}
	}
	return links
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
// Note: Tags and NoteLinks are stored in the database, not sent in events.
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
