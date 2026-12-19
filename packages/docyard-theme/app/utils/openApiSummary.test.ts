import { parseMarkdown } from "@nuxtjs/mdc/runtime";
import { describe, expect, it } from "vitest";
import {
  parseProse,
  proseKey,
  type MdcNode,
  type MdcRoot,
} from "./apiMarkdown";
import {
  goSample,
  makeFile,
  openApiLikeFile,
} from "../../test/fixtures/apiFiles";
import {
  buildOpenApiOverview,
  describeSecurityScheme,
  openApiProse,
  openApiViewerConfig,
  operationHash,
  schemeScopes,
  tagSlug,
} from "./openApiSummary";
import { apiLinkHref, type ApiMount } from "./apiRoute";

const at = (name: string): ApiMount => ({ name, version: null, site: null });

describe("tagSlug", () => {
  it.each([
    ["widgets", "widgets"],
    ["Admin Tools", "admin-tools"],
    ["User_Accounts  v2", "user-accounts-v2"],
    ["Crème brûlée!", "crème-brûlée"],
    ["--edge--", "edge"],
  ])("slugs %s", (name, slug) => {
    expect(tagSlug(name)).toBe(slug);
  });
});

describe("operationHash", () => {
  it("follows the viewer's single-document anchors", () => {
    expect(operationHash("get", "/widgets/{id}", "Admin Tools")).toBe(
      "tag/admin-tools/GET/widgets/{id}",
    );
    expect(operationHash("POST", "/ping")).toBe("POST/ping");
  });
});

describe("buildOpenApiOverview", () => {
  const overview = buildOpenApiOverview(openApiLikeFile(), at("widgets"));

  it("groups operations by tag in file order, untagged last", () => {
    expect(overview.groups.map((g) => g.name)).toEqual([
      "Widgets",
      "Admin Tools",
      "",
    ]);
    expect(
      overview.groups[0]?.operations.map((o) => `${o.method} ${o.route}`),
    ).toEqual(["GET /widgets", "POST /widgets"]);
  });

  it("carries tag descriptions, summaries, and operation ids", () => {
    expect(overview.groups[0]?.description).toBe("Everything about widgets.");
    expect(overview.groups[0]?.operations[0]).toMatchObject({
      id: "widgets.Widgets.listWidgets",
      operationId: "listWidgets",
      summary: "List `widgets`",
      deprecated: false,
      href: "/api/widgets/Widgets/listWidgets",
    });
  });

  it("links each operation to the viewer's anchor", () => {
    expect(overview.groups[0]?.operations[0]?.hash).toBe(
      "tag/widgets/GET/widgets",
    );
    expect(overview.groups[1]?.operations[1]?.hash).toBe(
      "tag/admin-tools/GET/health/{id}",
    );
    expect(overview.groups[2]?.operations[0]?.hash).toBe("GET/ping");
  });

  it("lists an operation under every tag it names, with each tag's own anchor", () => {
    const create = (g: number) =>
      overview.groups[g]?.operations.find(
        (o) => o.operationId === "createWidget",
      );
    expect(create(0)?.hash).toBe("tag/widgets/POST/widgets");
    expect(create(1)?.hash).toBe("tag/admin-tools/POST/widgets");
    // One page, however many tags.
    expect(create(0)?.href).toBe("/api/widgets/Widgets/createWidget");
    expect(create(1)?.href).toBe("/api/widgets/Widgets/createWidget");
  });

  it("flags deprecated operations and keeps the spec description", () => {
    expect(overview.groups[0]?.operations[1]?.deprecated).toBe(true);
    expect(overview.description).toContain("small");
  });

  it("works on the sample file", () => {
    const file = goSample("openapi");
    if (!file) return;
    const groups = buildOpenApiOverview(file, at(file.name)).groups;
    expect(groups.flatMap((g) => g.operations).length).toBeGreaterThan(0);
  });
});

describe("security schemes", () => {
  it("describes how each kind authenticates", () => {
    expect(
      describeSecurityScheme({
        name: "k",
        type: "apiKey",
        in: "header",
        parameter: "X-Api-Key",
      }),
    ).toBe("API key in the header (X-Api-Key)");
    expect(
      describeSecurityScheme({
        name: "b",
        type: "http",
        scheme: "bearer",
        bearerFormat: "JWT",
      }),
    ).toBe("HTTP bearer (JWT)");
    const oauth = {
      name: "o",
      type: "oauth2" as const,
      flows: [
        {
          type: "authorizationCode" as const,
          scopes: [{ name: "a" }, { name: "b" }],
        },
        { type: "implicit" as const, scopes: [{ name: "a" }] },
      ],
    };
    expect(describeSecurityScheme(oauth)).toBe(
      "OAuth 2.0 (authorizationCode, implicit)",
    );
    expect(schemeScopes(oauth)).toEqual(["a", "b"]);
  });
});

