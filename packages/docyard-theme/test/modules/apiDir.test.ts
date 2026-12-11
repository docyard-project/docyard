import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { readApiDir } from "../../modules/lib/apiDir";
import { pythonLikeFile } from "../fixtures/apiFiles";

let dir: string;

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), "docyard-apidir-"));
});
afterEach(() => {
  rmSync(dir, { recursive: true, force: true });
});

function write(path: string, value: unknown) {
  const full = join(dir, path);
  mkdirSync(join(full, ".."), { recursive: true });
  writeFileSync(
    full,
    typeof value === "string" ? value : JSON.stringify(value),
  );
}

const docs = (name: string) => ({ ...pythonLikeFile(), name });
const versions = {
  name: "pkg",
  latest: "v2.0",
  versions: [
    { slug: "v2.0", version: "v2.0.3", unreleased: false },
    { slug: "main", version: "main", unreleased: true },
  ],
};

describe("readApiDir", () => {
  it("reads nothing from a directory that does not exist", () => {
    expect(readApiDir(join(dir, "missing"))).toEqual({
      files: [],
      versionLists: [],
      warnings: [],
    });
  });

  it("reads the four layouts", () => {
    write("plain.docs.json", docs("plain"));
    write("pkg.versions.json", versions);
    write("pkg/v2.0/pkg.docs.json", docs("pkg"));
    write("pkg/main/pkg.docs.json", docs("pkg"));
    write("@v1.0/plain.docs.json", docs("plain"));
    write("@v1.0/pkg.docs.json", docs("pkg"));
    write("pkg/v2.0/pkg.openapi.yaml", "openapi: 3.1.0");

    const read = readApiDir(dir);
    expect(read.warnings).toEqual([]);
    expect(read.versionLists).toEqual([
      {
        name: "pkg",
        versions: { latest: "v2.0", versions: versions.versions },
      },
    ]);
    expect(read.files.map((f) => f.mount)).toEqual([
      { name: "plain", version: null, site: null },
      { name: "pkg", version: "v2.0", site: null },
      { name: "pkg", version: "main", site: null },
      { name: "pkg", version: null, site: "v1.0" },
      { name: "plain", version: null, site: "v1.0" },
    ]);
    expect(read.files.every((f) => f.file.items.length > 0)).toBe(true);
  });

  it("warns about a damaged file or list and reads the rest", () => {
    write("plain.docs.json", docs("plain"));
    write("old.docs.json", { docyard: "1" });
    write("bad.versions.json", "{");
    write("@v1.0/broken.docs.json", "<html>");

    const read = readApiDir(dir);
    expect(read.files.map((f) => f.mount.name)).toEqual(["plain"]);
    expect(read.versionLists).toEqual([]);
    expect(read.warnings).toHaveLength(3);
    expect(read.warnings.join("\n")).toMatch(/old\.docs\.json/);
    expect(read.warnings.join("\n")).toMatch(/bad\.versions\.json/);
    expect(read.warnings.join("\n")).toMatch(/broken\.docs\.json/);
  });

  it("leaves a listed version without a file to the plan", () => {
    write("pkg.versions.json", versions);
    write("pkg/v2.0/pkg.docs.json", docs("pkg"));

    const read = readApiDir(dir);
    expect(read.files.map((f) => f.mount.version)).toEqual(["v2.0"]);
    expect(read.warnings).toEqual([]);
  });
});
