/**
 * Tag Service
 *
 * Manages tags attached to entities.
 */

import { eq, and } from "drizzle-orm";
import { knowledgeDb } from "../db/knowledge";
import { tags, type Tag, type NewTag } from "../db/schema/tags";

function now(): string {
  return new Date().toISOString();
}

function normalizeTag(tag: string): string {
  return tag.toLowerCase().trim();
}

/**
 * Set auto-generated tags for an entity.
 * Replaces existing auto tags while preserving manual tags.
 */
export async function setAutoTags(
  entityId: string,
  newTags: string[]
): Promise<Tag[]> {
  const timestamp = now();
  const normalizedTags = [...new Set(newTags.map(normalizeTag))];

  // Remove existing auto tags
  await knowledgeDb
    .delete(tags)
    .where(and(eq(tags.entityId, entityId), eq(tags.source, "auto")));

  if (normalizedTags.length === 0) {
    return [];
  }

  // Insert new auto tags
  const newTagRecords: NewTag[] = normalizedTags.map((tag) => ({
    entityId,
    tag,
    source: "auto" as const,
    createdAt: timestamp,
  }));

  return knowledgeDb.insert(tags).values(newTagRecords).returning();
}
