import { sqliteTable, text, integer, blob } from "drizzle-orm/sqlite-core";
import { entities } from "./entities.js";

/**
 * Vector embeddings for semantic search.
 * Uses libSQL's built-in vector support.
 * Model: text-embedding-3-small (1536 dimensions)
 */
export const embeddings = sqliteTable("embeddings", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  entityId: text("entity_id")
    .notNull()
    .references(() => entities.id, { onDelete: "cascade" }),
  model: text("model").notNull(), // e.g., 'text-embedding-3-small'
  dimensions: integer("dimensions").notNull(), // e.g., 1536
  vector: blob("vector", { mode: "buffer" }).notNull(), // Float32Array serialized
  contentHash: text("content_hash").notNull(), // To detect when re-embedding is needed
  createdAt: text("created_at").notNull(),
});

export type Embedding = typeof embeddings.$inferSelect;
export type NewEmbedding = typeof embeddings.$inferInsert;
