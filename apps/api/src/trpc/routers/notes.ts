import { initTRPC, TRPCError } from "@trpc/server";
import { z } from "zod";
import { eq, like, isNull, and } from "drizzle-orm";
import type { Context } from "../context";
import { notes } from "../../db/notes";

const t = initTRPC.context<Context>().create();

export const notesRouter = t.router({
  /**
   * Get a single note by ID
   */
  get: t.procedure
    .input(z.object({ id: z.string() }))
    .query(async ({ ctx, input }) => {
      const notesDb = ctx.getNotesDb();

      const result = await notesDb
        .select()
        .from(notes)
        .where(eq(notes.id, input.id))
        .limit(1);

      if (!result[0]) {
        throw new TRPCError({
          code: "NOT_FOUND",
          message: `Note not found: ${input.id}`,
        });
      }

      return result[0];
    }),

  /**
   * List notes with optional filtering
   */
  list: t.procedure
    .input(
      z
        .object({
          folderId: z.string().optional(),
          search: z.string().optional(),
          limit: z.number().min(1).max(100).default(50),
          offset: z.number().min(0).default(0),
        })
        .optional()
    )
    .query(async ({ ctx, input }) => {
      const notesDb = ctx.getNotesDb();
      const { folderId, search, limit = 50, offset = 0 } = input ?? {};

      // Build conditions array
      const conditions = [isNull(notes.deletedAt)];

      if (folderId) {
        conditions.push(eq(notes.folderId, folderId));
      }

      if (search) {
        conditions.push(like(notes.title, `%${search}%`));
      }

      const result = await notesDb
        .select({
          id: notes.id,
          title: notes.title,
          folderId: notes.folderId,
          folderName: notes.folderName,
          modifiedAt: notes.modifiedAt,
        })
        .from(notes)
        .where(and(...conditions))
        .limit(limit)
        .offset(offset);

      return result;
    }),

  /**
   * Get distinct folders
   */
  folders: t.procedure.query(async ({ ctx }) => {
    const notesDb = ctx.getNotesDb();

    const result = await notesDb
      .selectDistinct({
        folderId: notes.folderId,
        folderName: notes.folderName,
      })
      .from(notes)
      .where(isNull(notes.deletedAt));

    return result.filter((r) => r.folderId && r.folderName);
  }),
});
