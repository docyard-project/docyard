import { describe, expect, it } from "vitest";
import {
  activeSectionTab,
  activeSectionItems,
  activeTopLevelTitle,
  buildSearchNavigation,
  filterNavigation,
  markActiveLink,
  navListsPage,
  openAllGroups,
  demoteRepeatedTitleSections,
  deriveSidebarSections,
  flattenNavigation,
  flattenSidebarSections,
  foldCodeSections,
  groupSidebarSections,
  markOpenGroups,
  navItemContainsRoute,
  openGroupSignature,
  relabelSelfChildren,
  sectionTabs,
  sidebarSections,
  type SidebarNavItem,
} from "./sidebarSections";

const items: SidebarNavItem[] = [
  { title: "About", path: "/about" },
  {
    title: "Blog",
    path: "/blog",
    children: [{ title: "Post", path: "/blog/post" }],
  },
  { title: "Contact", path: "/contact" },
  { title: "Quarto", path: "/quarto" },
  { title: "Roadmap", path: "/roadmap" },
];

describe("groupSidebarSections", () => {
  it("returns the input as one unlabeled section when nothing is configured", () => {
    expect(groupSidebarSections(items, undefined)).toEqual([{ items }]);
    expect(groupSidebarSections(items, [])).toEqual([{ items }]);
  });

  it("orders items by the configured paths within each section", () => {
    const result = groupSidebarSections(items, [
      { label: "About", paths: ["/roadmap", "/about"] },
    ]);
    expect(result[0]).toEqual({
      label: "About",
      items: [items[4], items[0]],
    });
  });

  it("puts unlisted items in a trailing unlabeled section in original order", () => {
    const result = groupSidebarSections(items, [
      { label: "Writing", paths: ["/blog"] },
    ]);
    expect(result).toHaveLength(2);
    expect(result[1]!.label).toBeUndefined();
    expect(result[1]!.items.map((i) => i.path)).toEqual([
      "/about",
      "/contact",
      "/quarto",
      "/roadmap",
    ]);
  });

  it("skips unknown paths and drops sections left empty", () => {
    const result = groupSidebarSections(items, [
      { label: "Ghost", paths: ["/missing"] },
      { label: "Showcases", paths: ["/missing", "/quarto"] },
    ]);
    expect(result.map((s) => s.label)).toEqual(["Showcases", undefined]);
    expect(result[0]!.items.map((i) => i.path)).toEqual(["/quarto"]);
  });

  it("lists an item only once even if several sections name it", () => {
    const result = groupSidebarSections(items, [
      { label: "A", paths: ["/quarto"] },
      { label: "B", paths: ["/quarto", "/about"] },
    ]);
    expect(result[1]!.items.map((i) => i.path)).toEqual(["/about"]);
  });

  it('adds a Home entry for the "/" path', () => {
    const result = groupSidebarSections(items, [{ paths: ["/"] }]);
    expect(result[0]).toEqual({
      label: undefined,
      items: [{ title: "Home", path: "/", icon: "i-lucide-house" }],
    });
    const custom = groupSidebarSections(items, [{ paths: ["/"] }], {
      title: "Start",
      icon: "i-lucide-rocket",
    });
    expect(custom[0]!.items[0]).toMatchObject({
      title: "Start",
      icon: "i-lucide-rocket",
    });
  });

  it("leaves no trailing section when every item is listed", () => {
    const result = groupSidebarSections(items, [
      { label: "All", paths: items.map((i) => i.path!) },
    ]);
    expect(result).toHaveLength(1);
  });
});

