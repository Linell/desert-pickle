import { z } from "zod";

/**
 * Zod schemas for runtime validation of note-related event payloads.
 * Use these to validate incoming data at system boundaries.
 * Type definitions are in ../types/notes.ts and ../events/notes.ts
 */

export const noteEventDataSchema = z.object({
  note_id: z.string(),
  title: z.string(),
  folder_id: z.string(),
  sync_id: z.string(),
});

export const attachmentEventDataSchema = z.object({
  attachment_id: z.string(),
  note_id: z.string(),
  filename: z.string(),
  managed_path: z.string(),
  sync_id: z.string(),
});

export const syncTriggerDataSchema = z.object({
  reason: z.string().optional(),
});

export const noteCreateDataSchema = z.object({
  title: z.string().min(1),
  body_html: z.string(),
  folder: z.string().optional(),
  account: z.string().optional(),
});

export const noteUpdateDataSchema = z.object({
  note_id: z.string(),
  body_html: z.string(),
  mode: z.enum(["replace", "append"]),
  separator: z.string().optional(),
});
