/**
 * Inngest Functions for Note Events
 *
 * These handlers process note events from the Go daemon and build the knowledge graph.
 * Pipeline: fetch note → upsert entity → generate embedding
 */

import { eq } from "drizzle-orm";
import { inngest } from "../client";
import { NOTE_EVENTS, ATTACHMENT_EVENTS } from "@desert-pickle/shared";
import { getNotesDb, notes as notesTable } from "../../db/notes";
import { upsertNoteEntity, markNoteEntityDeleted } from "../../services/entities";
import { getEmbeddingProvider, upsertEmbedding } from "../../services/embeddings";

/**
 * Shared pipeline for processing a note (create or update).
 */
async function processNote(
  noteId: string,
  step: Parameters<Parameters<typeof inngest.createFunction>[2]>[0]["step"]
) {
  // Step 1: Fetch note content from notes.db
  const note = await step.run("fetch-note", async () => {
    const notesDb = getNotesDb();
    const results = await notesDb
      .select()
      .from(notesTable)
      .where(eq(notesTable.id, noteId))
      .limit(1);

    const foundNote = results[0];
    if (!foundNote) {
      throw new Error(`Note not found: ${noteId}`);
    }
    return foundNote;
  });

  // Step 2: Upsert entity in knowledge.db
  const entity = await step.run("upsert-entity", async () => {
    return upsertNoteEntity({
      id: note.id,
      title: note.title,
      folderName: note.folderName,
    });
  });

  // Step 3: Generate and store embedding
  const embeddingResult = await step.run("generate-embedding", async () => {
    const provider = getEmbeddingProvider();
    const content = `${note.title}\n\n${note.bodyPlain || ""}`;
    const { vector, model, dimensions } = await provider.generateEmbedding(content);
    const { updated } = await upsertEmbedding(entity.id, vector, content, model);
    return { model, dimensions, updated };
  });

  return {
    noteId: note.id,
    entityId: entity.id,
    embedding: embeddingResult,
  };
}

/**
 * Process a newly created note.
 */
export const onNoteCreated = inngest.createFunction(
  { id: "on-note-created", retries: 3 },
  { event: NOTE_EVENTS.CREATED },
  async ({ event, step }) => {
    const result = await processNote(event.data.note_id, step);
    return { success: true, ...result };
  }
);

/**
 * Process an updated note.
 */
export const onNoteUpdated = inngest.createFunction(
  { id: "on-note-updated", retries: 3 },
  { event: NOTE_EVENTS.UPDATED },
  async ({ event, step }) => {
    const result = await processNote(event.data.note_id, step);
    return { success: true, ...result };
  }
);

/**
 * Process a deleted note.
 */
export const onNoteDeleted = inngest.createFunction(
  { id: "on-note-deleted", retries: 3 },
  { event: NOTE_EVENTS.DELETED },
  async ({ event, step }) => {
    const { note_id, title } = event.data;

    const deleted = await step.run("mark-deleted", async () => {
      return markNoteEntityDeleted(note_id);
    });

    return { success: true, noteId: note_id, title, deleted };
  }
);

/**
 * Process a new attachment.
 */
export const onAttachmentCreated = inngest.createFunction(
  { id: "on-attachment-created", retries: 3 },
  { event: ATTACHMENT_EVENTS.CREATED },
  async ({ event }) => {
    // TODO: Process attachment (OCR for images, text extraction for PDFs)
    return {
      success: true,
      attachmentId: event.data.attachment_id,
      noteId: event.data.note_id,
    };
  }
);
