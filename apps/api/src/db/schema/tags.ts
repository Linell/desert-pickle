import { sqliteTable, text, integer } from "drizzle-orm/sqlite-core";
import { entities } from "./entities.js";

/**
 * Tags can be applied to any entity.
 * Tags are stored normalized (lowercase).
 */
export const tags = sqliteTable("tags", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  entityId: text("entity_id")
    .notNull()
    .references(() => entities.id, { onDelete: "cascade" }),
  tag: text("tag").notNull(),
  source: text("source").notNull(), // 'auto' or 'manual'
  createdAt: text("created_at").notNull(),
});

export type Tag = typeof tags.$inferSelect;
export type NewTag = typeof tags.$inferInsert;
