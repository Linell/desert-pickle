import { createClient } from "@libsql/client";
import { drizzle } from "drizzle-orm/libsql";
import { mkdirSync, existsSync } from "node:fs";
import { dirname } from "node:path";
import { paths } from "../env.js";
import * as schema from "./schema/index.js";

// Ensure the data directory exists
if (!existsSync(dirname(paths.knowledgeDb))) {
  mkdirSync(dirname(paths.knowledgeDb), { recursive: true, mode: 0o700 });
}

const client = createClient({
  url: `file:${paths.knowledgeDb}`,
});

export const knowledgeDb = drizzle(client, { schema });

export type KnowledgeDb = typeof knowledgeDb;
