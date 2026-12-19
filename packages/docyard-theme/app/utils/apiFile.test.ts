import { describe, expect, it } from "vitest";
import { pythonLikeFile } from "../../test/fixtures/apiFiles";
import {
  apiCatalog,
  apiMountOfPath,
  apiNavLinks,
  apiPageRoutes,
  inSearchIndex,
  latestSitePath,
  siteApiPages,
  siteSwitchPath,
  parseApiFile,
  parseApiVersions,
  planApis,
  type ApiManifest,
} from "./apiFile";
import type { ApiMount } from "./apiRoute";

const plain: ApiMount = { name: "pkg", version: null, site: null };

describe("parseApiFile", () => {
  it("reads a version 2 file", () => {
    const file = parseApiFile(
      JSON.stringify(pythonLikeFile()),
      "pkg.docs.json",
    );
    expect(file.name).toBe("pkg");
  });

  it("refuses any other version and says to extract again", () => {
    for (const version of ["1", 2, undefined]) {
      expect(() =>
        parseApiFile(JSON.stringify({ docyard: version }), "old.docs.json"),
      ).toThrow(/old\.docs\.json.*Extract the API again/);
    }
  });

  it("refuses text that is not JSON", () => {
    expect(() => parseApiFile("<html>", "x.docs.json")).toThrow(
      /not valid JSON/,
    );
  });
});

describe("parseApiVersions", () => {
  const list = {
    name: "pkg",
    latest: "v2.0",
    versions: [
      { slug: "v2.0", version: "v2.0.3", unreleased: false },
      { slug: "main", version: "main", unreleased: true },
    ],
  };

  it("reads a version list", () => {
    expect(parseApiVersions(JSON.stringify(list), "pkg.versions.json")).toEqual(
      {
        name: "pkg",
        versions: { latest: "v2.0", versions: list.versions },
      },
    );
  });

  it("reads whether a release is a pre-release", () => {
    const pre = {
      ...list,
      versions: [
        {
          slug: "v2.0",
          version: "v2.0.0-rc.1",
          unreleased: false,
          prerelease: true,
        },
        {
          slug: "v1.4",
          version: "1.4.9",
          unreleased: false,
          prerelease: false,
        },
      ],
    };
    expect(
      parseApiVersions(JSON.stringify(pre), "pkg.versions.json").versions
        .versions,
    ).toEqual(pre.versions);
  });

  it("refuses a list whose latest version it does not hold", () => {
    expect(() =>
      parseApiVersions(
        JSON.stringify({ ...list, latest: "v9" }),
        "pkg.versions.json",
      ),
    ).toThrow(/pkg\.versions\.json.*v9/);
  });

  it("refuses a malformed list", () => {
    for (const bad of [
      "{",
      JSON.stringify({ name: "pkg", latest: "v2.0" }),
      JSON.stringify({ ...list, versions: [{ slug: "v2.0" }] }),
      JSON.stringify({ ...list, versions: [] }),
      JSON.stringify({
        ...list,
        versions: [{ ...list.versions[0], prerelease: "yes" }],
      }),
    ]) {
      expect(() => parseApiVersions(bad, "pkg.versions.json")).toThrow(
        /pkg\.versions\.json/,
      );
    }
  });
});

