package events

import "github.com/inngest/inngestgo"

// Event names
const (
	NoteCreated = "notes/note.created"
	NoteUpdated = "notes/note.updated"
	NoteDeleted = "notes/note.deleted"
	SyncTrigger = "notes/sync.trigger"

	AttachmentCreated = "notes/attachment.created"
	AttachmentUpdated = "notes/attachment.updated"
	AttachmentDeleted = "notes/attachment.deleted"

	// Write action events (triggers write handler)
	NoteCreate = "notes/note.create"
	NoteUpdate = "notes/note.update"
)

// NoteEvent is the payload for note lifecycle events.
// Events are lightweight notifications - tags and links are stored in the database.
type NoteEvent inngestgo.GenericEvent[NoteEventData]

type NoteEventData struct {
	NoteID   string `json:"note_id"`
	Title    string `json:"title"`
	FolderID string `json:"folder_id"`
	SyncID   string `json:"sync_id"`
}

// SyncTriggerEvent allows manual sync triggering via Inngest.
type SyncTriggerEvent inngestgo.GenericEvent[SyncTriggerData]

type SyncTriggerData struct {
	Reason string `json:"reason,omitempty"`
}

// AttachmentEvent is the payload for attachment lifecycle events.
type AttachmentEvent inngestgo.GenericEvent[AttachmentEventData]

type AttachmentEventData struct {
	AttachmentID string `json:"attachment_id"`
	NoteID       string `json:"note_id"`
	Filename     string `json:"filename"`
	ManagedPath  string `json:"managed_path"`
	SyncID       string `json:"sync_id"`
}

// NoteCreateEvent triggers note creation.
type NoteCreateEvent inngestgo.GenericEvent[NoteCreateData]

type NoteCreateData struct {
	Title    string `json:"title"`
	BodyHTML string `json:"body_html"`
	Folder   string `json:"folder,omitempty"`  // defaults to config write.default_folder
	Account  string `json:"account,omitempty"` // defaults to config write.default_account
}

// NoteUpdateEvent triggers note update.
type NoteUpdateEvent inngestgo.GenericEvent[NoteUpdateData]

type NoteUpdateData struct {
	NoteID    string `json:"note_id"`
	BodyHTML  string `json:"body_html"`
	Mode      string `json:"mode"`                // "replace" or "append"
	Separator string `json:"separator,omitempty"` // for append mode
}
