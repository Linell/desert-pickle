/**
 * Link Service
 *
 * Manages links between entities in the knowledge graph.
 */

import { eq, and } from "drizzle-orm";
import { knowledgeDb } from "../db/knowledge";
import { links, type Link, type NewLink } from "../db/schema/links";

function now(): string {
  return new Date().toISOString();
}

/**
 * Set auto-generated links from an entity.
 * Replaces existing auto links from this entity while preserving manual links.
 */
export async function setAutoLinksFrom(
  fromEntityId: string,
  newLinks: Array<{
    toEntityId: string;
    linkType: string;
    context?: string;
  }>
): Promise<Link[]> {
  const timestamp = now();

  // Remove existing auto links from this entity
  await knowledgeDb
    .delete(links)
    .where(and(eq(links.fromEntityId, fromEntityId), eq(links.source, "auto")));

  if (newLinks.length === 0) {
    return [];
  }

  // Deduplicate by toEntityId + linkType
  const seen = new Set<string>();
  const uniqueLinks = newLinks.filter((link) => {
    const key = `${link.toEntityId}:${link.linkType}`;
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });

  // Insert new auto links
  const newLinkRecords: NewLink[] = uniqueLinks.map((link) => ({
    fromEntityId,
    toEntityId: link.toEntityId,
    linkType: link.linkType,
    source: "auto" as const,
    context: link.context ?? null,
    createdAt: timestamp,
    updatedAt: timestamp,
  }));

  return knowledgeDb.insert(links).values(newLinkRecords).returning();
}

/**
 * Create a single link if it doesn't exist.
 */
export async function createLinkIfNotExists(
  fromEntityId: string,
  toEntityId: string,
  linkType: string,
  source: "auto" | "manual" = "auto",
  context?: string
): Promise<Link | null> {
  const timestamp = now();

  // Check if link already exists
  const existing = await knowledgeDb
    .select()
    .from(links)
    .where(
      and(
        eq(links.fromEntityId, fromEntityId),
        eq(links.toEntityId, toEntityId),
        eq(links.linkType, linkType)
      )
    )
    .limit(1);

  if (existing[0]) {
    return null; // Already exists
  }

  const newLink: NewLink = {
    fromEntityId,
    toEntityId,
    linkType,
    source,
    context: context ?? null,
    createdAt: timestamp,
    updatedAt: timestamp,
  };

  const result = await knowledgeDb
    .insert(links)
    .values(newLink)
    .returning();

  return result[0] ?? null;
}

/**
 * Get all links from an entity.
 */
export async function getLinksFrom(entityId: string): Promise<Link[]> {
  return knowledgeDb
    .select()
    .from(links)
    .where(eq(links.fromEntityId, entityId));
}

/**
 * Get all links to an entity.
 */
export async function getLinksTo(entityId: string): Promise<Link[]> {
  return knowledgeDb
    .select()
    .from(links)
    .where(eq(links.toEntityId, entityId));
}
