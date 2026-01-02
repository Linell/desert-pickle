import { sqliteTable, text, integer, primaryKey } from "drizzle-orm/sqlite-core";

/**
 * Tracks what's been processed (by which processor, content hash) to avoid redundant work.
 */
export const processingState = sqliteTable(
  "processing_state",
  {
    processorName: text("processor_name").notNull(),
    entityId: text("entity_id").notNull(),
    contentHash: text("content_hash").notNull(),
    processedAt: text("processed_at").notNull(),
  },
  (table) => [primaryKey({ columns: [table.processorName, table.entityId] })]
);

/**
 * Items needing human review.
 * Types: merge suggestions, uncertain entity extractions, relationship suggestions from conversations.
 */
export const reviewQueue = sqliteTable("review_queue", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  reviewType: text("review_type").notNull(), // 'merge', 'entity', 'relationship'
  status: text("status").notNull().default("pending"), // 'pending', 'accepted', 'rejected', 'skipped'
  data: text("data", { mode: "json" }).$type<Record<string, unknown>>().notNull(),
  reasoning: text("reasoning"), // Why this was flagged for review
  createdAt: text("created_at").notNull(),
  resolvedAt: text("resolved_at"),
});

export type ProcessingState = typeof processingState.$inferSelect;
export type NewProcessingState = typeof processingState.$inferInsert;
export type ReviewItem = typeof reviewQueue.$inferSelect;
export type NewReviewItem = typeof reviewQueue.$inferInsert;
