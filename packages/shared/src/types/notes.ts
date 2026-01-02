/**
 * Type definitions for the notes.db schema.
 * The API server has read-only access to this database.
 * Schema matches the Go daemon's migrations.
 */

/** A note from Apple Notes, synced by the Go daemon */
export interface Note {
  id: string;
  title: string;
  body_html: string | null;
  body_plain: string | null;
  content_hash: string | null;
  folder_id: string | null;
  folder_name: string | null;
  account: string | null;
  created_at: string | null;
  modified_at: string | null;
  synced_at: string | null;
  deleted_at: string | null;
  shared: number;
  password_protected: number;
  locked: number;
}

/** An attachment associated with a note */
export interface Attachment {
  id: string;
  note_id: string;
  name: string;
  content_id: string | null;
  mime_type: string | null;
  size: number | null;
  source_path: string | null;
  managed_path: string | null;
  created_at: string | null;
  modified_at: string | null;
  synced_at: string | null;
  deleted_at: string | null;
}

/** Sync operation log entry */
export interface SyncLog {
  id: number;
  started_at: string;
  completed_at: string | null;
  notes_added: number;
  notes_updated: number;
  notes_deleted: number;
  error: string | null;
}

/** Lightweight note manifest for diffing */
export interface NoteManifest {
  id: string;
  modified_at: string | null;
  deleted_at: string | null;
}

/** Lightweight attachment manifest for diffing */
export interface AttachmentManifest {
  id: string;
  note_id: string;
  modified_at: string | null;
  deleted_at: string | null;
}
