import { sqliteTable, text } from "drizzle-orm/sqlite-core";

/**
 * User preferences stored as JSON.
 * Single-row table with key 'default'.
 */
export const settings = sqliteTable("settings", {
  key: text("key").primaryKey(), // Always 'default' for now
  value: text("value", { mode: "json" }).$type<SettingsValue>().notNull(),
  updatedAt: text("updated_at").notNull(),
});

export interface SettingsValue {
  llm: {
    model: string;
    systemPromptAddition: string;
    temperature: number;
  };
  conversations: {
    summaryInterval: number;
  };
}

export const defaultSettings: SettingsValue = {
  llm: {
    model: "gpt-4o",
    systemPromptAddition: "",
    temperature: 0.7,
  },
  conversations: {
    summaryInterval: 5,
  },
};

export type Settings = typeof settings.$inferSelect;
export type NewSettings = typeof settings.$inferInsert;