// Navigation shaped like the demo site: alphabetical top level, as the
// content collection returns it, with page-less groups for blog, legal, and
// papers.
const site: (SidebarNavItem & { page?: boolean })[] = [
  { title: "About", path: "/about" },
  {
    title: "Blog",
    path: "/blog",
    page: false,
    children: [
      { title: "Post A", path: "/blog/a" },
      { title: "Post B", path: "/blog/b" },
    ],
  },
  { title: "Contact", path: "/contact" },
  {
    title: "Legal",
    path: "/legal",
    page: false,
    children: [{ title: "Privacy", path: "/legal/privacy" }],
  },
  { title: "Notebook", path: "/notebook" },
  {
    title: "Papers",
    path: "/papers",
    page: false,
    children: [{ title: "Paper", path: "/papers/p" }],
  },
  { title: "Quarto", path: "/quarto" },
  { title: "References", path: "/references" },
  { title: "Roadmap", path: "/roadmap" },
];
const siteSections = [
  { paths: ["/"] },
  { label: "Showcases", paths: ["/quarto", "/notebook", "/references"] },
  { label: "Writing", paths: ["/blog", "/papers"] },
  { label: "About", paths: ["/about", "/roadmap", "/contact", "/legal"] },
];

describe("flattenSidebarSections", () => {
  it("follows the sidebar order from top to bottom", () => {
    const flat = flattenSidebarSections(
      groupSidebarSections(site, siteSections),
    );
    expect(flat.map((l) => l.path)).toEqual([
      "/",
      "/quarto",
      "/notebook",
      "/references",
      "/blog/a",
      "/blog/b",
      "/papers/p",
      "/about",
      "/roadmap",
      "/contact",
      "/legal/privacy",
    ]);
  });

  it("keeps the navigation order when no sections are configured", () => {
    const flat = flattenSidebarSections(groupSidebarSections(site, undefined));
    expect(flat.map((l) => l.path)).toEqual(
      flattenNavigation(site).map((l) => l.path),
    );
    expect(flat[0]!.path).toBe("/about");
    expect(flat[1]!.path).toBe("/blog/a");
  });

  it("skips page-less groups but keeps groups with their own page", () => {
    const flat = flattenNavigation([
      {
        title: "Guide",
        path: "/guide",
        children: [{ title: "Step", path: "/guide/step" }],
      },
      { title: "Group", path: "/group", page: false, children: [] },
    ]);
    expect(flat.map((l) => l.path)).toEqual(["/guide", "/guide/step"]);
  });
});

describe("navItemContainsRoute / markOpenGroups", () => {
  it("matches the item, its descendants, and paths below it", () => {
    const blog = site[1]!;
    expect(navItemContainsRoute(blog, "/blog/a")).toBe(true);
    expect(navItemContainsRoute(blog, "/blog")).toBe(true);
    expect(navItemContainsRoute(blog, "/blog/page/2")).toBe(true);
    expect(navItemContainsRoute(blog, "/blogging")).toBe(false);
    expect(navItemContainsRoute({ path: "/" }, "/quarto")).toBe(false);
  });

  it("opens only the groups that contain the current page", () => {
    const marked = markOpenGroups(site, "/papers/p");
    const open = marked
      .filter((i) => i.children?.length)
      .map((i) => [i.path, i.defaultOpen]);
    expect(open).toEqual([
      ["/blog", false],
      ["/legal", false],
      ["/papers", true],
    ]);
    expect(marked[0]).toBe(site[0]);
  });

  it("changes its signature only when the open groups change", () => {
    expect(openGroupSignature(site, "/blog/a")).toBe("/blog");
    expect(openGroupSignature(site, "/blog/b")).toBe("/blog");
    expect(openGroupSignature(site, "/quarto")).toBe("");
  });
});

describe("buildSearchNavigation", () => {
  it("lists top-level pages under section labels, then nested groups", () => {
    const nav = buildSearchNavigation(groupSidebarSections(site, siteSections));
    expect(nav.map((n) => [n.title, n.path])).toEqual([
      ["", "section:0"],
      ["Showcases", "section:Showcases"],
      ["About", "section:About"],
      ["Blog", "/blog"],
      ["Papers", "/papers"],
      ["Legal", "/legal"],
    ]);
    expect(nav[0]!.children!.map((c) => c.path)).toEqual(["/"]);
    expect(nav[2]!.children!.map((c) => c.path)).toEqual([
      "/about",
      "/roadmap",
      "/contact",
    ]);
  });
});

