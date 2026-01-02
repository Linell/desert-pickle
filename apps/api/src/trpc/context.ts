import type { KnowledgeDb } from "../db/knowledge.js";
import type { NotesDb } from "../db/notes.js";

export interface Context {
  knowledgeDb: KnowledgeDb;
  getNotesDb: () => NotesDb;
}

export function createContext(deps: Context): Context {
  return deps;
}
