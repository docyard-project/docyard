import { describe, expect, it } from "vitest";
import { pythonLikeFile } from "../../test/fixtures/apiFiles";
import { apiMountOfPath, apiNavLinks, type ApiManifest } from "./apiFile";
import {
  buildApiNavNodes,
  buildApiTreeRows,
  markApiAncestors,
  mergeApiNav,
} from "./apiNav";
import {
  apiBreadcrumbOptions,
  buildBreadcrumbTrail,
  titleCaseSlug,
  type BreadcrumbNavNode,
} from "./breadcrumbs";

const tree: BreadcrumbNavNode[] = [
  {
    title: "Guide",
    path: "/guide",
    children: [
      { title: "Guide", path: "/guide" },
      {
        title: "Authoring",
        path: "/guide/authoring",
        page: false,
        children: [
          { title: "Callouts and Asides", path: "/guide/authoring/callouts" },
        ],
      },
    ],
  },
  { title: "Blog", path: "/blog/" },
];

const home = { homeLabel: "Docs" };

describe("titleCaseSlug", () => {
  it("title-cases hyphen and underscore separated words", () => {
    expect(titleCaseSlug("getting-started")).toBe("Getting Started");
    expect(titleCaseSlug("api_ref")).toBe("Api Ref");
  });
  it("decodes percent-encoding", () => {
    expect(titleCaseSlug("caf%C3%A9")).toBe("Café");
  });
});

describe("buildBreadcrumbTrail", () => {
  it("labels crumbs with navigation titles, not slugs", () => {
    expect(
      buildBreadcrumbTrail("/guide/authoring/callouts", tree, home),
    ).toEqual([
      { label: "Docs", to: "/" },
      { label: "Guide", to: "/guide" },
      { label: "Authoring" },
      { label: "Callouts and Asides", current: true },
    ]);
  });

  it("prefers the page's own title for the current crumb", () => {
    const trail = buildBreadcrumbTrail("/guide/authoring/callouts", tree, {
      ...home,
      currentTitle: "Callouts",
    });
    expect(trail.at(-1)).toEqual({ label: "Callouts", current: true });
  });

  it("title-cases segments missing from the tree and does not link them", () => {
    expect(buildBreadcrumbTrail("/notes/first-steps/", tree, home)).toEqual([
      { label: "Docs", to: "/" },
      { label: "Notes" },
      { label: "First Steps", current: true },
    ]);
  });

  it("reads unknown API segments as item names and links them when asked", () => {
    expect(
      buildBreadcrumbTrail("/api/pkg/my_module/MyClass", tree, {
        ...home,
        fallback: "identifier",
        linkUnknown: true,
      }),
    ).toEqual([
      { label: "Docs", to: "/" },
      { label: "api", to: "/api" },
      { label: "pkg", to: "/api/pkg" },
      { label: "my_module", to: "/api/pkg/my_module" },
      { label: "MyClass", current: true },
    ]);
  });

  it("links each crumb where `href` says its page is", () => {
    // A version's index keeps its trailing slash, and an API's own path
    // leads to its latest version.
    const canonical: Record<string, string> = {
      "/api/pkg": "/api/pkg/v2.0/",
      "/api/pkg/v1.4": "/api/pkg/v1.4/",
    };
    expect(
      buildBreadcrumbTrail("/api/pkg/v1.4/Queue/put", tree, {
        ...home,
        fallback: "identifier",
        linkUnknown: (prefix) => prefix !== "/api",
        href: (prefix) => canonical[prefix] ?? prefix,
      }),
    ).toEqual([
      { label: "Docs", to: "/" },
      { label: "api" },
      { label: "pkg", to: "/api/pkg/v2.0/" },
      { label: "v1.4", to: "/api/pkg/v1.4/" },
      { label: "Queue", to: "/api/pkg/v1.4/Queue" },
      { label: "put", current: true },
    ]);
  });

  it("shows an escaped, disambiguated id segment as the item's own name", () => {
    const trail = buildBreadcrumbTrail(
      "/api/pkg/Widget%20Tools/caf%C3%A9~2",
      [],
      {
        ...home,
        fallback: "identifier",
        linkUnknown: true,
      },
    );
    expect(trail.map((c) => c.label)).toEqual([
      "Docs",
      "api",
      "pkg",
      "Widget Tools",
      "café",
    ]);
  });

  it("prefers navigation titles and explicit labels to the fallback", () => {
    const api: BreadcrumbNavNode[] = [
      { title: "Demo (Python)", path: "/api/demo_py" },
      { title: "JobQueue", path: "/api/demo_py/JobQueue" },
    ];
    const trail = buildBreadcrumbTrail("/api/demo_py/JobQueue/put", api, {
      ...home,
      fallback: "identifier",
      labels: { "/api": "API reference" },
      linkUnknown: (prefix) => prefix !== "/api",
    });
    expect(trail).toEqual([
      { label: "Docs", to: "/" },
      { label: "API reference" },
      { label: "Demo (Python)", to: "/api/demo_py" },
      { label: "JobQueue", to: "/api/demo_py/JobQueue" },
      { label: "put", current: true },
    ]);
  });

  it("matches navigation paths regardless of trailing slash, query, and hash", () => {
    expect(buildBreadcrumbTrail("/blog/post?x=1#top", tree, home)).toEqual([
      { label: "Docs", to: "/" },
      { label: "Blog", to: "/blog" },
      { label: "Post", current: true },
    ]);
  });

  it("returns only the home crumb, as current, on the home page", () => {
    expect(buildBreadcrumbTrail("/", tree, home)).toEqual([
      { label: "Docs", current: true },
    ]);
  });
});

