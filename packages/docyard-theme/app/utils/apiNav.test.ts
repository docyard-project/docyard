import { describe, expect, it } from "vitest";
import {
  goSample,
  makeFile,
  openApiLikeFile,
  pythonLikeFile,
} from "../../test/fixtures/apiFiles";
import {
  buildApiNavNodes,
  buildApiTreeRows,
  markApiAncestors,
  mergeApiNav,
  nestApiTree,
  restrictToApi,
} from "./apiNav";
import type { ApiMount } from "./apiRoute";
import { markActiveLink, markOpenGroups } from "./sidebarSections";

describe("buildApiTreeRows", () => {
  it("nests by module path and lists type members", () => {
    const rows = buildApiTreeRows(pythonLikeFile());
    expect(rows).toEqual([
      [0, "workers", "workers"],
      [1, "run", "workers/run"],
      [1, "Retry", "workers/Retry"],
      [0, "Base", "Base"],
      [0, "Queue", "Queue"],
      [1, "put", "Queue/put"],
      [1, "size", "Queue/size"],
      [0, "Retry", "Retry"],
      [0, "deprecated_fn", "deprecated_fn"],
    ]);
  });

  it("leaves out private, inherited, and generated members", () => {
    const names = buildApiTreeRows(pythonLikeFile()).map((r) => r[1]);
    for (const hidden of ["_lock", "describe", "__init__"]) {
      expect(names).not.toContain(hidden);
    }
  });

  it("keeps implicit parent modules so intermediate routes are listed", () => {
    expect(buildApiTreeRows(pythonLikeFile())[0]).toEqual([
      0,
      "workers",
      "workers",
    ]);
  });

  it("nests tags and operations of an OpenAPI file, schemas without fields", () => {
    const names = buildApiTreeRows(openApiLikeFile()).map((r) => r.join(":"));
    expect(names).toContain("0:Widgets:Widgets");
    expect(names).toContain("1:listWidgets:Widgets/listWidgets");
    expect(names).toContain("1:Widget:schemas/Widget");
    expect(names.some((n) => n.includes("schemas/Widget/id"))).toBe(false);
  });

  it("covers the sample files", () => {
    for (const name of ["python", "rust", "typescript", "openapi"]) {
      const file = goSample(name);
      if (!file) continue;
      const rows = buildApiTreeRows(file);
      expect(rows.length, name).toBeGreaterThan(0);
      expect(rows[0]![0], name).toBe(0);
    }
  });
});

const plainMount = (name: string): ApiMount => ({
  name,
  version: null,
  site: null,
});
const v20: ApiMount = { name: "pkg", version: "v2.0", site: null };

describe("nestApiTree", () => {
  const rows = buildApiTreeRows(pythonLikeFile());
  const node = nestApiTree(plainMount("pkg"), "Package", rows);
  const queue = node.children?.find((c) => c.title === "Queue");

  it("makes groups with a same-path Overview child, leaves for the rest", () => {
    expect(node.path).toBe("/api/pkg");
    expect(node.page).toBe(false);
    expect(node.children?.[0]).toEqual({ title: "Overview", path: "/api/pkg" });
    expect(queue?.page).toBe(false);
    expect(queue?.children?.map((c) => c.title)).toEqual([
      "Overview",
      "put",
      "size",
    ]);
    expect(queue?.children?.[0]?.path).toBe("/api/pkg/Queue");
    const base = node.children?.find((c) => c.title === "Base");
    expect(base).toEqual({ title: "Base", path: "/api/pkg/Base", code: true });
  });

  it("marks symbols as code, and leaves Overview and prose titles plain", () => {
    expect(queue?.code).toBe(true);
    expect(queue?.children?.map((c) => [c.title, c.code])).toEqual([
      ["Overview", undefined],
      ["put", true],
      ["size", true],
    ]);
    // An API titled with its own name is a package name, a symbol too.
    expect(nestApiTree(plainMount("pkg"), "pkg", rows).code).toBe(true);
    expect(node.code).toBeUndefined();
  });

  it("links a version's index with its trailing slash and its items below it", () => {
    const versioned = nestApiTree(v20, "Package", rows);
    expect(versioned.path).toBe("/api/pkg/v2.0/");
    expect(versioned.children?.[0]?.path).toBe("/api/pkg/v2.0/");
    expect(versioned.children?.find((c) => c.title === "Base")?.path).toBe(
      "/api/pkg/v2.0/Base",
    );
  });

  it("links each page at its address", () => {
    const named = nestApiTree(plainMount("pkg"), "Package", [
      [0, "index", "index"],
      [0, "()", "%28%29"],
      [0, "$", "$"],
    ]);
    expect(named.children?.map((c) => c.path)).toEqual([
      "/api/pkg",
      "/api/pkg/index/",
      "/api/pkg/()",
      "/api/pkg/%24",
    ]);
  });

  it("a file without items is one link", () => {
    expect(nestApiTree(plainMount("x"), "X", [])).toEqual({
      title: "X",
      path: "/api/x",
    });
  });
});

