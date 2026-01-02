import { defineConfig } from "drizzle-kit";
import { resolve } from "node:path";
import { homedir } from "node:os";

const dbPath = resolve(homedir(), ".desert-pickle", "knowledge.db");

export default defineConfig({
  schema: "./src/db/schema/index.ts",
  out: "./drizzle",
  dialect: "sqlite",
  dbCredentials: {
    url: `file:${dbPath}`,
  },
});