describe("openApiViewerConfig", () => {
  const config = (testRequest: boolean, dark = false) =>
    openApiViewerConfig({ specUrl: "/docyard/w.yaml", dark, testRequest });

  it("turns the download off with the current option, not the deprecated one", () => {
    const c = config(true) as Record<string, unknown>;
    expect(c.documentDownloadType).toBe("none");
    expect(c).not.toHaveProperty("hideDownloadButton");
  });

  it("hides the viewer's own sidebar, search, and theme toggle", () => {
    expect(config(true)).toMatchObject({
      showSidebar: false,
      hideSearch: true,
      hideDarkModeToggle: true,
      theme: "none",
      url: "/docyard/w.yaml",
    });
  });

  it("offers Test Request only when the spec declares servers", () => {
    expect(config(true).hideTestRequestButton).toBe(false);
    expect(config(false).hideTestRequestButton).toBe(true);
    expect(config(false).hideClientButton).toBe(true);
  });

  it("follows the site color mode", () => {
    expect(config(true, true)).toMatchObject({
      darkMode: true,
      forceDarkModeState: "dark",
    });
    expect(config(true, false).forceDarkModeState).toBe("light");
  });

  it("slugs tags the way the summary's anchors expect", () => {
    expect(config(true).generateTagSlug({ name: "Admin Tools" })).toBe(
      "admin-tools",
    );
  });
});

describe("webhooks in the overview", () => {
  const file = makeFile("openapi", "gadgets", [
    { id: "gadgets", kind: "module", subkind: "api" },
    { id: "gadgets.Gadgets", kind: "module", subkind: "tag" },
    {
      id: "gadgets.Gadgets.list",
      kind: "operation",
      subkind: "get",
      http: { method: "GET", route: "/gadgets", tags: ["Gadgets"] },
    },
    {
      id: "gadgets.webhooks",
      kind: "module",
      subkind: "webhooks",
      synthesized: true,
    },
    {
      id: "gadgets.webhooks.gadgetRestocked",
      kind: "operation",
      subkind: "post",
      signature: "POST /gadgetRestocked",
      http: { method: "POST", route: "/gadgetRestocked" },
    },
  ]);
  const overview = buildOpenApiOverview(file, at(file.name));

  it("puts webhooks in their own group after the tags", () => {
    expect(overview.groups.map((g) => g.name)).toEqual(["Gadgets", "Webhooks"]);
    expect(overview.groups[1]?.webhooks).toBe(true);
  });

  it("links a webhook to its own page, not to a viewer anchor", () => {
    expect(overview.groups[1]?.operations[0]).toMatchObject({
      webhook: true,
      hash: "",
      href: "/api/gadgets/webhooks/gadgetRestocked",
    });
    expect(overview.groups[0]?.operations[0]?.webhook).toBe(false);
  });
});

describe("openApiProse", () => {
  it("lists every Markdown string the overview shows, each once", () => {
    const file = openApiLikeFile();
    file.securitySchemes = [
      { name: "key", type: "apiKey", description: "Send the *key*." },
      { name: "bare", type: "mutualTLS" },
    ];
    const texts = openApiProse(
      buildOpenApiOverview(file, at(file.name)),
      file.securitySchemes,
    );
    expect(texts.sort()).toEqual(
      [
        "A *small* API.\n\n```http\nGET /widgets\n```",
        "Everything about widgets.",
        "List `widgets`",
        "Send the *key*.",
      ].sort(),
    );
  });

  it("links operations into the page's own version", () => {
    const overview = buildOpenApiOverview(openApiLikeFile(), {
      name: "widgets",
      version: "v2.0",
      site: null,
    });
    expect(overview.groups[0]?.operations[0]?.href).toMatch(
      /^\/api\/widgets\/v2\.0\//,
    );
  });

  it("is empty without an overview", () => {
    expect(openApiProse(null, undefined)).toEqual([]);
  });
});

