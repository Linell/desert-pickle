export const ENTITY_KINDS = [
  "note",
  "event",
  "person",
  "project",
  "place",
  "concept",
] as const;

export type EntityKind = (typeof ENTITY_KINDS)[number];

export interface EntityMetadata {
  folderName?: string;
  [key: string]: unknown;
}
