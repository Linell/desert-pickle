import { sqliteTable, text, integer } from "drizzle-orm/sqlite-core";

/**
 * Entities are nodes in the knowledge graph.
 *
 * Two types:
 * - Source-backed: References to notes.db/calendar.db items (kind: 'note', 'event')
 * - Derived: Extracted from content (kind: 'person', 'project', 'place', 'concept')
 */
export const entities = sqliteTable("entities", {
  id: text("id").primaryKey(),
  kind: text("kind").notNull(), // 'note', 'person', 'project', 'place', 'concept', etc.
  sourceId: text("source_id"), // ID in source database (for source-backed entities)
  sourceDb: text("source_db"), // 'notes', 'calendar', etc.
  name: text("name").notNull(),
  description: text("description"),
  metadata: text("metadata", { mode: "json" }).$type<Record<string, unknown>>(),
  createdAt: text("created_at").notNull(),
  updatedAt: text("updated_at").notNull(),
});

/**
 * Entity aliases are name variants (nicknames, abbreviations, former names).
 * Each alias resolves to exactly one entity.
 * Relationship terms like "wife" are NOT aliases—they're links.
 */
export const entityAliases = sqliteTable("entity_aliases", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  entityId: text("entity_id")
    .notNull()
    .references(() => entities.id, { onDelete: "cascade" }),
  alias: text("alias").notNull(),
  createdAt: text("created_at").notNull(),
});

export type Entity = typeof entities.$inferSelect;
export type NewEntity = typeof entities.$inferInsert;
export type EntityAlias = typeof entityAliases.$inferSelect;
export type NewEntityAlias = typeof entityAliases.$inferInsert;