describe("the overview's prose reaches the screen safely", () => {
  const hostile = [
    'Hi <script>alert(1)</script> <img src=x onerror=alert(1)> <a href="javascript:alert(1)">x</a>',
    '::callout\nboom\n::\n\n:docyard-hero{title="x"}',
    "[go](javascript:alert(1)) [model](docyard:widgets.schemas.Widget) Returns Foo\\<T> and `Vec<T>`.",
  ].join("\n\n");
  const file = makeFile(
    "openapi",
    "widgets",
    [
      { id: "widgets", kind: "module", subkind: "api", description: hostile },
      {
        id: "widgets.Widgets",
        kind: "module",
        subkind: "tag",
        description: hostile,
      },
      {
        id: "widgets.Widgets.list",
        kind: "operation",
        subkind: "get",
        summary:
          "List <b onclick=x()>all</b> [w](docyard:widgets.schemas.Widget)",
        http: { method: "GET", route: "/w", tags: ["Widgets"] },
      },
      {
        id: "widgets.schemas",
        kind: "module",
        subkind: "schemas",
        synthesized: true,
      },
      { id: "widgets.schemas.Widget", kind: "schema" },
    ],
    { securitySchemes: [{ name: "k", type: "apiKey", description: hostile }] },
  );
  const overview = buildOpenApiOverview(file, at(file.name));
  const texts = openApiProse(overview, file.securitySchemes);

  const nodes = (root: MdcNode): MdcNode[] => [
    root,
    ...(root.children ?? []).flatMap(nodes),
  ];
  const parsed = () =>
    parseProse(
      texts,
      at(file.name),
      (text, options) =>
        parseMarkdown(text, options as never) as Promise<{ body: MdcNode }>,
    );

  it("parses every string the page shows, so none falls back to the unparsed path", async () => {
    const prose = await parsed();
    for (const text of texts) expect(prose[proseKey(text)]).toBeDefined();
  });

  it("neither runs markup nor instantiates components", async () => {
    const prose = await parsed();
    const all = Object.values(prose).flatMap((root: MdcRoot) => nodes(root));
    const tags = all.map((n) => n.tag).filter(Boolean);
    for (const bad of ["script", "img", "callout", "docyard-hero", "b"]) {
      expect(tags).not.toContain(bad);
    }
    for (const n of all) {
      for (const key of Object.keys(n.props ?? {})) {
        expect(key.toLowerCase().startsWith("on")).toBe(false);
      }
      expect(String(n.props?.href ?? "")).not.toMatch(/^javascript:/i);
    }
    const text = all.map((n) => n.value ?? "").join("");
    expect(text).toContain("::callout");
  });

  it("resolves docyard links and keeps generics as text", async () => {
    const prose = await parsed();
    const root = prose[proseKey(hostile)]!;
    const hrefs = nodes(root)
      .map((n) => n.props?.href)
      .filter(Boolean);
    expect(hrefs).toEqual(["/api/widgets/schemas/Widget"]);
    const text = nodes(root)
      .map((n) => n.value ?? "")
      .join("");
    expect(text).toContain("Foo<T>");
    expect(text).toContain("Vec<T>");
  });

  it("links a docyard reference in an operation summary", async () => {
    const prose = await parsed();
    const summary = overview.groups[0]!.operations[0]!.summary!;
    const hrefs = nodes(prose[proseKey(summary)]!)
      .map((n) => n.props?.href)
      .filter(Boolean);
    expect(hrefs).toEqual(["/api/widgets/schemas/Widget"]);
  });
});

// A tag whose name holds a "." has no page (see apiSlugLinkHref), so links
// to it and its operations lead to the index, which gives the tag's heading
// and each operation's row an id of its own.
describe("the overview of a tag without a page", () => {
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
  const overview = buildOpenApiOverview(file, at(file.name));
  const group = (name: string) => overview.groups.find((g) => g.name === name)!;

  it("gives each tag's heading the anchor links to the tag lead to", () => {
    expect(group("pets.v1").anchor).toBe("m-pets_2Ev1");
    expect(group("pets").anchor).toBe("m-pets");
    expect(apiLinkHref(at("g"), "g.pets%2Ev1")).toBe(
      `/api/g#${group("pets.v1").anchor}`,
    );
  });

  it("gives each operation's row under its own tag the anchor links to it lead to", () => {
    const rows = group("pets.v1").operations;
    expect(rows.map((op) => [op.id, op.anchor, op.href])).toEqual([
      ["g.pets.list", undefined, "/api/g/pets/list"],
      ["g.pets%2Ev1.listV1", "m-pets_2Ev1/listV1", "/api/g#m-pets_2Ev1/listV1"],
      ["g.pets%2Ev1.getV1", "m-pets_2Ev1/getV1", "/api/g#m-pets_2Ev1/getV1"],
    ]);
    // An operation listed under several tags has its id once, under its own.
    expect(group("pets").operations[0]?.anchor).toBe("m-pets/list");
  });
});
