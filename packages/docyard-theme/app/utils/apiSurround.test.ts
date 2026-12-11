import { describe, expect, it } from "vitest";
import type { ItemSummary } from "../types/docyard-api";
import type { ApiMount } from "./apiRoute";
import { siblingSurround } from "./apiSurround";

const PKG: ApiMount = { name: "pkg", version: null, site: null };

const s = (name: string, order: number): ItemSummary => ({
  id: `pkg.${name}`,
  name,
  kind: "function",
  slug: [name],
  order,
  deprecated: false,
});
const siblings = [s("a", 0), s("b", 1), s("c", 2)];

describe("siblingSurround", () => {
  it("links the neighbors inside the API", () => {
    expect(siblingSurround(PKG, siblings, "pkg.b")).toEqual([
      { title: "a", path: "/api/pkg/a" },
      { title: "c", path: "/api/pkg/c" },
    ]);
  });
  it("links the neighbors inside the page's version", () => {
    const v20: ApiMount = { name: "pkg", version: "v2.0", site: null };
    expect(siblingSurround(v20, siblings, "pkg.b")[1]).toEqual({
      title: "c",
      path: "/api/pkg/v2.0/c",
    });
  });
  it("has no neighbor at the ends of the list", () => {
    expect(siblingSurround(PKG, siblings, "pkg.a")[0]).toBeNull();
    expect(siblingSurround(PKG, siblings, "pkg.c")[1]).toBeNull();
  });
  it("has none for an item that is not listed, or an empty list", () => {
    expect(siblingSurround(PKG, siblings, "pkg.x")).toEqual([null, null]);
    expect(siblingSurround(PKG, [], "pkg.a")).toEqual([null, null]);
  });
});
