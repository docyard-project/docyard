import { describe, expect, it } from "vitest";
import { currentSiteNavigation, firstNavigationPath } from "./siteNavigation";

describe("currentSiteNavigation", () => {
  const tree = [
    { title: "Home", path: "/" },
    { title: "Guide", path: "/guide" },
    { title: "v1", path: "/v1", children: [{ title: "Old", path: "/v1/old" }] },
    { title: "v10 notes", path: "/v10-notes" },
  ];

  it("leaves out the landing page", () => {
    expect(currentSiteNavigation(tree, []).map((i) => i.path)).toEqual([
      "/guide",
      "/v1",
      "/v10-notes",
    ]);
  });

  it("leaves out the past site versions", () => {
    expect(currentSiteNavigation(tree, ["v1"]).map((i) => i.path)).toEqual([
      "/guide",
      "/v10-notes",
    ]);
  });
});

describe("firstNavigationPath", () => {
  it("takes the first entry's page", () => {
    expect(
      firstNavigationPath([
        { path: "/guide", page: undefined },
        { path: "/api" },
      ]),
    ).toBe("/guide");
  });

  it("takes the first child of a group without a page of its own", () => {
    expect(
      firstNavigationPath([
        {
          path: "/docs",
          page: false,
          children: [{ path: "/docs/start" }, { path: "/docs/more" }],
        },
      ]),
    ).toBe("/docs/start");
    expect(firstNavigationPath([{ path: "/docs", page: false }])).toBe("/docs");
  });

  it("gives null for an empty navigation", () => {
    expect(firstNavigationPath([])).toBeNull();
  });

  it("skips the legal pages", () => {
    const legal = {
      path: "/legal",
      page: false,
      children: [{ path: "/legal/license" }],
    };
    expect(firstNavigationPath([legal, { path: "/usage" }])).toBe("/usage");
    expect(firstNavigationPath([legal])).toBeNull();
  });
});
