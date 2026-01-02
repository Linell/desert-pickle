import { sqliteTable, text, integer } from "drizzle-orm/sqlite-core";
import { entities } from "./entities.js";

/**
 * Links are edges connecting entities in the knowledge graph.
 *
 * Link types include:
 * - Content: 'mentions', 'references', 'belongs_to', 'related' (semantic similarity)
 * - Personal (from Self): 'spouse', 'parent', 'child', 'sibling', 'friend', 'coworker', 'boss'
 * - Inter-entity: 'knows', 'works_with', 'part_of'
 */
export const links = sqliteTable("links", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  fromEntityId: text("from_entity_id")
    .notNull()
    .references(() => entities.id, { onDelete: "cascade" }),
  toEntityId: text("to_entity_id")
    .notNull()
    .references(() => entities.id, { onDelete: "cascade" }),
  linkType: text("link_type").notNull(),
  source: text("source").notNull(), // 'auto' or 'manual'
  context: text("context"), // Text snippet where the link was detected
  strength: integer("strength"), // Optional: for weighted relationships
  createdAt: text("created_at").notNull(),
  updatedAt: text("updated_at").notNull(),
});

export type Link = typeof links.$inferSelect;
export type NewLink = typeof links.$inferInsert;
