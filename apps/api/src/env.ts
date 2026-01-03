import { z } from "zod";
import { resolve } from "node:path";
import { homedir } from "node:os";

const booleanString = z
  .enum(["true", "false", "1", "0"])
  .transform((v) => v === "true" || v === "1");

const envSchema = z.object({
  // Server
  PORT: z.coerce.number().default(3001),
  HOST: z.string().default("127.0.0.1"),

  // Data directory (default: ~/.desert-pickle)
  DATA_DIR: z
    .string()
    .default(resolve(homedir(), ".desert-pickle"))
    .transform((dir) =>
      dir.startsWith("~") ? resolve(homedir(), dir.slice(2)) : dir
    ),

  // Inngest dev mode (defaults to true for local development)
  INNGEST_DEV: booleanString.default("true"),

  // OpenAI (required for embeddings)
  OPENAI_API_KEY: z.string().min(1, "OPENAI_API_KEY is required"),
});

function loadEnv() {
  const result = envSchema.safeParse(process.env);

  if (!result.success) {
    console.error("Invalid environment configuration:");
    console.error(result.error.format());
    process.exit(1);
  }

  return result.data;
}

export const env = loadEnv();

// Derived paths
export const paths = {
  dataDir: env.DATA_DIR,
  knowledgeDb: resolve(env.DATA_DIR, "knowledge.db"),
  notesDb: resolve(env.DATA_DIR, "notes.db"),
} as const;
