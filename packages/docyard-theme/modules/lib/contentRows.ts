import { existsSync } from "node:fs";
import { createRequire } from "node:module";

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

// What readContentRows uses of a SQLite database, which node:sqlite and
// bun:sqlite both offer.
interface Database {
  prepare(sql: string): {
    get(...params: unknown[]): unknown;
    all(): Record<string, unknown>[];
  };
  close(): void;
}

// Opens the database with the runtime's own SQLite: the Nix build runs Nuxt
// under Bun, which has bun:sqlite and no node:sqlite. Loaded on use, so
// importing this module works under either.
function openReadOnly(file: string): Database {
  const require = createRequire(import.meta.url);
  if (process.versions.bun) {
    const { Database } = require("bun:sqlite");
    return new Database(file, { readonly: true });
  }
  const { DatabaseSync } = require("node:sqlite");
  return new DatabaseSync(file, { readOnly: true });
}

// Every page of the content collection, read from the local database Nuxt
// Content writes before the build (`.data/content/contents.sqlite` unless
// configured), opened read-only. Empty when the file or the table is missing.
export function readContentRows(dbFile: string): ContentRow[] {
  if (!existsSync(dbFile)) return [];
  const db = openReadOnly(dbFile);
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