describe("apiPageRoutes", () => {
  it("lists the index and every item, with no duplicates", () => {
    const routes = apiPageRoutes(pythonLikeFile(), plain);
    expect(routes[0]).toBe("/api/pkg");
    expect(routes).toContain("/api/pkg/workers");
    expect(routes).toContain("/api/pkg/Queue/put");
    expect(routes).toContain("/api/pkg/workers/Retry");
    expect(new Set(routes).size).toBe(routes.length);
    expect(routes).toHaveLength(pythonLikeFile().items.length);
  });

  // The prerenderer writes "<route>/index.html" for a route that ends in a
  // slash and "<route>.html" for any other (autoSubfolderIndex is off), so
  // only the slash keeps a version's index from becoming "v2.0.html", a file
  // with the extension ".html" whose name a host reads as "v2.0".
  it("ends a version's index in a slash, so it is written as v2.0/index.html", () => {
    const routes = apiPageRoutes(pythonLikeFile(), {
      name: "pkg",
      version: "v2.0",
      site: null,
    });
    expect(routes[0]).toBe("/api/pkg/v2.0/");
    expect(routes).toContain("/api/pkg/v2.0/Queue/put");
    expect(routes.filter((r) => r.endsWith("/"))).toEqual(["/api/pkg/v2.0/"]);
  });

  it("puts a past site version's pages below its slug", () => {
    const routes = apiPageRoutes(pythonLikeFile(), {
      name: "pkg",
      version: null,
      site: "v1.0",
    });
    expect(routes[0]).toBe("/v1.0/api/pkg");
    expect(routes).toContain("/v1.0/api/pkg/Queue/put");
  });
});

describe("apiPageRoutes and names with reserved characters", () => {
  // The prerenderer decodes a route and encodes it again to request it, which
  // turns an escaped reserved character ("%3A") into "%253A" and an escaped
  // dot into a separator. A route spells ":" as itself, which the request
  // keeps; a dot, a "~", "#", "?", and "/" have no such spelling, so those
  // pages are left out of the list; no build has them (see apiLinkHref).
  it("spells a name for the prerenderer, and leaves out the names no route can carry", () => {
    const file = pythonLikeFile();
    const parent = file.items.find((it) => it.id === "pkg.Queue")!;
    const add = (segment: string) =>
      file.items.push({
        ...parent,
        id: `pkg.Queue.${segment}`,
        name: segment,
        path: [...parent.path, segment],
        parent: parent.id,
      });
    add("%5Bkey%3A%20string%5D");
    add("%5BSymbol%2Eiterator%5D");
    add("%5Bx%5D");
    // A "~" followed by lowercase letters or digits starts an id's tag
    // suffix, so the decoded "a~b" names item "a" tagged "b".
    add("a%7Eb");
    add("a%26b%40c");
    const routes = apiPageRoutes(file, plain);
    expect(routes).toContain("/api/pkg/Queue/%5Bx%5D");
    expect(routes).toContain("/api/pkg/Queue/%5Bkey:%20string%5D");
    expect(routes).toContain("/api/pkg/Queue/a&b@c");
    expect(routes).not.toContain("/api/pkg/Queue/%5Bkey%3A%20string%5D");
    expect(routes).not.toContain("/api/pkg/Queue/%5BSymbol%2Eiterator%5D");
    expect(routes).not.toContain("/api/pkg/Queue/a%7Eb");
    expect(routes).toContain("/api/pkg/Queue/put");
    // No server reaches such a page either, so the sitemap of a site that
    // renders on request does not list it.
    const { pages } = planApis([{ mount: plain, file }], []);
    expect(pages).toContain("/api/pkg/Queue/%5Bkey%3A%20string%5D");
    expect(pages).not.toContain("/api/pkg/Queue/%5BSymbol%2Eiterator%5D");
    expect(pages).not.toContain("/api/pkg/Queue/a%7Eb");
  });
});

