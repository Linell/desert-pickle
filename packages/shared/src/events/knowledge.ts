/**
 * Internal Knowledge Graph events.
 * These are emitted by the API server for internal processing.
 */

export const KNOWLEDGE_EVENTS = {
  ENTITY_CREATED: "knowledge/entity.created",
  REVIEW_NEEDED: "knowledge/review.needed",
} as const;

export const CHAT_EVENTS = {
  CONVERSATION_SUMMARIZE: "chat/conversation.summarize",
} as const;

// Event data types

export interface EntityCreatedData {
  entity_id: string;
  kind: string;
  name: string;
  source_db?: string;
}

export interface ReviewNeededData {
  review_id: string;
  review_type: "merge" | "entity" | "relationship";
}

export interface ConversationSummarizeData {
  conversation_id: string;
  message_count: number;
}

// Full event types

export interface EntityCreatedEvent {
  name: typeof KNOWLEDGE_EVENTS.ENTITY_CREATED;
  data: EntityCreatedData;
}

export interface ReviewNeededEvent {
  name: typeof KNOWLEDGE_EVENTS.REVIEW_NEEDED;
  data: ReviewNeededData;
}

export interface ConversationSummarizeEvent {
  name: typeof CHAT_EVENTS.CONVERSATION_SUMMARIZE;
  data: ConversationSummarizeData;
}

export type KnowledgeEvent =
  | EntityCreatedEvent
  | ReviewNeededEvent
  | ConversationSummarizeEvent;
