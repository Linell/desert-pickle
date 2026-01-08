import { initTRPC, TRPCError } from "@trpc/server";
import { z } from "zod";
import { eq, inArray } from "drizzle-orm";
import type { Context } from "../context";
import { entities, links, tags } from "../../db/schema";
import { searchHybrid } from "../../services/search";

const t = initTRPC.context<Context>().create();

export const entityKindSchema = z.enum([
  "note",
  "event",
  "person",
  "project",
  "place",
  "concept",
]);

export const entitiesRouter = t.router({
  /**
   * List entities with optional filtering
   */
  list: t.procedure
    .input(
      z
        .object({
          kinds: z.array(entityKindSchema).optional(),
          limit: z.number().min(1).max(1000).default(100),
          offset: z.number().min(0).default(0),
        })
        .optional()
    )
    .query(async ({ ctx, input }) => {
      const { kinds, limit = 100, offset = 0 } = input ?? {};

      let query = ctx.knowledgeDb.select().from(entities);

      if (kinds && kinds.length > 0) {
        query = query.where(inArray(entities.kind, kinds)) as typeof query;
      }

      const results = await query.limit(limit).offset(offset);

      return results;
    }),

  /**
   * Get a single entity by ID with its links and tags
   */
  get: t.procedure
    .input(z.object({ id: z.string() }))
    .query(async ({ ctx, input }) => {
      const entity = await ctx.knowledgeDb
        .select()
        .from(entities)
        .where(eq(entities.id, input.id))
        .limit(1);

      if (!entity[0]) {
        throw new TRPCError({
          code: "NOT_FOUND",
          message: `Entity not found: ${input.id}`,
        });
      }

      // Get outgoing links (from this entity) with target entity details
      const outgoingLinksRaw = await ctx.knowledgeDb
        .select({
          id: links.id,
          toEntityId: links.toEntityId,
          linkType: links.linkType,
          source: links.source,
          context: links.context,
          strength: links.strength,
          targetName: entities.name,
          targetKind: entities.kind,
        })
        .from(links)
        .leftJoin(entities, eq(links.toEntityId, entities.id))
        .where(eq(links.fromEntityId, input.id));

      const outgoingLinks = outgoingLinksRaw.map((link) => ({
        id: link.id,
        toEntityId: link.toEntityId,
        toEntityName: link.targetName,
        toEntityKind: link.targetKind,
        linkType: link.linkType,
        source: link.source,
        context: link.context,
        strength: link.strength,
      }));

      // Get incoming links (to this entity) with source entity details
      const incomingLinksRaw = await ctx.knowledgeDb
        .select({
          id: links.id,
          fromEntityId: links.fromEntityId,
          linkType: links.linkType,
          source: links.source,
          context: links.context,
          strength: links.strength,
          sourceName: entities.name,
          sourceKind: entities.kind,
        })
        .from(links)
        .leftJoin(entities, eq(links.fromEntityId, entities.id))
        .where(eq(links.toEntityId, input.id));

      const incomingLinks = incomingLinksRaw.map((link) => ({
        id: link.id,
        fromEntityId: link.fromEntityId,
        fromEntityName: link.sourceName,
        fromEntityKind: link.sourceKind,
        linkType: link.linkType,
        source: link.source,
        context: link.context,
        strength: link.strength,
      }));

      // Get tags
      const entityTags = await ctx.knowledgeDb
        .select({
          id: tags.id,
          tag: tags.tag,
          source: tags.source,
        })
        .from(tags)
        .where(eq(tags.entityId, input.id));

      return {
        ...entity[0],
        outgoingLinks,
        incomingLinks,
        tags: entityTags,
      };
    }),

  /**
   * Search entities using hybrid search
   */
  search: t.procedure
    .input(
      z.object({
        query: z.string().min(1),
        kinds: z.array(entityKindSchema).optional(),
        limit: z.number().min(1).max(100).default(20),
      })
    )
    .query(async ({ input }) => {
      const results = await searchHybrid({
        query: input.query,
        filter: {
          kinds: input.kinds,
          limit: input.limit,
        },
      });

      return results;
    }),
});