describe("apiBreadcrumbOptions", () => {
  const manifest: ApiManifest = {
    apis: [
      {
        name: "pkg",
        title: "Package",
        versions: {
          latest: "v2.0",
          versions: [
            { slug: "v2.0", version: "v2.0.3", unreleased: false },
            { slug: "v1.4", version: "1.4.9", unreleased: false },
          ],
        },
      },
      { name: "plain", title: "Plain", versions: null },
    ],
    sites: {},
  };
  const content: BreadcrumbNavNode[] = [{ title: "Guide", path: "/guide" }];

  // The tree the sidebar and the breadcrumbs read (see useDocyardApiNav).
  function navigation(path: string): BreadcrumbNavNode[] {
    const mount = apiMountOfPath(path, manifest);
    const rows = buildApiTreeRows(pythonLikeFile());
    const nodes = markApiAncestors(
      buildApiNavNodes(apiNavLinks(manifest, null), mount, rows),
      path,
    );
    return mergeApiNav(content, nodes);
  }
  function trail(path: string, title?: string) {
    const options = apiBreadcrumbOptions(path, manifest, "Docs", title);
    expect(options).not.toBeNull();
    return buildBreadcrumbTrail(path, navigation(path), options!);
  }

  it("names the API by its title and the version by its slug", () => {
    expect(trail("/api/pkg/v1.4/Queue/put", "pkg.Queue.put")).toEqual([
      { label: "Docs", to: "/" },
      { label: "API reference" },
      { label: "Package", to: "/api/pkg/v2.0/" },
      { label: "v1.4", to: "/api/pkg/v1.4/" },
      { label: "Queue", to: "/api/pkg/v1.4/Queue" },
      { label: "put", current: true },
    ]);
  });

  it("ends a version's index with the version", () => {
    expect(trail("/api/pkg/v1.4/", "Package")).toEqual([
      { label: "Docs", to: "/" },
      { label: "API reference" },
      { label: "Package", to: "/api/pkg/v2.0/" },
      { label: "v1.4", current: true },
    ]);
  });

  it("keeps an unversioned API's trail", () => {
    expect(trail("/api/plain", "Plain overview")).toEqual([
      { label: "Docs", to: "/" },
      { label: "API reference" },
      { label: "Plain overview", current: true },
    ]);
  });

  it("is null outside the APIs", () => {
    expect(apiBreadcrumbOptions("/guide", manifest, "Docs")).toBeNull();
  });
});
