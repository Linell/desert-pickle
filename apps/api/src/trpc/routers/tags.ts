import { initTRPC } from "@trpc/server";
import { z } from "zod";
import { eq, and, sql } from "drizzle-orm";
import type { Context } from "../context";
import { tags, entities } from "../../db/schema";

const t = initTRPC.context<Context>().create();

export const tagsRouter = t.router({
  /**
   * Get all unique tags with counts
   */
  list: t.procedure.query(async ({ ctx }) => {
    const result = await ctx.knowledgeDb
      .select({
        tag: tags.tag,
        count: sql<number>`count(*)`.as("count"),
      })
      .from(tags)
      .groupBy(tags.tag)
      .orderBy(sql`count(*) DESC`);

    return result;
  }),

  /**
   * Get entities by tag
   */
  getEntitiesByTag: t.procedure
    .input(z.object({ tag: z.string() }))
    .query(async ({ ctx, input }) => {
      const result = await ctx.knowledgeDb
        .select({
          entity: entities,
        })
        .from(tags)
        .innerJoin(entities, eq(tags.entityId, entities.id))
        .where(eq(tags.tag, input.tag.toLowerCase()));

      return result.map((r) => r.entity);
    }),

  /**
   * Add manual tag to entity
   */
  addTag: t.procedure
    .input(
      z.object({
        entityId: z.string(),
        tag: z.string().min(1),
      })
    )
    .mutation(async ({ ctx, input }) => {
      const normalizedTag = input.tag.toLowerCase().trim();
      const timestamp = new Date().toISOString();

      // Check if tag already exists
      const existing = await ctx.knowledgeDb
        .select()
        .from(tags)
        .where(and(eq(tags.entityId, input.entityId), eq(tags.tag, normalizedTag)))
        .limit(1);

      if (existing[0]) {
        return existing[0];
      }

      const [newTag] = await ctx.knowledgeDb
        .insert(tags)
        .values({
          entityId: input.entityId,
          tag: normalizedTag,
          source: "manual",
          createdAt: timestamp,
        })
        .returning();

      return newTag;
    }),

  /**
   * Remove tag from entity
   */
  removeTag: t.procedure
    .input(z.object({ tagId: z.number() }))
    .mutation(async ({ ctx, input }) => {
      await ctx.knowledgeDb.delete(tags).where(eq(tags.id, input.tagId));

      return { success: true };
    }),
});