describe("apiPageRoutes and addresses", () => {
  const withItems = (...segments: string[]) => {
    const file = pythonLikeFile();
    const root = file.items.find((it) => it.id === file.root)!;
    for (const segment of segments) {
      file.items.push({
        ...root,
        id: `${file.root}.${segment}`,
        name: segment,
        path: [segment],
        parent: root.id,
      });
    }
    return file;
  };

  // The route of a page named index ends in a slash, so the prerenderer
  // writes index/index.html, not the file of the version's index.
  it("gives a page named index its own file", () => {
    const routes = apiPageRoutes(withItems("index"), {
      name: "pkg",
      version: "v2.0",
      site: null,
    });
    expect(routes).toContain("/api/pkg/v2.0/");
    expect(routes).toContain("/api/pkg/v2.0/index/");
    expect(routes).not.toContain("/api/pkg/v2.0/index");
  });

  // The prerenderer requests a route as encodeURI spells its decodeURI, which
  // keeps "%24" as it is and escapes its "%" again, so "$" goes as itself.
  it("names a page the prerenderer can request as it requests it", () => {
    const routes = apiPageRoutes(withItems("%28%29", "$", "a%7Cb"), plain);
    expect(routes).toContain("/api/pkg/()");
    expect(routes).toContain("/api/pkg/$");
    expect(routes).toContain("/api/pkg/a%7Cb");
    expect(routes).not.toContain("/api/pkg/%24");
  });
});

