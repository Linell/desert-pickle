import { initTRPC } from "@trpc/server";
import { z } from "zod";
import { inArray } from "drizzle-orm";
import type { Context } from "../context";
import { entities, links } from "../../db/schema";
import { entityKindSchema } from "./entities";

const t = initTRPC.context<Context>().create();

/**
 * Node type for React Flow
 */
interface GraphNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: {
    label: string;
    kind: string;
    description: string | null;
    sourceDb: string | null;
    sourceId: string | null;
    metadata: Record<string, unknown> | null;
  };
}

/**
 * Edge type for React Flow
 */
interface GraphEdge {
  id: string;
  source: string;
  target: string;
  label?: string;
  data?: {
    linkType: string;
    source: string;
    context: string | null;
    strength: number | null;
  };
}

export const graphRouter = t.router({
  /**
   * Get the full graph (entities as nodes, links as edges)
   * Returns data formatted for React Flow
   */
  getGraph: t.procedure
    .input(
      z
        .object({
          kinds: z.array(entityKindSchema).optional(),
          limit: z.number().min(1).max(1000).default(500),
        })
        .optional()
    )
    .query(async ({ ctx, input }) => {
      const { kinds, limit = 500 } = input ?? {};

      // Fetch entities
      let entityQuery = ctx.knowledgeDb.select().from(entities);

      if (kinds && kinds.length > 0) {
        entityQuery = entityQuery.where(
          inArray(entities.kind, kinds)
        ) as typeof entityQuery;
      }

      const entityResults = await entityQuery.limit(limit);

      // Create a set of entity IDs for filtering links
      const entityIds = new Set(entityResults.map((e) => e.id));

      // Fetch all links
      const allLinks = await ctx.knowledgeDb.select().from(links);

      // Filter links to only include those between fetched entities
      const filteredLinks = allLinks.filter(
        (link) => entityIds.has(link.fromEntityId) && entityIds.has(link.toEntityId)
      );

      // Convert entities to React Flow nodes
      // Position nodes in a grid layout (will be overridden by React Flow's layout)
      const nodes: GraphNode[] = entityResults.map((entity, index) => {
        const cols = Math.ceil(Math.sqrt(entityResults.length));
        const row = Math.floor(index / cols);
        const col = index % cols;

        return {
          id: entity.id,
          type: "default",
          position: { x: col * 200, y: row * 100 },
          data: {
            label: entity.name,
            kind: entity.kind,
            description: entity.description,
            sourceDb: entity.sourceDb,
            sourceId: entity.sourceId,
            metadata: entity.metadata,
          },
        };
      });

      // Convert links to React Flow edges
      const edges: GraphEdge[] = filteredLinks.map((link) => ({
        id: `e-${link.id}`,
        source: link.fromEntityId,
        target: link.toEntityId,
        label: link.linkType,
        data: {
          linkType: link.linkType,
          source: link.source,
          context: link.context,
          strength: link.strength,
        },
      }));

      return { nodes, edges };
    }),
});
