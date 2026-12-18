import { describe, expect, it } from "vitest";
import {
  addressSegment,
  anchorId,
  canonicalSlug,
  childId,
  displayPath,
  docyardLinkId,
  escapeIdSegment,
  idNames,
  idSlug,
  isValidId,
  joinId,
  parentId,
  slugToId,
  unescapeIdSegment,
} from "./apiId";

describe("id segments", () => {
  it.each([
    ["plain_name1", "plain_name1"],
    ["[Symbol.iterator]", "%5BSymbol%2Eiterator%5D"],
    ["a~b", "a%7Eb"],
    ["100%", "100%25"],
    ["é", "é"],
    ["/pets/{id}", "%2Fpets%2F%7Bid%7D"],
  ])("escapes %s", (name, escaped) => {
    expect(escapeIdSegment(name)).toBe(escaped);
    expect(unescapeIdSegment(escaped)).toBe(name);
    expect(isValidId(escaped)).toBe(true);
  });

  it("builds and takes apart ids", () => {
    const id = joinId(["pkg", "Class", "[Symbol.iterator]"]);
    expect(idNames(id)).toEqual(["pkg", "Class", "[Symbol.iterator]"]);
    expect(parentId(id)).toBe("pkg.Class");
    expect(parentId("pkg")).toBe("");
    expect(childId("", "pkg")).toBe("pkg");
    expect(childId("pkg", "a b")).toBe("pkg.a%20b");
    expect(idNames("p.point~macro")).toEqual(["p", "point"]);
  });

  it("rejects malformed ids", () => {
    for (const bad of ["", "a..b", "a.", "a b", "a::b", "a/b", "a~", "a%2"]) {
      expect(isValidId(bad)).toBe(false);
    }
    expect(isValidId("p.from~2")).toBe(true);
  });
});

describe("slugs", () => {
  it("drops the root segment and restores it", () => {
    expect(idSlug("pkg.Class.m")).toEqual(["Class", "m"]);
    expect(slugToId("pkg", ["Class", "m"])).toBe("pkg.Class.m");
    expect(idSlug("pkg")).toEqual([]);
    expect(slugToId("pkg", [])).toBe("pkg");
  });

  // Cloudflare's static assets serve a file only at the spelling
  // encodeURIComponent gives its decoded name, and redirect any other.
  it("spells a segment as encodeURIComponent spells its name", () => {
    expect(addressSegment("%28%29")).toBe("()");
    expect(addressSegment("n%21%27%2A")).toBe("n!'*");
    expect(addressSegment("$x$")).toBe("%24x%24");
    expect(addressSegment("a%7Cb%3A%20c")).toBe("a%7Cb%3A%20c");
    expect(addressSegment("Class")).toBe("Class");
    expect(addressSegment("café")).toBe("café");
    expect(addressSegment("point~macro")).toBe("point~macro");
    expect(addressSegment("%24~2")).toBe("%24~2");
    // Unescaped, a dot or a tilde would read as a separator or a tag.
    expect(addressSegment("a%2Eb%7Ec")).toBe("a%2Eb%7Ec");
  });

  it("canonicalizes request slugs", () => {
    expect(canonicalSlug(["jobs", ""])).toEqual({
      slug: ["jobs"],
      canonical: false,
    });
    expect(canonicalSlug(["Widget.name"])).toEqual({
      slug: ["Widget", "name"],
      canonical: false,
    });
    // How a reserved character is spelled is not a difference that deserves a
    // redirect: a router may turn "%3A" into ":" and back, so the slug is
    // normalized but still canonical.
    expect(canonicalSlug(["a%5bb%5d"])).toEqual({
      slug: ["a%5Bb%5D"],
      canonical: true,
    });
    expect(canonicalSlug(["JsonObject", "[key:%20string]"])).toEqual({
      slug: ["JsonObject", "%5Bkey%3A%20string%5D"],
      canonical: true,
    });
    expect(canonicalSlug(["x~macro"]).slug).toEqual(["x~macro"]);
    expect(canonicalSlug(["Widget", "name"]).canonical).toBe(true);
    expect(canonicalSlug([])).toEqual({ slug: [], canonical: true });
  });

  it("makes anchors and display paths", () => {
    expect(anchorId("p.C.%5Bx%5D")).toBe("m-_5Bx_5D");
    expect(anchorId("p.C.m")).toBe("m-m");
    expect(displayPath("rust", ["c", "ops", "f"])).toBe("c::ops::f");
    expect(displayPath("python", ["p", "f"])).toBe("p.f");
  });

  it("reads docyard links", () => {
    expect(docyardLinkId("docyard:pkg.Class#x")).toBe("pkg.Class");
    expect(docyardLinkId("https://example.org")).toBeNull();
    expect(docyardLinkId("docyard:")).toBeNull();
  });
});