describe("planApis", () => {
  const file = (name: string, title?: string) => ({
    ...pythonLikeFile(),
    name,
    ...(title ? { title } : {}),
  });
  const versions = {
    latest: "v2.0",
    versions: [
      { slug: "v2.0", version: "v2.0.3", unreleased: false },
      { slug: "v1.4", version: "1.4.9", unreleased: false },
      { slug: "main", version: "main", unreleased: true },
    ],
  };
  const plan = planApis(
    [
      { mount: { name: "a", version: null, site: null }, file: file("a") },
      {
        mount: { name: "pkg", version: "v1.4", site: null },
        file: file("pkg", "Old title"),
      },
      {
        mount: { name: "pkg", version: "v2.0", site: null },
        file: file("pkg", "Package"),
      },
      {
        mount: { name: "pkg", version: "main", site: null },
        file: file("pkg"),
      },
      { mount: { name: "a", version: null, site: "v1.0" }, file: file("a") },
    ],
    [{ name: "pkg", versions }],
  );

  it("lists the current site's APIs with their versions, and each past site's", () => {
    expect(plan.manifest).toEqual({
      apis: [
        { name: "a", title: "a", versions: null },
        { name: "pkg", title: "Package", versions },
      ],
      sites: { "v1.0": [{ name: "a", title: "a" }] },
    });
  });

  it("prerenders every version and every past site version", () => {
    expect(plan.routes).toContain("/api/a/Queue/put");
    for (const v of ["v2.0", "v1.4", "main"]) {
      expect(plan.routes).toContain(`/api/pkg/${v}/`);
      expect(plan.routes).toContain(`/api/pkg/${v}/Queue/put`);
    }
    expect(plan.routes).toContain("/v1.0/api/a");
    expect(plan.routes).toContain("/v1.0/api/a/Queue/put");
  });

  // The API page redirects a versioned API's own path to its latest
  // version; a static build writes that redirect as a page.
  it("prerenders a versioned API's own path", () => {
    expect(plan.routes).toContain("/api/pkg");
    expect(plan.routes).toContain("/api/pkg/");
    expect(plan.routes).not.toContain("/api/pkg/Queue");
  });

  // The sitemap module writes these without their slash; the sitemap gives
  // it back.
  it("lists the version indexes as directories", () => {
    const two = {
      latest: "1.0",
      versions: [
        { slug: "1.0", version: "1.0.2", unreleased: false },
        { slug: "0.9", version: "0.9.1", unreleased: false },
      ],
    };
    const withVersions = planApis(
      [
        { mount: { name: "w", version: "1.0", site: null }, file: file("w") },
        { mount: { name: "w", version: "0.9", site: null }, file: file("w") },
        { mount: { name: "w", version: null, site: "v1" }, file: file("w") },
      ],
      [{ name: "w", versions: two }],
    );
    expect(withVersions.directories).toEqual(["/api/w/1.0/", "/api/w/0.9/"]);
    expect(withVersions.directories).not.toContain("/api/w/");
    expect(withVersions.directories.some((d) => d.startsWith("/v1/"))).toBe(
      false,
    );

    const plain = planApis(
      [{ mount: { name: "a", version: null, site: null }, file: file("a") }],
      [],
    );
    expect(plain.directories).toEqual([]);
  });

  it("lists the pages named index as directories too", () => {
    const named = pythonLikeFile();
    const root = named.items.find((it) => it.id === named.root)!;
    named.items.push({
      ...root,
      id: `${named.root}.index`,
      name: "index",
      path: ["index"],
      parent: root.id,
    });
    const one = { latest: "v2.0", versions: [versions.versions[0]!] };
    const withIndex = planApis(
      [
        { mount: { name: "a", version: null, site: null }, file: named },
        { mount: { name: "w", version: "v2.0", site: null }, file: named },
      ],
      [{ name: "w", versions: one }],
    );
    expect(withIndex.directories).toEqual([
      "/api/a/index/",
      "/api/w/v2.0/",
      "/api/w/v2.0/index/",
    ]);
    expect(withIndex.pages).toContain("/api/w/v2.0/index/");
  });

  it("offers only the versions that have a file, and drops an API with none", () => {
    const partial = planApis(
      [
        {
          mount: { name: "pkg", version: "v1.4", site: null },
          file: file("pkg"),
        },
      ],
      [
        { name: "pkg", versions },
        { name: "gone", versions },
      ],
    );
    expect(partial.manifest.apis).toEqual([
      {
        name: "pkg",
        title: "pkg",
        versions: { latest: "v1.4", versions: [versions.versions[1]] },
      },
    ]);
    expect(partial.warnings).toEqual([
      expect.stringMatching(/pkg.*v2\.0.*main/),
      expect.stringMatching(/gone/),
    ]);
  });

  it("falls back to the newest release when the stated latest has no file", () => {
    const list = {
      name: "pkg",
      latest: "v3.0",
      versions: [
        { slug: "v3.0", version: "3.0.0", unreleased: false },
        {
          slug: "v2.1-rc.1",
          version: "2.1.0-rc.1",
          unreleased: false,
          prerelease: true,
        },
        { slug: "v2.0", version: "2.0.0", unreleased: false },
        { slug: "main", version: "main", unreleased: true },
      ],
    };
    const mount = (version: string) => ({
      mount: { name: "pkg", version, site: null },
      file: file("pkg"),
    });
    const plan = planApis(
      [mount("v2.1-rc.1"), mount("v2.0"), mount("main")],
      [{ name: "pkg", versions: list }],
    );
    expect(plan.manifest.apis[0]?.versions?.latest).toBe("v2.0");
  });

  // A server renders every page on request, so its sitemap lists them all,
  // each at the address its links use. No build has the page of an item
  // that no route can reach, so it is not listed.
  it("lists every page of the current APIs", () => {
    const withColon = pythonLikeFile();
    const parent = withColon.items.find((it) => it.id === "pkg.Queue")!;
    for (const segment of ["f%3Ag", "a%7Eb"]) {
      withColon.items.push({
        ...parent,
        id: `pkg.Queue.${segment}`,
        name: segment,
        path: [...parent.path, segment],
        parent: parent.id,
      });
    }
    const listed = planApis(
      [
        {
          mount: { name: "pkg", version: null, site: null },
          file: withColon,
        },
      ],
      [],
    );
    expect(listed.pages).toContain("/api/pkg");
    expect(listed.pages).toContain("/api/pkg/Queue/put");
    expect(listed.pages).toContain("/api/pkg/Queue/f%3Ag");
    expect(listed.routes).toContain("/api/pkg/Queue/f:g");
    expect(listed.pages).not.toContain("/api/pkg/Queue/a%7Eb");
    expect(listed.routes).not.toContain("/api/pkg/Queue/a%7Eb");
  });

  // Past site versions are left out of the current sitemap, and a versioned
  // API's own path only redirects to its latest version.
  it("lists no past site version and no redirect root", () => {
    const two = {
      latest: "1.0",
      versions: [
        { slug: "1.0", version: "1.0.2", unreleased: false },
        { slug: "0.9", version: "0.9.1", unreleased: false },
      ],
    };
    const listed = planApis(
      [
        { mount: { name: "w", version: "1.0", site: null }, file: file("w") },
        { mount: { name: "w", version: "0.9", site: null }, file: file("w") },
        { mount: { name: "w", version: null, site: "v1" }, file: file("w") },
      ],
      [{ name: "w", versions: two }],
    );
    expect(listed.pages.some((p) => p.startsWith("/v1/"))).toBe(false);
    expect(listed.pages).not.toContain("/api/w");
    expect(listed.pages).not.toContain("/api/w/");
    expect(listed.pages).toContain("/api/w/1.0/");
    expect(listed.pages).toContain("/api/w/0.9/");
    expect(listed.pages).toContain("/api/w/0.9/Queue/put");
  });
});

