/**
 * Search Service
 *
 * Provides semantic and keyword search across the knowledge graph.
 */

import { and, eq, gte, inArray, isNull, like, lte, or, sql, type SQL } from "drizzle-orm";
import { knowledgeDb } from "../../db/knowledge";
import { embeddings } from "../../db/schema/embeddings";
import { entities } from "../../db/schema/entities";
import { tags } from "../../db/schema/tags";
import { getEmbeddingProvider } from "../embeddings";
import type {
  EmbeddingWithEntity,
  HybridSearchOptions,
  KeywordSearchOptions,
  SearchFilter,
  SearchResult,
  SemanticSearchOptions,
} from "./types";
import { SEARCH_DEFAULTS } from "./types";
import { cosineSimilarity, deserializeVector, normalizeScore } from "./vector";

/**
 * Error thrown when search input is invalid.
 */
export class SearchValidationError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "SearchValidationError";
  }
}

/**
 * Validate that a query string is non-empty.
 */
function validateQuery(query: string): void {
  if (!query || query.trim().length === 0) {
    throw new SearchValidationError("Search query cannot be empty");
  }
}

/**
 * Escape SQL LIKE special characters in a search term.
 * Prevents users from accidentally using wildcards.
 */
function escapeLikePattern(term: string): string {
  return term.replace(/[%_\\]/g, "\\$&");
}

/**
 * Perform semantic search using embeddings.
 *
 * Generates an embedding for the query, then finds similar entities
 * by computing cosine similarity against stored embeddings.
 *
 * @throws {SearchValidationError} If query is empty
 */
export async function searchSemantic(
  options: SemanticSearchOptions
): Promise<SearchResult[]> {
  const { query, filter = {} } = options;
  validateQuery(query);

  const limit = filter.limit ?? SEARCH_DEFAULTS.limit;
  const minScore = filter.minScore ?? SEARCH_DEFAULTS.minScore;

  // Generate embedding for the query
  const provider = getEmbeddingProvider();
  const { vector: queryVector } = await provider.generateEmbedding(query);

  // Fetch candidate embeddings with entity data
  const candidates = await fetchEmbeddingsWithEntities(filter);

  if (candidates.length === 0) {
    return [];
  }

  // Compute similarity scores
  const scored = candidates.map((candidate) => {
    const candidateVector = deserializeVector(candidate.vector);
    const similarity = cosineSimilarity(queryVector, candidateVector);
    const score = normalizeScore(similarity);

    return {
      id: candidate.entityId,
      kind: candidate.kind as SearchResult["kind"],
      name: candidate.name,
      description: candidate.description,
      sourceDb: candidate.sourceDb,
      sourceId: candidate.sourceId,
      score,
      embeddingId: candidate.embeddingId,
    };
  });

  // Filter by minimum score and sort by score descending
  return scored
    .filter((result) => result.score >= minScore)
    .sort((a, b) => b.score - a.score)
    .slice(0, limit);
}

/**
 * Perform keyword search using SQL LIKE.
 *
 * Searches entity names and descriptions for the query string.
 * Simple but effective for exact or partial matches.
 *
 * @throws {SearchValidationError} If query is empty
 */
export async function searchKeyword(
  options: KeywordSearchOptions
): Promise<SearchResult[]> {
  const { query, filter = {} } = options;
  validateQuery(query);

  const limit = filter.limit ?? SEARCH_DEFAULTS.limit;

  // Build WHERE conditions
  const conditions = buildFilterConditions(filter);

  // Add keyword search condition (case-insensitive via LIKE)
  // Escape special LIKE characters to prevent unintended wildcards
  const escapedQuery = escapeLikePattern(query);
  const searchPattern = `%${escapedQuery}%`;
  const keywordCondition = or(
    like(entities.name, searchPattern),
    like(entities.description, searchPattern)
  );

  if (keywordCondition) {
    conditions.push(keywordCondition);
  }

  // Execute query
  const results = await knowledgeDb
    .select({
      id: entities.id,
      kind: entities.kind,
      name: entities.name,
      description: entities.description,
      sourceDb: entities.sourceDb,
      sourceId: entities.sourceId,
    })
    .from(entities)
    .where(conditions.length > 0 ? and(...conditions) : undefined)
    .limit(limit * 2); // Fetch extra to account for post-filtering by score

  // For keyword search, we assign a basic relevance score
  // based on whether the match is in name (higher) or description (lower)
  const scored = results.map((entity) => {
    const queryLower = query.toLowerCase();
    const nameMatch = entity.name.toLowerCase().includes(queryLower);
    const exactNameMatch = entity.name.toLowerCase() === queryLower;

    // Simple scoring: exact match > name match > description match
    let score = 0.5; // base score for any match
    if (exactNameMatch) {
      score = 1.0;
    } else if (nameMatch) {
      score = 0.8;
    }

    return {
      id: entity.id,
      kind: entity.kind as SearchResult["kind"],
      name: entity.name,
      description: entity.description,
      sourceDb: entity.sourceDb,
      sourceId: entity.sourceId,
      score,
    };
  });

  // Sort by score descending and limit results
  return scored.sort((a, b) => b.score - a.score).slice(0, limit);
}

