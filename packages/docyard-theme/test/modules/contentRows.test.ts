import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { readContentRows } from "../../modules/lib/contentRows";

let dir: string;

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), "docyard-rows-"));
});
afterEach(() => {
  rmSync(dir, { recursive: true, force: true });
});

function database(sql: string): string {
  const file = join(dir, "contents.sqlite");
  const db = new DatabaseSync(file);
  db.exec(sql);
  db.close();
  return file;
}

describe("readContentRows", () => {
  it("reads every content row", () => {
    const file = database(`
      CREATE TABLE _content_content (id TEXT, path TEXT, meta TEXT);
      INSERT INTO _content_content VALUES ('a', '/guide', '{}');
      INSERT INTO _content_content VALUES ('b', '/hidden', '{"unlisted":true}');
    `);
    const rows = readContentRows(file);
    expect(rows).toEqual([
      { path: "/guide", meta: {} },
      { path: "/hidden", meta: { unlisted: true } },
    ]);
    expect(rows[1]!.meta.unlisted).toBe(true);
  });

  it("reads nothing from a missing database", () => {
    expect(readContentRows(join(dir, "missing.sqlite"))).toEqual([]);
    const file = database("CREATE TABLE other (path TEXT);");
    expect(readContentRows(file)).toEqual([]);
  });

  it("reads meta that is not an object as empty", () => {
    const file = database(`
      CREATE TABLE _content_content (path TEXT, meta TEXT);
      INSERT INTO _content_content VALUES ('/a', NULL);
      INSERT INTO _content_content VALUES ('/b', 'not json');
      INSERT INTO _content_content VALUES ('/c', '[1]');
    `);
    expect(readContentRows(file)).toEqual([
      { path: "/a", meta: {} },
      { path: "/b", meta: {} },
      { path: "/c", meta: {} },
    ]);
  });
});