describe("buildApiNavNodes", () => {
  const apis = [
    { mount: plainMount("a"), title: "A API" },
    { mount: plainMount("b"), title: "B API" },
    { mount: v20, title: "Package" },
  ];
  it("nests only the current API", () => {
    const nodes = buildApiNavNodes(apis, plainMount("b"), [[0, "f", "f"]]);
    expect(nodes[0]).toEqual({ title: "A API", path: "/api/a" });
    expect(nodes[1]?.children?.map((c) => c.path)).toEqual([
      "/api/b",
      "/api/b/f",
    ]);
  });
  it("links a versioned API to its latest version", () => {
    expect(buildApiNavNodes(apis, null, null)[2]).toEqual({
      title: "Package",
      path: "/api/pkg/v2.0/",
    });
  });
  it("nests the version of the current page, not the latest", () => {
    const current = { ...v20, version: "v1.4" };
    const nodes = buildApiNavNodes(apis, current, [[0, "f", "f"]]);
    expect(nodes[2]?.children?.map((c) => c.path)).toEqual([
      "/api/pkg/v1.4/",
      "/api/pkg/v1.4/f",
    ]);
  });
  it("marks an API titled with its own name as code", () => {
    const named = buildApiNavNodes(
      [{ mount: plainMount("pkg"), title: "pkg" }],
      null,
      null,
    );
    expect(named[0]).toEqual({ title: "pkg", path: "/api/pkg", code: true });
  });
  it("lists every API as a link while the rows are unknown", () => {
    expect(buildApiNavNodes(apis, plainMount("b"), null)[1]).toEqual({
      title: "B API",
      path: "/api/b",
    });
    expect(buildApiNavNodes(apis, null, null)).toHaveLength(3);
  });
});

describe("markApiAncestors", () => {
  const node = nestApiTree(
    plainMount("pkg"),
    "Package",
    buildApiTreeRows(pythonLikeFile()),
  );
  it("marks the chain of groups holding the current page", () => {
    const [marked] = markApiAncestors([node], "/api/pkg/Queue/put");
    expect(marked?.["aria-current"]).toBe("true");
    const queue = marked?.children?.find((c) => c.title === "Queue");
    expect(queue?.["aria-current"]).toBe("true");
    const workers = marked?.children?.find((c) => c.title === "workers");
    expect(workers?.["aria-current"]).toBeUndefined();
    expect(
      queue?.children?.find((c) => c.title === "put")?.["aria-current"],
    ).toBe(undefined);
  });
  it("ignores a trailing slash and leaves unrelated trees alone", () => {
    expect(
      markApiAncestors([node], "/api/pkg/Queue/")[0]?.children?.[3]?.[
        "aria-current"
      ],
    ).toBe("true");
    expect(
      markApiAncestors([node], "/blog")[0]?.["aria-current"],
    ).toBeUndefined();
  });
  it("marks a version's tree on its index and on its items", () => {
    const versioned = nestApiTree(
      v20,
      "Package",
      buildApiTreeRows(pythonLikeFile()),
    );
    for (const path of ["/api/pkg/v2.0/", "/api/pkg/v2.0/Queue/put"]) {
      expect(markApiAncestors([versioned], path)[0]?.["aria-current"]).toBe(
        "true",
      );
    }
  });
});

