import { sqliteTable, text, integer } from "drizzle-orm/sqlite-core";

/**
 * Chat sessions with rolling summaries.
 * Summaries are generated every N messages (configurable, default 5) and on conversation close/timeout.
 */
export const conversations = sqliteTable("conversations", {
  id: text("id").primaryKey(),
  title: text("title"),
  summary: text("summary"),
  summaryEmbeddingId: integer("summary_embedding_id"),
  summaryUpdatedAt: text("summary_updated_at"),
  createdAt: text("created_at").notNull(),
  closedAt: text("closed_at"),
});

/**
 * Individual chat messages within a conversation.
 */
export const messages = sqliteTable("messages", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  conversationId: text("conversation_id")
    .notNull()
    .references(() => conversations.id, { onDelete: "cascade" }),
  role: text("role").notNull(), // 'user' or 'assistant'
  content: text("content").notNull(),
  entitiesUsed: text("entities_used", { mode: "json" }).$type<string[]>(), // Entity IDs used for context
  createdAt: text("created_at").notNull(),
});

export type Conversation = typeof conversations.$inferSelect;
export type NewConversation = typeof conversations.$inferInsert;
export type Message = typeof messages.$inferSelect;
export type NewMessage = typeof messages.$inferInsert;