describe("demoteRepeatedTitleSections", () => {
  it("demotes an h1 section that repeats the page title", () => {
    const files = [
      { id: "/nb", title: "Notebook", level: 1 },
      { id: "/nb#notebook", title: "Notebook", level: 1 },
      { id: "/nb#other", title: "Other", level: 1 },
      { id: "/nb#sub", title: "Notebook", level: 2 },
    ];
    expect(demoteRepeatedTitleSections(files).map((f) => f.level)).toEqual([
      1, 2, 1, 2,
    ]);
  });
});

const tree = [
  { title: "Getting started", path: "/getting-started" },
  {
    title: "Guide",
    path: "/guide",
    children: [
      { title: "Guide", path: "/guide" },
      { title: "Install", path: "/guide/install" },
      {
        title: "Tutorials",
        path: "/guide/tutorials",
        children: [
          { title: "Tutorials", path: "/guide/tutorials" },
          { title: "First steps", path: "/guide/tutorials/first" },
        ],
      },
    ],
  },
  { title: "API", path: "/api" },
  { title: "Changelog", path: "/changelog" },
];

describe("sidebarSections", () => {
  it("turns items with children into fixed sections", () => {
    const blocks = sidebarSections(tree);
    expect(blocks.map((b) => b.kind)).toEqual(["pages", "section", "pages"]);
    const section = blocks[1];
    expect(section?.kind === "section" && section.item.title).toBe("Guide");
  });

  it("groups consecutive childless items into one list", () => {
    const blocks = sidebarSections(tree);
    const last = blocks[2];
    expect(last?.kind === "pages" && last.items.map((i) => i.title)).toEqual([
      "API",
      "Changelog",
    ]);
  });

  it("labels self-children Overview at every depth", () => {
    const blocks = sidebarSections(tree);
    const section = blocks[1];
    if (section?.kind !== "section") throw new Error("expected a section");
    expect(section.children.map((c) => c.title)).toEqual([
      "Overview",
      "Install",
      "Tutorials",
    ]);
    expect(section.children[2]?.children?.map((c) => c.title)).toEqual([
      "Overview",
      "First steps",
    ]);
  });

  it("returns no blocks for an empty tree", () => {
    expect(sidebarSections([])).toEqual([]);
  });
});

describe("relabelSelfChildren", () => {
  it("leaves the top level untouched without a parent path", () => {
    const out = relabelSelfChildren([{ title: "Home", path: "/" }]);
    expect(out[0]?.title).toBe("Home");
  });

  it("does not mutate its input", () => {
    const input = [
      { title: "A", path: "/a", children: [{ title: "A", path: "/a" }] },
    ];
    relabelSelfChildren(input);
    expect(input[0]?.children[0]?.title).toBe("A");
  });
});

describe("deriveSidebarSections", () => {
  it("labels fixed sections and leaves page runs unlabeled", () => {
    const sections = deriveSidebarSections(tree);
    expect(sections.map((s) => s.label)).toEqual([
      undefined,
      "Guide",
      undefined,
    ]);
    expect(sections[1]?.items[0]?.title).toBe("Overview");
  });

  it("passes on that an entry's title is a code symbol", () => {
    const sections = deriveSidebarSections([
      {
        title: "pkg",
        path: "/api/pkg",
        code: true,
        children: [{ title: "f", path: "/api/pkg/f", code: true }],
      },
      {
        title: "Guide",
        path: "/guide",
        children: [{ title: "A", path: "/a" }],
      },
    ]);
    expect(sections.map((s) => s.code)).toEqual([true, undefined]);
  });
});