describe("apiCatalog and apiMountOfPath", () => {
  const manifest: ApiManifest = {
    apis: [
      { name: "a", title: "A", versions: null },
      {
        name: "pkg",
        title: "Package",
        versions: {
          latest: "v2.0",
          versions: [{ slug: "v2.0", version: "v2.0.3", unreleased: false }],
        },
      },
    ],
    sites: { "v1.0": [{ name: "a", title: "A" }] },
  };

  it("reads the version lists and site versions", () => {
    expect(apiCatalog(manifest)).toEqual({
      versions: { pkg: manifest.apis[1]!.versions },
      apis: manifest.apis.map((a) => a.name),
      sites: { "v1.0": ["a"] },
    });
  });

  it("finds the API of a route", () => {
    expect(apiMountOfPath("/api/a/x/y", manifest)).toEqual({
      name: "a",
      version: null,
      site: null,
    });
    expect(apiMountOfPath("/api/pkg/v2.0/x", manifest)).toEqual({
      name: "pkg",
      version: "v2.0",
      site: null,
    });
    expect(apiMountOfPath("/v1.0/api/a/x", manifest)).toEqual({
      name: "a",
      version: null,
      site: "v1.0",
    });
  });

  it("returns null for an unknown API or version, and elsewhere", () => {
    expect(apiMountOfPath("/api", manifest)).toBeNull();
    expect(apiMountOfPath("/api/zzz/x", manifest)).toBeNull();
    expect(apiMountOfPath("/api/pkg/v9/x", manifest)).toBeNull();
    expect(apiMountOfPath("/v1.0/api/pkg/x", manifest)).toBeNull();
    expect(apiMountOfPath("/docs/a", manifest)).toBeNull();
  });
});

describe("siteApiPages", () => {
  it("gives each API of each past site version one route to the API page", () => {
    expect(
      siteApiPages({
        "v1.0": [
          { name: "a", title: "A" },
          { name: "b:c", title: "B" },
        ],
        "v0.9": [{ name: "a", title: "A" }],
      }),
    ).toEqual([
      { name: "docyard-site-api-v1.0-a", path: "/v1.0/api/a/:slug(.*)*" },
      { name: "docyard-site-api-v1.0-b:c", path: "/v1.0/api/b\\:c/:slug(.*)*" },
      { name: "docyard-site-api-v0.9-a", path: "/v0.9/api/a/:slug(.*)*" },
    ]);
  });
});

const SWITCH: ApiManifest = {
  apis: [
    { name: "a", title: "A", versions: null },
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
  ],
  sites: {
    "v1.0": [{ name: "pkg", title: "Package" }],
    "v0.9": [{ name: "pkg", title: "Package" }],
  },
};

// A past site version whose API "a" is unversioned on the current site.
const SWITCH_A: ApiManifest = {
  ...SWITCH,
  sites: { ...SWITCH.sites, "v1.0": [{ name: "a", title: "A" }] },
};
// A current site without the past site version's API.
const SWITCH_GONE: ApiManifest = { ...SWITCH, apis: [] };