type NavLike = { title: string; path?: string; children?: NavLike[] };

describe("mergeApiNav", () => {
  const api = [{ title: "A", path: "/api/a" }];
  it("adds the nodes under a hand-written /api page", () => {
    const nav: NavLike[] = [
      {
        title: "API",
        path: "/api",
        children: [{ title: "x", path: "/api/x" }],
      },
    ];
    expect(mergeApiNav(nav, api)[0]?.children?.map((c) => c.path)).toEqual([
      "/api/x",
      "/api/a",
    ]);
  });
  it("writes the title derived from the folder's name as API", () => {
    const titled = (title: string) =>
      mergeApiNav<NavLike>([{ title, path: "/api", children: [] }], api)[0]
        ?.title;
    expect(titled("Api")).toBe("API");
    expect(titled("Reference")).toBe("Reference");
  });
  it("appends them without one, and changes nothing without APIs", () => {
    const nav: NavLike[] = [{ title: "Docs", path: "/docs" }];
    expect(mergeApiNav(nav, api)).toHaveLength(2);
    expect(mergeApiNav(nav, [])).toBe(nav);
  });
  it("uses a past site version's own /api page", () => {
    const nav: NavLike[] = [
      { title: "API", path: "/api", children: [] },
      { title: "API", path: "/v1.0/api", children: [] },
    ];
    const merged = mergeApiNav(nav, api, "/v1.0/api");
    expect(merged[0]?.children).toEqual([]);
    expect(merged[1]?.children?.map((c) => c.path)).toEqual(["/api/a"]);
  });
});

describe("restrictToApi", () => {
  const flat = [
    { path: "/docs" },
    { path: "/api/a" },
    { path: "/api/a/x" },
    { path: "/api/b" },
    { path: "/api/b/y" },
    { path: "/api/pkg/v2.0/" },
    { path: "/api/pkg/v2.0/x" },
    { path: "/api/pkg/v1.4/x" },
    { path: "/blog" },
  ];
  it("keeps only the current API's pages", () => {
    expect(restrictToApi(flat, plainMount("a")).map((e) => e.path)).toEqual([
      "/api/a",
      "/api/a/x",
    ]);
  });
  it("keeps only the current version's pages, its index included", () => {
    expect(restrictToApi(flat, v20).map((e) => e.path)).toEqual([
      "/api/pkg/v2.0/",
      "/api/pkg/v2.0/x",
    ]);
  });
  it("does not confuse an API with a longer name sharing its prefix", () => {
    const list = [{ path: "/api/ab" }, { path: "/api/a" }];
    expect(restrictToApi(list, plainMount("a"))).toEqual([{ path: "/api/a" }]);
  });
  it("leaves other pages unchanged", () => {
    expect(restrictToApi(flat, null)).toBe(flat);
  });
});

