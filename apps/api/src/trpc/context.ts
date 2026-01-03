import type { KnowledgeDb } from "../db/knowledge";
import type { NotesDb } from "../db/notes";

export interface Context {
  knowledgeDb: KnowledgeDb;
  getNotesDb: () => NotesDb;
}

export function createContext(deps: Context): Context {
  return deps;
}
