/**
 * Inngest Functions for Note Events
 *
 * These handlers process note events from the Go daemon and build the knowledge graph.
 * Pipeline: upsert entity → generate embedding → process tags/links
 *
 * IMPORTANT: Steps return minimal data to avoid Inngest payload size limits.
 * Each step fetches what it needs from the database.
 */

import { eq } from "drizzle-orm";
import { inngest } from "../client";
import { NOTE_EVENTS, ATTACHMENT_EVENTS } from "@desert-pickle/shared";
import { getNotesDb, notes as notesTable } from "../../db/notes";
import { upsertNoteEntity, markNoteEntityDeleted } from "../../services/entities";
import { getEmbeddingProvider, upsertEmbedding } from "../../services/embeddings";
import { setAutoTags } from "../../services/tags";
import { setAutoLinksFrom } from "../../services/links";

/**
 * Helper to fetch a note from notes.db.
 * Used within steps - not as a step itself to avoid large payloads.
 */
async function fetchNote(noteId: string) {
  const notesDb = getNotesDb();
  const results = await notesDb
    .select()
    .from(notesTable)
    .where(eq(notesTable.id, noteId))
    .limit(1);

  const note = results[0];
  if (!note) {
    throw new Error(`Note not found: ${noteId}`);
  }
  return note;
}

/**
 * Shared pipeline for processing a note (create or update).
 * Each step is independent and fetches its own data to keep payloads minimal.
 */
async function processNote(
  noteId: string,
  step: Parameters<Parameters<typeof inngest.createFunction>[2]>[0]["step"]
) {
  // Step 1: Upsert entity in knowledge.db
  // Returns only the entity ID to keep payload small
  const entityId = await step.run("upsert-entity", async () => {
    const note = await fetchNote(noteId);
    const entity = await upsertNoteEntity({
      id: note.id,
      title: note.title,
      folderName: note.folderName,
    });
    return entity.id;
  });

  // Step 2: Generate and store embedding
  // Fetches note content fresh, returns only metadata
  await step.run("generate-embedding", async () => {
    const note = await fetchNote(noteId);
    const provider = getEmbeddingProvider();
    const content = `${note.title}\n\n${note.bodyPlain || ""}`;
    const { vector, model } = await provider.generateEmbedding(content);
    await upsertEmbedding(entityId, vector, content, model);
    return { model }; // Minimal return - just confirmation
  });

  // Step 3: Process tags from notes.db
  // Tags are stored in notes.db by the daemon
  const tagsCount = await step.run("process-tags", async () => {
    const note = await fetchNote(noteId);
    const tags: string[] = note.tags ? JSON.parse(note.tags) : [];
    if (tags.length === 0) {
      return 0;
    }
    const created = await setAutoTags(entityId, tags);
    return created.length;
  });

  // Step 4: Process note links from notes.db
  // Note links are stored in notes.db by the daemon
  const linksCount = await step.run("process-note-links", async () => {
    const note = await fetchNote(noteId);
    const noteLinks: Array<{
      target_note_id: string;
      display_text: string;
    }> = note.noteLinks ? JSON.parse(note.noteLinks) : [];

    if (noteLinks.length === 0) {
      return 0;
    }

    // Convert note links to knowledge graph links
    const linkData = noteLinks
      .filter((link) => link.target_note_id)
      .map((link) => ({
        toEntityId: `note:${link.target_note_id}`,
        linkType: "references",
        context: link.display_text,
      }));

    if (linkData.length === 0) {
      return 0;
    }

    const created = await setAutoLinksFrom(entityId, linkData);
    return created.length;
  });

  return { noteId, entityId, tagsCount, linksCount };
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