describe("foldCodeSections", () => {
  const module = (name: string): SidebarNavItem => ({
    title: name,
    path: `/api/pkg/${name}`,
    code: true,
    children: [{ title: "f", path: `/api/pkg/${name}/f`, code: true }],
  });
  const sections = deriveSidebarSections([
    { title: "Overview", path: "/api/pkg" },
    module("a"),
    module("b"),
    module("c"),
    {
      title: "Guide",
      path: "/guide",
      children: [{ title: "Install", path: "/guide/install" }],
    },
    module("d"),
  ]);
  const shape = (route: string) =>
    foldCodeSections(sections, route).map((section) => [
      section.label,
      section.items.map((item) => item.title),
    ]);

  it("keeps the section of the current module and folds the others", () => {
    expect(shape("/api/pkg/b/f")).toEqual([
      [undefined, ["Overview"]],
      [undefined, ["a"]],
      ["b", ["f"]],
      [undefined, ["c"]],
      ["Guide", ["Install"]],
      [undefined, ["d"]],
    ]);
  });

  it("folds every module on a page outside them", () => {
    expect(shape("/api/pkg")).toEqual([
      [undefined, ["Overview"]],
      [undefined, ["a", "b", "c"]],
      ["Guide", ["Install"]],
      [undefined, ["d"]],
    ]);
  });

  it("makes a folded section a group with its entries and address", () => {
    const [, folded] = foldCodeSections(sections, "/api/pkg");
    expect(folded!.items[0]).toEqual({
      title: "a",
      path: "/api/pkg/a",
      code: true,
      page: false,
      children: sections[1]!.items,
    });
  });
});

describe("filterNavigation / openAllGroups", () => {
  const tree: SidebarNavItem[] = [
    { title: "Install", path: "/install" },
    {
      title: "Guides",
      path: "/guides",
      children: [
        { title: "Writing pages", path: "/guides/pages" },
        {
          title: "Advanced",
          path: "/guides/advanced",
          children: [{ title: "Custom pages", path: "/guides/advanced/c" }],
        },
        { title: "Deploy", path: "/guides/deploy" },
      ],
    },
  ];

  it("returns the tree unchanged for an empty query", () => {
    expect(filterNavigation(tree, "  ")).toBe(tree);
  });

  it("keeps matches and their ancestors only", () => {
    expect(filterNavigation(tree, "PAGES")).toEqual([
      {
        title: "Guides",
        path: "/guides",
        children: [
          { title: "Writing pages", path: "/guides/pages" },
          {
            title: "Advanced",
            path: "/guides/advanced",
            children: [{ title: "Custom pages", path: "/guides/advanced/c" }],
          },
        ],
      },
    ]);
  });

  it("keeps the whole subtree of a matching group", () => {
    expect(filterNavigation(tree, "guides")).toEqual([tree[1]]);
  });

  it("returns an empty list when nothing matches", () => {
    expect(filterNavigation(tree, "zzz")).toEqual([]);
  });

  it("opens every group", () => {
    const open = openAllGroups(tree);
    expect(open[1]!.defaultOpen).toBe(true);
    expect(open[1]!.children![1]!.defaultOpen).toBe(true);
    expect(open[0]).toBe(tree[0]);
  });
});

describe("markActiveLink / activeTopLevelTitle", () => {
  it("marks only the leaf at the current route", () => {
    const marked = markActiveLink(site, "/blog/a/");
    const blog = marked[1]!;
    expect(blog["aria-current"]).toBeUndefined();
    expect(blog.children!.map((c) => c["aria-current"])).toEqual([
      "page",
      undefined,
    ]);
    expect(marked[0]).toBe(site[0]);
  });

  it("finds the active top-level title", () => {
    expect(activeTopLevelTitle(site, "/papers/p")).toBe("Papers");
    expect(activeTopLevelTitle(site, "/")).toBeUndefined();
    expect(activeTopLevelTitle(site, "/quarto")).toBeUndefined();
  });
});

describe("navListsPage", () => {
  it("finds page links at any depth, not group entries", () => {
    expect(navListsPage(site, "/blog/a/")).toBe(true);
    expect(navListsPage(site, "/quarto")).toBe(true);
    expect(navListsPage(site, "/blog")).toBe(false);
    expect(navListsPage(site, "/nowhere")).toBe(false);
  });
});

