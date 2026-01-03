/**
 * Entity Service
 *
 * Manages entities in the knowledge graph.
 */

import { eq } from "drizzle-orm";
import { knowledgeDb } from "../db/knowledge";
import { entities, type Entity, type NewEntity } from "../db/schema/entities";

function now(): string {
  return new Date().toISOString();
}

/**
 * Upsert an entity for a note from notes.db.
 */
export async function upsertNoteEntity(note: {
  id: string;
  title: string;
  folderName?: string | null;
}): Promise<Entity> {
  const timestamp = now();
  const entityId = `note:${note.id}`;

  const existing = await knowledgeDb
    .select()
    .from(entities)
    .where(eq(entities.id, entityId))
    .limit(1);

  if (existing[0]) {
    await knowledgeDb
      .update(entities)
      .set({
        name: note.title,
        metadata: { folderName: note.folderName },
        updatedAt: timestamp,
      })
      .where(eq(entities.id, entityId));

    return {
      ...existing[0],
      name: note.title,
      metadata: { folderName: note.folderName },
      updatedAt: timestamp,
    };
  }

  const newEntity: NewEntity = {
    id: entityId,
    kind: "note",
    sourceId: note.id,
    sourceDb: "notes",
    name: note.title,
    metadata: { folderName: note.folderName },
    createdAt: timestamp,
    updatedAt: timestamp,
  };

  await knowledgeDb.insert(entities).values(newEntity);
  return newEntity as Entity;
}

/**
 * Soft-delete a note entity.
 */
export async function markNoteEntityDeleted(noteId: string): Promise<boolean> {
  const entityId = `note:${noteId}`;
  const timestamp = now();

  const result = await knowledgeDb
    .update(entities)
    .set({
      metadata: { deleted: true, deletedAt: timestamp },
      updatedAt: timestamp,
    })
    .where(eq(entities.id, entityId));

  return result.rowsAffected > 0;
}
