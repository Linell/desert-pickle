import { env, paths } from "./env.js";
import { startServer } from "./server.js";

console.log("[api] Desert Pickle Knowledge Graph API");
console.log("[api] Configuration:");
console.log(`  Data directory: ${paths.dataDir}`);
console.log(`  Knowledge DB: ${paths.knowledgeDb}`);
console.log(`  Notes DB: ${paths.notesDb}`);
console.log(`  Inngest dev mode: ${env.INNGEST_DEV}`);

// Start the server
startServer();
