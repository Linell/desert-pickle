import { createClient } from "@libsql/client";
import { drizzle } from "drizzle-orm/libsql";
import { sqliteTable, text, integer } from "drizzle-orm/sqlite-core";
import { paths } from "../env";

/**
 * Read-only schema definitions for notes.db
 * These match the Go daemon's migrations.
 */
export const notes = sqliteTable("notes", {
  id: text("id").primaryKey(),
  title: text("title").notNull(),
  bodyHtml: text("body_html"),
  bodyPlain: text("body_plain"),
  contentHash: text("content_hash"),
  folderId: text("folder_id"),
  folderName: text("folder_name"),
  account: text("account"),
  createdAt: text("created_at"),
  modifiedAt: text("modified_at"),
  syncedAt: text("synced_at"),
  deletedAt: text("deleted_at"),
  shared: integer("shared").default(0),
  passwordProtected: integer("password_protected").default(0),
  locked: integer("locked").default(0),
  tags: text("tags"), // JSON array of tag strings
  noteLinks: text("note_links"), // JSON array of note link objects
});

export const attachments = sqliteTable("attachments", {
  id: text("id").primaryKey(),
  noteId: text("note_id").notNull(),
  name: text("name").notNull(),
  contentId: text("content_id"),
  mimeType: text("mime_type"),
  size: integer("size"),
  sourcePath: text("source_path"),
  managedPath: text("managed_path"),
  createdAt: text("created_at"),
  modifiedAt: text("modified_at"),
  syncedAt: text("synced_at"),
  deletedAt: text("deleted_at"),
});

const notesSchema = { notes, attachments };

/**
 * Create a read-only connection to notes.db
 * This is opened lazily since notes.db may not exist until the Go daemon runs.
 */
let _notesDb: ReturnType<typeof drizzle<typeof notesSchema>> | null = null;

export function getNotesDb() {
  if (_notesDb === null) {
    // Note: libsql doesn't support ?mode=ro, but we only read from this db
    const client = createClient({
      url: `file:${paths.notesDb}`,
    });
    _notesDb = drizzle(client, { schema: notesSchema });
  }
  return _notesDb;
}

export type NotesDb = ReturnType<typeof getNotesDb>;