// The operations of a tag without a page each link to a place of their own
// on the index (see apiSlugLinkHref), so each row is current only at its
// own place: `exactHash` tells the sidebar's links to compare the fragment.
describe("the sidebar rows below an item without a page", () => {
  const file = makeFile("openapi", "g", [
    { id: "g", kind: "module", subkind: "api" },
    { id: "g.pets", kind: "module", subkind: "tag" },
    {
      id: "g.pets.list",
      kind: "operation",
      subkind: "get",
      http: { method: "GET", route: "/pets", tags: ["pets", "pets.v1"] },
    },
    { id: "g.pets%2Ev1", kind: "module", subkind: "tag" },
    {
      id: "g.pets%2Ev1.listV1",
      kind: "operation",
      subkind: "get",
      http: { method: "GET", route: "/pets/v1", tags: ["pets.v1"] },
    },
    {
      id: "g.pets%2Ev1.getV1",
      kind: "operation",
      subkind: "get",
      http: { method: "GET", route: "/pets/v1/{id}", tags: ["pets.v1"] },
    },
  ]);
  const node = nestApiTree(plainMount("g"), "G", buildApiTreeRows(file));
  const tag = node.children?.find((c) => c.title === "pets.v1");

  it("links each row to its own place", () => {
    expect(tag?.path).toBe("/api/g#m-pets_2Ev1");
    expect(tag?.children?.map((c) => [c.title, c.path, c.exactHash])).toEqual([
      ["Overview", "/api/g#m-pets_2Ev1", true],
      ["listV1", "/api/g#m-pets_2Ev1/listV1", true],
      ["getV1", "/api/g#m-pets_2Ev1/getV1", true],
    ]);
  });

  const current = (items: ReturnType<typeof markActiveLink>): string[] =>
    items.flatMap((item) => [
      ...(item["aria-current"] ? [item.path as string] : []),
      ...current((item.children ?? []) as ReturnType<typeof markActiveLink>),
    ]);
  const open = (items: ReturnType<typeof markOpenGroups>): string[] =>
    items.flatMap((item) => [
      ...(item.defaultOpen ? [item.path as string] : []),
      ...open((item.children ?? []) as ReturnType<typeof markOpenGroups>),
    ]);

  it("marks none of them current on the page without a fragment", () => {
    expect(current(markActiveLink(node.children ?? [], "/api/g"))).toEqual([
      "/api/g",
    ]);
    expect(open(markOpenGroups(node.children ?? [], "/api/g"))).toEqual([]);
    // The other rows of the page compare paths only.
    const pets = node.children?.find((c) => c.title === "pets");
    expect(pets?.exactHash).toBeUndefined();
  });

  it("marks the row at the route's place current, alone, and opens its group", () => {
    const items = node.children ?? [];
    expect(
      current(markActiveLink(items, "/api/g", "#m-pets_2Ev1/getV1")),
    ).toEqual(["/api/g#m-pets_2Ev1/getV1"]);
    expect(current(markActiveLink(items, "/api/g", "#m-pets_2Ev1"))).toEqual([
      "/api/g#m-pets_2Ev1",
    ]);
    expect(open(markOpenGroups(items, "/api/g", "#m-pets_2Ev1/getV1"))).toEqual(
      ["/api/g#m-pets_2Ev1"],
    );
    // The page's own row compares fragments then, so the link does not
    // light it from the router's match, which ignores the fragment.
    const own = markActiveLink(items, "/api/g", "#m-pets_2Ev1").find(
      (item) => item.path === "/api/g",
    );
    expect(own?.exactHash).toBe(true);
    // A fragment no row names leaves the page's own row current.
    expect(current(markActiveLink(items, "/api/g", "#operations"))).toEqual([
      "/api/g",
    ]);
  });

  // A version's index has an address ending in a slash, so the rows below
  // it name places such as `/api/g/v2.0/#m-pets_2Ev1`; the route's path may
  // carry the slash or not.
  it("marks the row at the route's place below a versioned API's index", () => {
    const mount: ApiMount = { name: "g", version: "v2.0", site: null };
    const versioned = nestApiTree(mount, "G", buildApiTreeRows(file));
    const items = versioned.children ?? [];
    const getV1 = "/api/g/v2.0/#m-pets_2Ev1/getV1";
    expect(
      items.find((c) => c.title === "pets.v1")?.children?.map((c) => c.path),
    ).toContain(getV1);
    for (const route of ["/api/g/v2.0/", "/api/g/v2.0"]) {
      expect(
        current(markActiveLink(items, route, "#m-pets_2Ev1/getV1")),
        route,
      ).toEqual([getV1]);
      expect(
        open(markOpenGroups(items, route, "#m-pets_2Ev1/getV1")),
        route,
      ).toEqual(["/api/g/v2.0/#m-pets_2Ev1"]);
      const own = markActiveLink(items, route, "#m-pets_2Ev1/getV1").find(
        (item) => item.path === "/api/g/v2.0/",
      );
      expect(own?.exactHash, route).toBe(true);
    }
  });
});
