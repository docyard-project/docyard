import { describe, expect, it } from "vitest";
import { goSample, pythonLikeFile } from "../../test/fixtures/apiFiles";
import {
  buildApiSearchEntries,
  entryDescription,
  plainText,
  searchApiEntries,
} from "./apiSearch";
import type { ApiMount } from "./apiRoute";

const at = (name: string): ApiMount => ({ name, version: null, site: null });

describe("plainText", () => {
  it("reduces inline Markdown to the visible text", () => {
    expect(plainText("A [queue](docyard:pkg.Base) of `jobs`, **fast**.")).toBe(
      "A queue of jobs, fast.",
    );
    expect(plainText(undefined)).toBe("");
  });
});

describe("buildApiSearchEntries", () => {
  it("links into the version it is given", () => {
    const v20: ApiMount = { name: "pkg", version: "v2.0", site: null };
    const entry = buildApiSearchEntries(pythonLikeFile(), v20).find(
      (e) => e.qualified === "pkg.Queue.put",
    );
    expect(entry?.href).toBe("/api/pkg/v2.0/Queue/put");
  });

  const entries = buildApiSearchEntries(pythonLikeFile(), at("pkg"));
  it("has name, qualified path, kind, summary, and href", () => {
    expect(entries.find((e) => e.qualified === "pkg.Queue.put")).toEqual({
      api: "pkg",
      apiTitle: "pkg",
      name: "put",
      qualified: "pkg.Queue.put",
      kind: "method",
      summary: "Add an item.",
      href: "/api/pkg/Queue/put",
    });
  });
  it("skips the root, private, inherited, and generated entries", () => {
    const names = entries.map((e) => e.name);
    expect(names).not.toContain("pkg");
    for (const hidden of ["_lock", "describe", "__init__"]) {
      expect(names).not.toContain(hidden);
    }
  });
  it("keeps re-exports and implicit modules reachable", () => {
    expect(entries.map((e) => e.href)).toContain("/api/pkg/Retry");
    expect(entries.map((e) => e.href)).toContain("/api/pkg/workers");
  });
  it("uses the language's own separator for Rust", () => {
    const rust = goSample("rust");
    if (!rust) return;
    const qualified = buildApiSearchEntries(rust, at(rust.name)).map(
      (e) => e.qualified,
    );
    expect(qualified).toContain("docyard_demo_rs::ops::sum");
  });
});

describe("searchApiEntries", () => {
  const entries = buildApiSearchEntries(pythonLikeFile(), at("pkg"));
  it("ranks an exact name before prefixes and path matches", () => {
    const hits = searchApiEntries(entries, "queue").map((e) => e.qualified);
    expect(hits[0]).toBe("pkg.Queue");
    expect(hits).toContain("pkg.Queue.put");
  });
  it("matches case-insensitively and by summary text", () => {
    expect(searchApiEntries(entries, "RUN")[0]?.name).toBe("run");
    expect(searchApiEntries(entries, "add an")[0]?.name).toBe("put");
  });
  it("returns nothing for an empty term and honors the limit", () => {
    expect(searchApiEntries(entries, "  ")).toEqual([]);
    expect(searchApiEntries(entries, "p", 2)).toHaveLength(2);
  });
  it("describes an entry by kind and summary", () => {
    expect(entryDescription(entries.find((e) => e.name === "put")!)).toBe(
      "method: Add an item.",
    );
    expect(entryDescription(entries.find((e) => e.name === "size")!)).toBe(
      "property",
    );
  });
});
