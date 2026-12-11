import { describe, expect, it } from "vitest";
import { firstVersionSlug, versionRoutes } from "./versionRoutes";

describe("versionRoutes", () => {
  // Nothing links to a past version's pages, so the prerender crawler needs
  // each version's root to start from.
  it("lists the root of every version that brings content", () => {
    expect(
      versionRoutes(
        '[{"slug":"v1.1","tag":"v1.1.0","contentDir":"/a"},{"slug":"v1.0","tag":"v1.0.0","contentDir":"/b"}]',
      ),
    ).toEqual(["/v1.1", "/v1.0"]);
  });

  // A site that registers its own version content decides its own routes.
  it("leaves out versions without a content directory", () => {
    expect(versionRoutes('[{"slug":"v1","tag":"v1.0.0"}]')).toEqual([]);
  });

  it("is empty without versions or with unreadable input", () => {
    expect(versionRoutes(undefined)).toEqual([]);
    expect(versionRoutes("not json")).toEqual([]);
    expect(versionRoutes('{"slug":"v1"}')).toEqual([]);
  });
});

describe("firstVersionSlug", () => {
  // Markdoc's $docyard.version: the name of the site's first version slot.
  it("names the first version slot", () => {
    const raw = JSON.stringify([
      { slug: "v2.1", tag: "v2.1.0", contentDir: "" },
      { slug: "v2.0", tag: "v2.0.0", contentDir: "versions/v2.0" },
    ]);
    expect(firstVersionSlug(raw)).toBe("v2.1");
  });

  it("is empty on a single-version site or an unreadable value", () => {
    expect(firstVersionSlug(undefined)).toBe("");
    expect(firstVersionSlug("")).toBe("");
    expect(firstVersionSlug("[]")).toBe("");
    expect(firstVersionSlug("{")).toBe("");
    expect(firstVersionSlug('[{"tag":"v1"}]')).toBe("");
  });
});
