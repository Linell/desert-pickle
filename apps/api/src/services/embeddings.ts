/**
 * Embedding Service
 *
 * Manages vector embeddings for semantic search.
 */

import { eq } from "drizzle-orm";
import { createHash } from "node:crypto";
import OpenAI from "openai";
import { knowledgeDb } from "../db/knowledge";
import { embeddings, type Embedding, type NewEmbedding } from "../db/schema/embeddings";
import { env } from "../env";

/**
 * Result from embedding generation.
 */
export interface EmbeddingResult {
  vector: Float32Array;
  model: string;
  dimensions: number;
}

/**
 * Interface for embedding providers.
 * Implement this to add support for different embedding backends.
 */
export interface EmbeddingProvider {
  generateEmbedding(text: string): Promise<EmbeddingResult>;
}

/**
 * OpenAI embedding provider using text-embedding-3-small.
 */
class OpenAIEmbeddingProvider implements EmbeddingProvider {
  private client: OpenAI;
  private readonly model = "text-embedding-3-small";
  private readonly dimensions = 1536;

  constructor(apiKey: string) {
    this.client = new OpenAI({ apiKey });
  }

  async generateEmbedding(text: string): Promise<EmbeddingResult> {
    try {
      const response = await this.client.embeddings.create({
        model: this.model,
        input: text,
      });

      const embedding = response.data[0]?.embedding;
      if (!embedding) {
        throw new Error("No embedding returned from OpenAI");
      }

      return {
        vector: new Float32Array(embedding),
        model: this.model,
        dimensions: this.dimensions,
      };
    } catch (error) {
      console.error("Failed to generate embedding:", error);
      throw error;
    }
  }
}

let _embeddingProvider: EmbeddingProvider | null = null;

/**
 * Get the embedding provider instance.
 * Currently returns OpenAI provider; can be extended to support other backends.
 */
export function getEmbeddingProvider(): EmbeddingProvider {
  if (_embeddingProvider === null) {
    _embeddingProvider = new OpenAIEmbeddingProvider(env.OPENAI_API_KEY);
  }
  return _embeddingProvider;
}

function now(): string {
  return new Date().toISOString();
}

function hashContent(content: string): string {
  return createHash("sha256").update(content).digest("hex").slice(0, 16);
}

function serializeVector(vector: Float32Array): Buffer {
  return Buffer.from(vector.buffer);
}

/**
 * Upsert an embedding for an entity.
 * Skips update if content hasn't changed (based on hash).
 */
export async function upsertEmbedding(
  entityId: string,
  vector: Float32Array,
  content: string,
  model: string
): Promise<{ embedding: Embedding; updated: boolean }> {
  const timestamp = now();
  const contentHash = hashContent(content);

  const existing = await knowledgeDb
    .select()
    .from(embeddings)
    .where(eq(embeddings.entityId, entityId))
    .limit(1);

  if (existing[0]) {
    // Skip if content unchanged
    if (existing[0].contentHash === contentHash) {
      return { embedding: existing[0], updated: false };
    }

    await knowledgeDb
      .update(embeddings)
      .set({
        model,
        dimensions: vector.length,
        vector: serializeVector(vector),
        contentHash,
        createdAt: timestamp,
      })
      .where(eq(embeddings.id, existing[0].id));

    return {
      embedding: {
        ...existing[0],
        model,
        dimensions: vector.length,
        vector: serializeVector(vector),
        contentHash,
        createdAt: timestamp,
      },
      updated: true,
    };
  }

  const newEmbedding: NewEmbedding = {
    entityId,
    model,
    dimensions: vector.length,
    vector: serializeVector(vector),
    contentHash,
    createdAt: timestamp,
  };

  const result = await knowledgeDb
    .insert(embeddings)
    .values(newEmbedding)
    .returning({ id: embeddings.id });

  const insertedId = result[0]?.id;
  if (insertedId === undefined) {
    throw new Error("Failed to insert embedding");
  }

  return {
    embedding: { ...newEmbedding, id: insertedId } as Embedding,
    updated: true,
  };
}
