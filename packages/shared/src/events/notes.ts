/**
 * Event names and types for Apple Notes daemon events.
 * These match the Go daemon's event definitions in events/events.go
 */

// Event name constants
export const NOTE_EVENTS = {
  // Lifecycle events (emitted by sync)
  CREATED: "notes/note.created",
  UPDATED: "notes/note.updated",
  DELETED: "notes/note.deleted",

  // Action events (triggers write operations)
  CREATE: "notes/note.create",
  UPDATE: "notes/note.update",

  // Sync control
  SYNC_TRIGGER: "notes/sync.trigger",
} as const;

export const ATTACHMENT_EVENTS = {
  CREATED: "notes/attachment.created",
  UPDATED: "notes/attachment.updated",
  DELETED: "notes/attachment.deleted",
} as const;

// Event data types

/** Represents a link from one note to another */
export interface NoteLink {
  target_note_id: string; // x-coredata:// format ID of target note
  target_guid: string; // UUID of target note
  display_text: string; // How the link appears in the note
}

/**
 * Payload for note lifecycle events (created, updated, deleted).
 * Note: Tags and note links are stored in notes.db, not sent in events.
 * Use the notes database to retrieve tags/links after receiving events.
 */
export interface NoteEventData {
  note_id: string;
  title: string;
  folder_id: string;
  sync_id: string;
}

/** Payload for attachment lifecycle events */
export interface AttachmentEventData {
  attachment_id: string;
  note_id: string;
  filename: string;
  managed_path: string;
  sync_id: string;
}

/** Payload for triggering a manual sync */
export interface SyncTriggerData {
  reason?: string;
}

/** Payload for creating a new note */
export interface NoteCreateData {
  title: string;
  body_html: string;
  folder?: string;
  account?: string;
}

/** Payload for updating an existing note */
export interface NoteUpdateData {
  note_id: string;
  body_html: string;
  mode: "replace" | "append";
  separator?: string;
}

// Full event types with name discrimination

export interface NoteCreatedEvent {
  name: typeof NOTE_EVENTS.CREATED;
  data: NoteEventData;
}

export interface NoteUpdatedEvent {
  name: typeof NOTE_EVENTS.UPDATED;
  data: NoteEventData;
}

export interface NoteDeletedEvent {
  name: typeof NOTE_EVENTS.DELETED;
  data: NoteEventData;
}

export interface AttachmentCreatedEvent {
  name: typeof ATTACHMENT_EVENTS.CREATED;
  data: AttachmentEventData;
}

export interface AttachmentUpdatedEvent {
  name: typeof ATTACHMENT_EVENTS.UPDATED;
  data: AttachmentEventData;
}

export interface AttachmentDeletedEvent {
  name: typeof ATTACHMENT_EVENTS.DELETED;
  data: AttachmentEventData;
}

export interface SyncTriggerEvent {
  name: typeof NOTE_EVENTS.SYNC_TRIGGER;
  data: SyncTriggerData;
}

export interface NoteCreateEvent {
  name: typeof NOTE_EVENTS.CREATE;
  data: NoteCreateData;
}

export interface NoteUpdateEvent {
  name: typeof NOTE_EVENTS.UPDATE;
  data: NoteUpdateData;
}

/** Union of all note-related events */
export type NoteEvent =
  | NoteCreatedEvent
  | NoteUpdatedEvent
  | NoteDeletedEvent
  | AttachmentCreatedEvent
  | AttachmentUpdatedEvent
  | AttachmentDeletedEvent
  | SyncTriggerEvent
  | NoteCreateEvent
  | NoteUpdateEvent;
