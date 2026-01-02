import { createServer, type IncomingMessage, type ServerResponse, type Server } from "node:http";
import { fetchRequestHandler } from "@trpc/server/adapters/fetch";
import { serve } from "inngest/node";
import { appRouter, createContext } from "./trpc/index.js";
import { knowledgeDb, getNotesDb } from "./db/index.js";
import { inngest, functions } from "./inngest/index.js";
import { env } from "./env.js";

// CORS headers for Electron renderer access
const corsHeaders: Record<string, string> = {
  "Access-Control-Allow-Origin": "*", // In prod, restrict to app://
  "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
  "Access-Control-Allow-Headers": "Content-Type, Authorization",
};

const trpcContext = createContext({
  knowledgeDb,
  getNotesDb,
});

// Inngest serve handler - creates a handler for Node.js http
const inngestHandler = serve({
  client: inngest,
  functions,
});

/**
 * Simple HTTP server that routes:
 * - /health → health check
 * - /api/inngest → Inngest webhook
 * - /trpc/* → tRPC handlers
 */
export function createApiServer() {
  const server = createServer(async (req: IncomingMessage, res: ServerResponse) => {
    const url = new URL(req.url ?? "/", `http://${req.headers.host}`);

    try {
      // Health check
      if (url.pathname === "/health") {
        res.writeHead(200, { "Content-Type": "application/json" });
        res.end(JSON.stringify({ status: "ok", timestamp: new Date().toISOString() }));
        return;
      }

      // Inngest webhook - use the built-in Node.js handler
      if (url.pathname === "/api/inngest") {
        await inngestHandler(req, res);
        return;
      }

      // tRPC with CORS
      if (url.pathname.startsWith("/trpc")) {
        // Set CORS headers
        Object.entries(corsHeaders).forEach(([key, value]) => {
          res.setHeader(key, value);
        });

        // Handle preflight
        if (req.method === "OPTIONS") {
          res.writeHead(204);
          res.end();
          return;
        }

        const fetchReq = toFetchRequest(req, url);
        const response = await fetchRequestHandler({
          endpoint: "/trpc",
          req: fetchReq,
          router: appRouter,
          createContext: () => trpcContext,
        });
        await sendFetchResponse(res, response);
        return;
      }

      // 404
      res.writeHead(404, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: "Not found" }));
    } catch (error) {
      console.error("Request error:", error);
      res.writeHead(500, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: "Internal server error" }));
    }
  });

  return server;
}

// Convert Node.js IncomingMessage to Fetch Request
function toFetchRequest(req: IncomingMessage, url: URL): Request {
  const headers = new Headers();
  for (const [key, value] of Object.entries(req.headers)) {
    if (value) {
      if (Array.isArray(value)) {
        value.forEach((v) => headers.append(key, v));
      } else {
        headers.set(key, value);
      }
    }
  }

  return new Request(url.toString(), {
    method: req.method,
    headers,
    body: req.method !== "GET" && req.method !== "HEAD" ? (req as unknown as BodyInit) : undefined,
    // @ts-expect-error duplex is needed for streaming bodies
    duplex: "half",
  });
}

// Send Fetch Response to Node.js ServerResponse
async function sendFetchResponse(res: ServerResponse, response: Response): Promise<void> {
  const headers: Record<string, string> = {};
  response.headers.forEach((value, key) => {
    headers[key] = value;
  });
  res.writeHead(response.status, headers);

  if (response.body) {
    const reader = response.body.getReader();
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      res.write(value);
    }
  }
  res.end();
}

export function startServer(): Server {
  const server = createApiServer();

  server.listen(env.PORT, env.HOST, () => {
    console.log(`[api] Server listening on http://${env.HOST}:${env.PORT}`);
    console.log(`[api] tRPC endpoint: http://${env.HOST}:${env.PORT}/trpc`);
    console.log(`[api] Inngest endpoint: http://${env.HOST}:${env.PORT}/api/inngest`);
    console.log(`[api] Health check: http://${env.HOST}:${env.PORT}/health`);
  });

  // Graceful shutdown
  let isShuttingDown = false;
  const shutdown = () => {
    if (isShuttingDown) return;
    isShuttingDown = true;

    console.log("[api] Shutting down...");
    server.close(() => {
      console.log("[api] Shutdown complete");
      process.exit(0);
    });

    // Force exit after timeout (unref so it doesn't keep process alive)
    setTimeout(() => {
      console.error("[api] Forced shutdown after timeout");
      process.exit(1);
    }, 10000).unref();
  };

  process.on("SIGTERM", shutdown);
  process.on("SIGINT", shutdown);

  return server;
}
