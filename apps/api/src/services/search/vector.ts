/**
 * Vector Math Utilities
 *
 * Pure functions for vector operations used in semantic search.
 * These are kept separate for easy testing and potential optimization.
 */

/**
 * Compute the dot product of two vectors.
 */
export function dotProduct(a: Float32Array, b: Float32Array): number {
  if (a.length !== b.length) {
    throw new Error(
      `Vector dimension mismatch: ${a.length} vs ${b.length}`
    );
  }

  let sum = 0;
  for (let i = 0; i < a.length; i++) {
    // TypeScript doesn't narrow Float32Array index access, but we've bounds-checked
    sum += (a[i] as number) * (b[i] as number);
  }
  return sum;
}

/**
 * Compute the magnitude (L2 norm) of a vector.
 */
export function magnitude(v: Float32Array): number {
  let sum = 0;
  for (let i = 0; i < v.length; i++) {
    const val = v[i] as number;
    sum += val * val;
  }
  return Math.sqrt(sum);
}

/**
 * Compute the cosine similarity between two vectors.
 * Returns a value between -1 and 1, where 1 means identical direction.
 *
 * For normalized vectors (like those from OpenAI), this simplifies to dot product.
 */
export function cosineSimilarity(a: Float32Array, b: Float32Array): number {
  const dot = dotProduct(a, b);
  const magA = magnitude(a);
  const magB = magnitude(b);

  if (magA === 0 || magB === 0) {
    return 0;
  }

  return dot / (magA * magB);
}

/**
 * Deserialize a Buffer back to Float32Array.
 * Inverse of the serializeVector function in embeddings service.
 */
export function deserializeVector(buffer: Buffer): Float32Array {
  // Create an ArrayBuffer from the Buffer
  const arrayBuffer = buffer.buffer.slice(
    buffer.byteOffset,
    buffer.byteOffset + buffer.byteLength
  );
  return new Float32Array(arrayBuffer);
}

/**
 * Normalize a similarity score to a 0-1 range.
 * Cosine similarity ranges from -1 to 1, but for embeddings
 * of similar content, negative values are rare.
 * This clamps and shifts to 0-1 for easier interpretation.
 */
export function normalizeScore(cosineSim: number): number {
  // Clamp to 0-1 range (negative similarities treated as 0)
  return Math.max(0, Math.min(1, cosineSim));
}

/**
 * Compute similarity scores between a query vector and multiple candidates.
 * Returns an array of scores in the same order as candidates.
 */
export function computeSimilarities(
  query: Float32Array,
  candidates: Float32Array[]
): number[] {
  return candidates.map((candidate) =>
    normalizeScore(cosineSimilarity(query, candidate))
  );
}
