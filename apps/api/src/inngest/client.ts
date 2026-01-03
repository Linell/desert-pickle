import { Inngest, EventSchemas } from "inngest";
import { extendedTracesMiddleware } from "inngest/experimental";
import {
  NOTE_EVENTS,
  ATTACHMENT_EVENTS,
  KNOWLEDGE_EVENTS,
  CHAT_EVENTS,
  type NoteEventData,
  type AttachmentEventData,
  type EntityCreatedData,
  type ReviewNeededData,
  type ConversationSummarizeData,
} from "@desert-pickle/shared";

// Define all events this app can send and receive
type Events = {
  [NOTE_EVENTS.CREATED]: { data: NoteEventData };
  [NOTE_EVENTS.UPDATED]: { data: NoteEventData };
  [NOTE_EVENTS.DELETED]: { data: NoteEventData };
  [ATTACHMENT_EVENTS.CREATED]: { data: AttachmentEventData };
  [ATTACHMENT_EVENTS.UPDATED]: { data: AttachmentEventData };
  [ATTACHMENT_EVENTS.DELETED]: { data: AttachmentEventData };
  [KNOWLEDGE_EVENTS.ENTITY_CREATED]: { data: EntityCreatedData };
  [KNOWLEDGE_EVENTS.REVIEW_NEEDED]: { data: ReviewNeededData };
  [CHAT_EVENTS.CONVERSATION_SUMMARIZE]: { data: ConversationSummarizeData };
};

export const inngest = new Inngest({
  id: "desert-pickle-api",
  schemas: new EventSchemas().fromRecord<Events>(),
  middleware: [extendedTracesMiddleware()]
});