describe("sectionTabs / activeSectionTab", () => {
  const tree: SidebarNavItem[] = [
    { title: "Components", path: "/components" },
    { title: "Quarto", path: "/quarto" },
    {
      title: "Blog",
      path: "/blog",
      children: [{ title: "Post", path: "/blog/post" }],
    },
    { title: "About", path: "/about" },
  ];
  const configured = groupSidebarSections(tree, [
    { paths: ["/"] },
    { label: "Showcases", paths: ["/components", "/quarto"] },
    { label: "Writing", paths: ["/blog"] },
  ]);
  const labels = (sections: Parameters<typeof sectionTabs>[0]) =>
    sectionTabs(sections).map((tab) => tab.label);
  const sidebar = (route: string) =>
    activeSectionTab(sectionTabs(configured), route)?.items.map(
      (item) => item.path,
    );

  it("gives each labeled section a tab, and each loose page its own", () => {
    expect(labels(configured)).toEqual(["Showcases", "Writing", "About"]);
  });

  it("gives the landing page no tab, since the logo links there", () => {
    expect(sidebar("/")).toBeUndefined();
  });

  it("lists only the active section in the sidebar", () => {
    expect(sidebar("/quarto")).toEqual(["/components", "/quarto"]);
    expect(sidebar("/blog/post")).toEqual(["/blog"]);
  });

  it("lists nothing for a section that is a single page", () => {
    expect(sidebar("/about")).toEqual([]);
  });

  it("has no active tab on a page outside every section", () => {
    expect(sidebar("/benchmarks")).toBeUndefined();
  });

  it("keeps an unlisted folder's tab active on all of its pages", () => {
    const tabs = sectionTabs(
      groupSidebarSections(tree, [
        { label: "Showcases", paths: ["/components", "/quarto"] },
      ]),
    );
    const active = activeSectionTab(tabs, "/blog/unlisted-post");
    expect(active?.label).toBe("Blog");
    expect(active?.items.map((item) => item.path)).toEqual(["/blog/post"]);
  });

  it("prefers the closest match when one tab's path prefixes another's", () => {
    // An archived version: its index page's path holds every other page's.
    const tabs = sectionTabs(
      deriveSidebarSections<SidebarNavItem>([
        { title: "Home (v1)", path: "/v1" },
        { title: "References (v1)", path: "/v1/references" },
      ]),
    );
    const active = (route: string) => activeSectionTab(tabs, route)?.label;
    expect(active("/v1/references")).toBe("References (v1)");
    expect(active("/v1")).toBe("Home (v1)");
  });

  it("works on sections derived from the content tree", () => {
    const derived = deriveSidebarSections<SidebarNavItem>([
      { title: "Getting Started", path: "/getting-started" },
      {
        title: "Docs",
        path: "/docs",
        children: [
          { title: "Docs", path: "/docs" },
          { title: "Design", path: "/docs/design" },
        ],
      },
    ]);
    expect(labels(derived)).toEqual(["Getting Started", "Docs"]);
    const docs = activeSectionTab(sectionTabs(derived), "/docs/design");
    expect(docs?.items.map((item) => item.title)).toEqual([
      "Overview",
      "Design",
    ]);
  });
});

describe("activeSectionItems", () => {
  const tree: SidebarNavItem[] = [
    { title: "Start", path: "/start" },
    {
      title: "Blog",
      path: "/blog",
      children: [
        { title: "A", path: "/blog/a" },
        { title: "B", path: "/blog/b" },
      ],
    },
    {
      title: "Docs",
      path: "/docs",
      children: [
        { title: "Docs", path: "/docs" },
        { title: "Install", path: "/docs/install" },
        {
          title: "Guide",
          path: "/docs/guide",
          children: [
            { title: "One", path: "/docs/guide/one" },
            { title: "Two", path: "/docs/guide/two" },
          ],
        },
      ],
    },
  ];

  it("lists the children of the section holding the page", () => {
    expect(activeSectionItems(tree, "/blog/b").map((it) => it.path)).toEqual([
      "/blog/a",
      "/blog/b",
    ]);
  });

  it("keeps groups whole, so each can head its own sidebar section", () => {
    const items = activeSectionItems(tree, "/docs/guide/two");
    expect(items.map((it) => it.title)).toEqual([
      "Overview",
      "Install",
      "Guide",
    ]);
    expect(items[2]?.children?.map((it) => it.path)).toEqual([
      "/docs/guide/one",
      "/docs/guide/two",
    ]);
  });

  it("is empty for a page that is a section of its own", () => {
    expect(activeSectionItems(tree, "/start")).toEqual([]);
  });

  it("is empty outside the tree", () => {
    expect(activeSectionItems(tree, "/elsewhere")).toEqual([]);
  });
});
