/**
 * Search Module
 *
 * Provides semantic and keyword search across the knowledge graph.
 *
 * @example
 * ```typescript
 * import { searchSemantic, searchKeyword, searchHybrid } from './services/search';
 *
 * // Semantic search (uses embeddings)
 * const results = await searchSemantic({
 *   query: 'kitchen renovation ideas',
 *   filter: { kinds: ['note'] }
 * });
 *
 * // Keyword search (uses SQL LIKE)
 * const results = await searchKeyword({
 *   query: 'renovation',
 *   filter: { kinds: ['note', 'project'] }
 * });
 *
 * // Hybrid search (combines both)
 * const results = await searchHybrid({
 *   query: 'kitchen renovation',
 *   semanticWeight: 0.7, // 70% semantic, 30% keyword
 * });
 * ```
 */

// Types
export type {
  EntityKind,
  SearchFilter,
  SearchResult,
  SemanticSearchOptions,
  KeywordSearchOptions,
  HybridSearchOptions,
} from "./types";

export { SEARCH_DEFAULTS } from "./types";

// Search functions
export {
  searchSemantic,
  searchKeyword,
  searchHybrid,
  SearchValidationError,
} from "./search";

// Vector utilities (exposed for testing and advanced use cases)
export {
  cosineSimilarity,
  dotProduct,
  magnitude,
  deserializeVector,
  normalizeScore,
  computeSimilarities,
} from "./vector";
