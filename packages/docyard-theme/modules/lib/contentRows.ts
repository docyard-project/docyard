import { existsSync } from "node:fs";
import { DatabaseSync } from "node:sqlite";

// A content page as the build knows it before prerendering: its path and the
// front matter Nuxt Content keeps in `meta` (every key outside its schema,
// such as `unlisted` and `llms`).
export interface ContentRow {
  path: string;
  meta: Record<string, unknown>;
}

const TABLE = "_content_content";

function parseMeta(value: unknown): Record<string, unknown> {
  if (typeof value !== "string") return {};
  try {
    const meta: unknown = JSON.parse(value);
    return meta && typeof meta === "object" && !Array.isArray(meta)
      ? (meta as Record<string, unknown>)
      : {};
  } catch {
    return {};
  }
}

// Every page of the content collection, read from the local database Nuxt
// Content writes before the build (`.data/content/contents.sqlite` unless
// configured), opened read-only. Empty when the file or the table is missing.
export function readContentRows(dbFile: string): ContentRow[] {
  if (!existsSync(dbFile)) return [];
  const db = new DatabaseSync(dbFile, { readOnly: true });
  try {
    const table = db
      .prepare(
        "SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?",
      )
      .get(TABLE);
    if (!table) return [];
    return db
      .prepare(`SELECT path, meta FROM ${TABLE}`)
      .all()
      .map((row) => ({
        path: String(row.path),
        meta: parseMeta(row.meta),
      }));
  } finally {
    db.close();
  }
}
