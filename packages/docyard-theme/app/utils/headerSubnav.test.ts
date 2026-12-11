import { describe, expect, it } from "vitest";
import { headerLevels } from "./headerSubnav";

const page = (path: string, title = path) => ({ path, title });
const tree = [
  page("/start", "Start"),
  {
    path: "/blog",
    title: "Blog",
    children: [page("/blog/a", "A"), page("/blog/b", "B")],
  },
  {
    path: "/docs",
    title: "Docs",
    children: [
      page("/docs", "Docs"),
      page("/docs/install", "Install"),
      {
        path: "/docs/guide",
        title: "Guide",
        children: [page("/docs/guide/one", "One"), page("/docs/guide/two")],
      },
      {
        path: "/docs/api",
        title: "API",
        page: false,
        children: [page("/docs/api/x", "X")],
      },
    ],
  },
];

describe("headerLevels", () => {
  it("gives a section of plain pages no sub-header, and lists it in the sidebar", () => {
    const levels = headerLevels(tree, "/blog/a");
    expect(levels.subnav).toEqual([]);
    expect(levels.sidebar.map((it) => it.path)).toEqual(["/blog/a", "/blog/b"]);
  });

  it("gives a single page neither", () => {
    expect(headerLevels(tree, "/start")).toEqual({ subnav: [], sidebar: [] });
  });

  it("lists a section with groups in the sub-header, pages before groups kept in order", () => {
    const { subnav } = headerLevels(tree, "/docs/guide/one");
    expect(subnav.map((it) => [it.label, it.to, it.active])).toEqual([
      ["Overview", "/docs", false],
      ["Install", "/docs/install", false],
      ["Guide", "/docs/guide", true],
      ["API", "/docs/api/x", false],
    ]);
  });

  it("scopes the sidebar to the active group", () => {
    const { sidebar } = headerLevels(tree, "/docs/guide/two");
    expect(sidebar.map((it) => it.path)).toEqual([
      "/docs/guide/one",
      "/docs/guide/two",
    ]);
  });

  it("marks the section's own page, not every entry, on the section index", () => {
    const { subnav, sidebar } = headerLevels(tree, "/docs");
    expect(subnav.filter((it) => it.active).map((it) => it.label)).toEqual([
      "Overview",
    ]);
    // A page directly in the section lists its sibling pages, so the
    // sidebar does not come and go between them.
    expect(sidebar.map((it) => it.title)).toEqual(["Overview", "Install"]);
  });

  it("falls back to nothing outside the tree", () => {
    expect(headerLevels(tree, "/elsewhere")).toEqual({
      subnav: [],
      sidebar: [],
    });
  });
});
