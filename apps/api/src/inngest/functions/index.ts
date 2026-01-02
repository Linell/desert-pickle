import { inngest } from "../client.js";
import { NOTE_EVENTS, ATTACHMENT_EVENTS } from "@desert-pickle/shared";

/**
 * Inngest functions for processing note events from the Go daemon.
 * These handlers receive events emitted by desert-pickle-daemon and
 * will eventually build the knowledge graph.
 */

export const onNoteCreated = inngest.createFunction(
  { id: "on-note-created" },
  { event: NOTE_EVENTS.CREATED },
  async ({ event, step }) => {
    const { note_id, title, folder_id, sync_id } = event.data;

    console.log("[api] Note created event received", {
      note_id,
      title,
      folder_id,
      sync_id,
    });

    await step.run("process-new-note", async () => {
      // TODO: Upsert entity in knowledge.db
      // TODO: Auto-tag note
      // TODO: Generate embedding
      // TODO: Extract entities (people, places, projects)
      console.log("[api] Processing new note:", title);
      return { processed: true };
    });

    return { success: true, note_id };
  }
);

export const onNoteUpdated = inngest.createFunction(
  { id: "on-note-updated" },
  { event: NOTE_EVENTS.UPDATED },
  async ({ event, step }) => {
    const { note_id, title, folder_id, sync_id } = event.data;

    console.log("[api] Note updated event received", {
      note_id,
      title,
      folder_id,
      sync_id,
    });

    await step.run("process-updated-note", async () => {
      // TODO: Update entity in knowledge.db
      // TODO: Re-tag if content changed significantly
      // TODO: Re-generate embedding
      // TODO: Re-extract entities
      console.log("[api] Processing updated note:", title);
      return { processed: true };
    });

    return { success: true, note_id };
  }
);

export const onNoteDeleted = inngest.createFunction(
  { id: "on-note-deleted" },
  { event: NOTE_EVENTS.DELETED },
  async ({ event, step }) => {
    const { note_id, title, sync_id } = event.data;

    console.log("[api] Note deleted event received", {
      note_id,
      title,
      sync_id,
    });

    await step.run("process-deleted-note", async () => {
      // TODO: Soft-delete entity in knowledge.db
      // TODO: Update links referencing this note
      console.log("[api] Processing deleted note:", title);
      return { processed: true };
    });

    return { success: true, note_id };
  }
);

export const onAttachmentCreated = inngest.createFunction(
  { id: "on-attachment-created" },
  { event: ATTACHMENT_EVENTS.CREATED },
  async ({ event }) => {
    const { attachment_id, note_id, filename } = event.data;

    console.log("[api] Attachment created event received", {
      attachment_id,
      note_id,
      filename,
    });

    // TODO: Process attachment (OCR for images, etc.)
    return { success: true, attachment_id };
  }
);

export const functions = [
  onNoteCreated,
  onNoteUpdated,
  onNoteDeleted,
  onAttachmentCreated,
];
