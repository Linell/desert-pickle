import { initTRPC } from "@trpc/server";
import type { Context } from "../context";
import { healthRouter } from "./health";
import { entitiesRouter } from "./entities";
import { graphRouter } from "./graph";
import { tagsRouter } from "./tags";
import { notesRouter } from "./notes";

const t = initTRPC.context<Context>().create();

export const appRouter = t.router({
  health: healthRouter,
  entities: entitiesRouter,
  graph: graphRouter,
  tags: tagsRouter,
  notes: notesRouter,
  // Future routers:
  // chat: chatRouter,
  // review: reviewRouter,
  // settings: settingsRouter,
});

export type AppRouter = typeof appRouter;
