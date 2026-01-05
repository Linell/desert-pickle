import { initTRPC } from "@trpc/server";
import type { Context } from "../context";
import { healthRouter } from "./health";
import { entitiesRouter } from "./entities";
import { graphRouter } from "./graph";

const t = initTRPC.context<Context>().create();

export const appRouter = t.router({
  health: healthRouter,
  entities: entitiesRouter,
  graph: graphRouter,
  // Future routers:
  // chat: chatRouter,
  // tags: tagsRouter,
  // review: reviewRouter,
  // settings: settingsRouter,
});

export type AppRouter = typeof appRouter;