describe("inSearchIndex", () => {
  it("keeps every page outside the APIs and the latest of each API", () => {
    for (const path of [
      "/",
      "/guide/install",
      "/api",
      "/api/a",
      "/api/a/X",
      "/api/pkg/v2.0/",
      "/api/pkg/v2.0/Queue/put",
    ]) {
      expect(inSearchIndex(path, SWITCH), path).toBe(true);
    }
  });

  it("leaves out other versions and past site versions' API pages", () => {
    for (const path of [
      "/api/pkg/v1.4/",
      "/api/pkg/v1.4/Queue/put",
      "/v1.0/api/pkg",
      "/v1.0/api/pkg/Queue",
    ]) {
      expect(inSearchIndex(path, SWITCH), path).toBe(false);
    }
  });
});

describe("siteSwitchPath", () => {
  // The same item often does not exist in another site version, so an API
  // page leads to the API's index there.
  it("opens a past site version's API index", () => {
    expect(siteSwitchPath("/api/pkg/v1.4/Queue/put", "v1.0", SWITCH)).toBe(
      "/v1.0/api/pkg",
    );
    expect(siteSwitchPath("/api/pkg/v2.0/", "v1.0", SWITCH)).toBe(
      "/v1.0/api/pkg",
    );
  });

  it("opens the current site's API index, a versioned one at its latest", () => {
    expect(siteSwitchPath("/v1.0/api/pkg/Queue/put", null, SWITCH)).toBe(
      "/api/pkg/v2.0/",
    );
    expect(siteSwitchPath("/v1.0/api/pkg", null, SWITCH)).toBe(
      "/api/pkg/v2.0/",
    );
    expect(siteSwitchPath("/v1.0/api/a/first", null, SWITCH_A)).toBe("/api/a");
  });

  it("opens another past site version's API index", () => {
    expect(siteSwitchPath("/v1.0/api/pkg/Queue", "v0.9", SWITCH)).toBe(
      "/v0.9/api/pkg",
    );
  });

  it("opens the target's home when it lacks the API", () => {
    expect(siteSwitchPath("/api/a/X", "v1.0", SWITCH)).toBe("/v1.0");
    expect(siteSwitchPath("/v1.0/api/pkg/Queue", null, SWITCH_GONE)).toBe("/");
  });

  it("leaves paths outside the APIs to the caller", () => {
    expect(siteSwitchPath("/guide/install", "v1.0", SWITCH)).toBeNull();
    expect(siteSwitchPath("/api", "v1.0", SWITCH)).toBeNull();
  });
});

describe("latestSitePath", () => {
  // The archived banner's "View latest" link.
  it("leads a past version's page to the same page of the current one", () => {
    expect(latestSitePath("/v1.0/guide/install", "v1.0", SWITCH)).toBe(
      "/guide/install",
    );
    expect(latestSitePath("/v1.0", "v1.0", SWITCH)).toBe("/");
    expect(latestSitePath("/v1.0/", "v1.0", SWITCH)).toBe("/");
  });

  it("leads a past version's API page to the current API's index", () => {
    expect(latestSitePath("/v1.0/api/pkg/Queue", "v1.0", SWITCH)).toBe(
      "/api/pkg/v2.0/",
    );
  });
});

describe("apiNavLinks", () => {
  it("links each API of the current site, a versioned one to its latest", () => {
    expect(apiNavLinks(SWITCH, null)).toEqual([
      { mount: { name: "a", version: null, site: null }, title: "A" },
      { mount: { name: "pkg", version: "v2.0", site: null }, title: "Package" },
    ]);
  });

  it("links a past site version's own APIs", () => {
    expect(apiNavLinks(SWITCH, "v1.0")).toEqual([
      { mount: { name: "pkg", version: null, site: "v1.0" }, title: "Package" },
    ]);
    expect(apiNavLinks(SWITCH, "v0.1")).toEqual([]);
  });
});