/**
 * Perform hybrid search combining semantic and keyword results.
 *
 * Runs both searches and combines results with weighted scores.
 * Useful when you want both semantic similarity and exact matches.
 *
 * @throws {SearchValidationError} If query is empty
 */
export async function searchHybrid(
  options: HybridSearchOptions
): Promise<SearchResult[]> {
  const { query, filter = {}, semanticWeight = SEARCH_DEFAULTS.semanticWeight } = options;
  validateQuery(query);

  const limit = filter.limit ?? SEARCH_DEFAULTS.limit;
  const keywordWeight = 1 - semanticWeight;

  // Run both searches in parallel
  const [semanticResults, keywordResults] = await Promise.all([
    searchSemantic({ query, filter: { ...filter, limit: limit * 2 } }),
    searchKeyword({ query, filter: { ...filter, limit: limit * 2 } }),
  ]);

  // Build a map of entity ID -> combined result
  const resultMap = new Map<string, SearchResult>();

  // Add semantic results with weighted score
  for (const result of semanticResults) {
    resultMap.set(result.id, {
      ...result,
      score: result.score * semanticWeight,
    });
  }

  // Add or merge keyword results
  for (const result of keywordResults) {
    const existing = resultMap.get(result.id);
    if (existing) {
      // Combine scores for entities found by both methods
      existing.score += result.score * keywordWeight;
    } else {
      resultMap.set(result.id, {
        ...result,
        score: result.score * keywordWeight,
      });
    }
  }

  // Sort by combined score and limit
  return Array.from(resultMap.values())
    .sort((a, b) => b.score - a.score)
    .slice(0, limit);
}

/**
 * Fetch embeddings joined with entity data, applying filters.
 */
async function fetchEmbeddingsWithEntities(
  filter: SearchFilter
): Promise<EmbeddingWithEntity[]> {
  const conditions = buildFilterConditions(filter);

  // Handle tag filtering separately (requires subquery or join)
  if (filter.tags && filter.tags.length > 0) {
    const entityIdsWithTags = await knowledgeDb
      .selectDistinct({ entityId: tags.entityId })
      .from(tags)
      .where(inArray(tags.tag, filter.tags));

    const taggedEntityIds = entityIdsWithTags.map((r) => r.entityId);
    if (taggedEntityIds.length === 0) {
      return [];
    }
    conditions.push(inArray(entities.id, taggedEntityIds));
  }

  const results = await knowledgeDb
    .select({
      embeddingId: embeddings.id,
      entityId: embeddings.entityId,
      vector: embeddings.vector,
      kind: entities.kind,
      name: entities.name,
      description: entities.description,
      sourceDb: entities.sourceDb,
      sourceId: entities.sourceId,
    })
    .from(embeddings)
    .innerJoin(entities, eq(embeddings.entityId, entities.id))
    .where(conditions.length > 0 ? and(...conditions) : undefined);

  return results;
}

/**
 * Build Drizzle filter conditions from SearchFilter.
 * Always excludes soft-deleted entities.
 */
function buildFilterConditions(filter: SearchFilter): SQL[] {
  const conditions: SQL[] = [];

  // Always exclude soft-deleted entities
  // Entities with metadata.deleted = true should not appear in search
  // We use SQLite's json_extract to check the deleted field
  conditions.push(
    or(
      isNull(entities.metadata),
      sql`json_extract(${entities.metadata}, '$.deleted') IS NOT true`
    ) as SQL
  );

  // Filter by entity kinds
  if (filter.kinds && filter.kinds.length > 0) {
    conditions.push(inArray(entities.kind, filter.kinds));
  }

  // Filter by source databases
  if (filter.sourceDbs && filter.sourceDbs.length > 0) {
    conditions.push(inArray(entities.sourceDb, filter.sourceDbs));
  }

  // Date filters
  if (filter.createdAfter) {
    conditions.push(gte(entities.createdAt, filter.createdAfter.toISOString()));
  }

  if (filter.createdBefore) {
    conditions.push(lte(entities.createdAt, filter.createdBefore.toISOString()));
  }

  if (filter.updatedAfter) {
    conditions.push(gte(entities.updatedAt, filter.updatedAfter.toISOString()));
  }

  return conditions;
}
