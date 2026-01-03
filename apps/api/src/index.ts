import { env, paths } from "./env";
import { startServer } from "./server";
import { runMigrations } from "./db/knowledge";

async function main() {
  console.log("[api] Desert Pickle Knowledge Graph API");
  console.log("[api] Configuration:");
  console.log(`  Data directory: ${paths.dataDir}`);
  console.log(`  Knowledge DB: ${paths.knowledgeDb}`);
  console.log(`  Notes DB: ${paths.notesDb}`);
  console.log(`  Inngest dev mode: ${env.INNGEST_DEV}`);

  // Run migrations before starting server
  await runMigrations();

  // Start the server
  startServer();
}

main().catch((err) => {
  console.error("[api] Fatal error:", err);
  process.exit(1);
});
