/**
 * Search Types
 *
 * Type definitions for the search service.
 */

/**
 * Entity kinds that can be searched.
 * Matches the kinds defined in the entities schema.
 */
export type EntityKind =
  | "note"
  | "event"
  | "person"
  | "project"
  | "place"
  | "concept";

/**
 * Filters for narrowing search results.
 * All filters are optional and composable.
 */
export interface SearchFilter {
  /** Filter by entity kinds (e.g., ['note', 'person']) */
  kinds?: EntityKind[];

  /** Filter by source databases (e.g., ['notes', 'calendar']) */
  sourceDbs?: string[];

  /** Filter to entities with these tags */
  tags?: string[];

  /** Filter to entities created after this date */
  createdAfter?: Date;

  /** Filter to entities created before this date */
  createdBefore?: Date;

  /** Filter to entities updated after this date */
  updatedAfter?: Date;

  /** Maximum number of results to return */
  limit?: number;

  /** Minimum similarity score for semantic search (0-1, default: 0.3) */
  minScore?: number;
}

/**
 * A single search result with entity summary and score.
 * Contains enough information to display in a list.
 */
export interface SearchResult {
  /** Entity ID */
  id: string;

  /** Entity kind */
  kind: EntityKind;

  /** Entity name (title for notes) */
  name: string;

  /** Optional description or snippet */
  description: string | null;

  /** Source database if applicable */
  sourceDb: string | null;

  /** Source ID in the source database */
  sourceId: string | null;

  /** Similarity score (0-1) for semantic search, relevance for keyword */
  score: number;

  /** ID of the matched embedding (for semantic search) */
  embeddingId?: number;
}

/**
 * Options for semantic search.
 */
export interface SemanticSearchOptions {
  /** The query text to search for */
  query: string;

  /** Optional filters to narrow results */
  filter?: SearchFilter;
}

/**
 * Options for keyword search.
 */
export interface KeywordSearchOptions {
  /** The query text to search for */
  query: string;

  /** Optional filters to narrow results */
  filter?: SearchFilter;
}

/**
 * Options for hybrid search (combines semantic and keyword).
 */
export interface HybridSearchOptions {
  /** The query text to search for */
  query: string;

  /** Weight for semantic results (0-1, default: 0.7) */
  semanticWeight?: number;

  /** Optional filters to narrow results */
  filter?: SearchFilter;
}

/**
 * Default values for search configuration.
 */
export const SEARCH_DEFAULTS = {
  /** Default result limit */
  limit: 20,

  /** Default minimum similarity score for semantic search */
  minScore: 0.3,

  /** Default semantic weight for hybrid search */
  semanticWeight: 0.7,
} as const;

/**
 * Internal type for embedding with joined entity data.
 */
export interface EmbeddingWithEntity {
  embeddingId: number;
  entityId: string;
  vector: Buffer;
  kind: string;
  name: string;
  description: string | null;
  sourceDb: string | null;
  sourceId: string | null;
}
