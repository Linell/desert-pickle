import { createClient } from "@libsql/client";
import { drizzle } from "drizzle-orm/libsql";
import { migrate } from "drizzle-orm/libsql/migrator";
import { mkdirSync, existsSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { paths } from "../env";
import * as schema from "./schema";

// Ensure the data directory exists
if (!existsSync(dirname(paths.knowledgeDb))) {
  mkdirSync(dirname(paths.knowledgeDb), { recursive: true, mode: 0o700 });
}

const client = createClient({
  url: `file:${paths.knowledgeDb}`,
});

export const knowledgeDb = drizzle(client, { schema });

export type KnowledgeDb = typeof knowledgeDb;

/**
 * Run database migrations on startup.
 * Migrations are located in apps/api/drizzle/
 */
export async function runMigrations(): Promise<void> {
  const __dirname = dirname(fileURLToPath(import.meta.url));
  const migrationsFolder = resolve(__dirname, "../../drizzle");

  console.log("[db] Running migrations...");
  await migrate(knowledgeDb, { migrationsFolder });
  console.log("[db] Migrations complete");
}
