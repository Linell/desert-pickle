import { initTRPC } from "@trpc/server";
import type { Context } from "../context.js";
import { healthRouter } from "./health.js";

const t = initTRPC.context<Context>().create();

export const appRouter = t.router({
  health: healthRouter,
  // Future routers:
  // entities: entitiesRouter,
  // chat: chatRouter,
  // graph: graphRouter,
  // tags: tagsRouter,
  // review: reviewRouter,
  // settings: settingsRouter,
});

export type AppRouter = typeof appRouter;
