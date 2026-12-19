import { describe, expect, it, vi } from "vitest";
import {
  BUILD_FILE_NAMES,
  cardAnchor,
  hasApiPage,
  middlewarePath,
  apiFileUrl,
  apiIdHref,
  apiIndexHref,
  apiLinkHref,
  apiRoot,
  apiSlugHref,
  apiSlugLinkHref,
  apiContentPath,
  apiRedirect,
  canonicalUrl,
  missingItemRedirect,
  parseApiRoute,
  prerenderRoute,
  showsContentPage,
  versionCanonicalPath,
  versionLabel,
  versionSwitchPath,
  versionTargetPath,
  type ApiCatalog,
  type ApiMount,
} from "./apiRoute";

const plain: ApiMount = { name: "pkg", version: null, site: null };
const v20: ApiMount = { name: "pkg", version: "v2.0", site: null };
const past: ApiMount = { name: "pkg", version: null, site: "v1.0" };

const CATALOG: ApiCatalog = {
  versions: {
    ver: {
      latest: "v2.0",
      versions: [
        { slug: "v2.0", version: "v2.0.3", unreleased: false },
        { slug: "v1.4", version: "1.4.9", unreleased: false },
        { slug: "feature-x", version: "feature/x", unreleased: true },
      ],
    },
  },
  apis: ["pkg", "my.api", "ver"],
  sites: { "v1.0": ["pkg", "ver"] },
};
const parse = (path: string) => parseApiRoute(path, CATALOG);

describe("API urls", () => {
  it("builds item urls from ids and slugs", () => {
    expect(apiRoot(plain)).toBe("/api/pkg");
    expect(apiIndexHref(plain)).toBe("/api/pkg");
    expect(apiIdHref(plain, "pkg")).toBe("/api/pkg");
    expect(apiIdHref(plain, "pkg.Class.method")).toBe("/api/pkg/Class/method");
    expect(apiSlugHref(plain, [])).toBe("/api/pkg");
    expect(apiSlugHref(plain, ["a", "b"])).toBe("/api/pkg/a/b");
  });

  it("puts a versioned API's pages below the version, its index with a slash", () => {
    expect(apiRoot(v20)).toBe("/api/pkg/v2.0");
    expect(apiIndexHref(v20)).toBe("/api/pkg/v2.0/");
    expect(apiIdHref(v20, "pkg")).toBe("/api/pkg/v2.0/");
    expect(apiIdHref(v20, "pkg.Class.method")).toBe(
      "/api/pkg/v2.0/Class/method",
    );
    expect(apiSlugHref(v20, [])).toBe("/api/pkg/v2.0/");
    expect(apiSlugHref(v20, ["a"])).toBe("/api/pkg/v2.0/a");
  });

  it("puts a past site version's API below the site version", () => {
    expect(apiIndexHref(past)).toBe("/v1.0/api/pkg");
    expect(apiIdHref(past, "pkg.A")).toBe("/v1.0/api/pkg/A");
  });

  it("names the extracted file of each layout", () => {
    expect(apiFileUrl(plain)).toBe("/docyard/pkg.docs.json");
    expect(apiFileUrl(v20)).toBe("/docyard/pkg/v2.0/pkg.docs.json");
    expect(apiFileUrl(past)).toBe("/docyard/@v1.0/pkg.docs.json");
    expect(apiFileUrl(v20, "pkg.openapi.yaml")).toBe(
      "/docyard/pkg/v2.0/pkg.openapi.yaml",
    );
    expect(apiFileUrl(past, "pkg.openapi.yaml")).toBe(
      "/docyard/@v1.0/pkg.openapi.yaml",
    );
  });
});

describe("API addresses", () => {
  // Cloudflare's static assets redirect any other spelling of a file's path
  // to the one encodeURIComponent gives of each decoded segment, while
  // GitHub Pages, Cloudflare Pages, and Node decode the path first.
  it("spells a name as Cloudflare's static assets do", () => {
    expect(apiIdHref(plain, "pkg.Callable.%28%29")).toBe(
      "/api/pkg/Callable/()",
    );
    expect(apiIdHref(plain, "pkg.%21%27%2A")).toBe("/api/pkg/!'*");
    expect(apiIdHref(plain, "pkg.$")).toBe("/api/pkg/%24");
    expect(apiIdHref(plain, "pkg.$.a$b")).toBe("/api/pkg/%24/a%24b");
    expect(apiSlugHref(v20, ["new%28%29"])).toBe("/api/pkg/v2.0/new()");
  });

  it("keeps the escapes encodeURIComponent writes, and a tag", () => {
    expect(apiIdHref(plain, "pkg.a%7Cb.%5Bk%3A%20s%5D")).toBe(
      "/api/pkg/a%7Cb/%5Bk%3A%20s%5D",
    );
    // A dot or a tilde of a name stays escaped: unescaped, it would read as
    // a separator or a tag.
    expect(apiIdHref(plain, "pkg.a%2Eb.c%7Ed~2")).toBe(
      "/api/pkg/a%2Eb/c%7Ed~2",
    );
    expect(apiIdHref(plain, "pkg.café")).toBe("/api/pkg/café");
  });

  // An address ending in "/index" is written as <parent>/index.html, the
  // file of a version's index, which Cloudflare serves at "<parent>/" only.
  it("ends the address of a page named index in a slash", () => {
    expect(apiIdHref(v20, "pkg.index")).toBe("/api/pkg/v2.0/index/");
    expect(apiIdHref(plain, "pkg.index")).toBe("/api/pkg/index/");
    expect(apiIdHref(plain, "pkg.default.index")).toBe(
      "/api/pkg/default/index/",
    );
    expect(apiSlugHref(past, ["index"])).toBe("/v1.0/api/pkg/index/");
    expect(apiIndexHref({ name: "index", version: null, site: null })).toBe(
      "/api/index/",
    );
  });

  it("gives other pages near one named index their own addresses", () => {
    expect(apiIdHref(v20, "pkg")).toBe("/api/pkg/v2.0/");
    expect(apiIdHref(plain, "pkg.index.child")).toBe("/api/pkg/index/child");
    expect(apiIdHref(plain, "pkg.index~2")).toBe("/api/pkg/index~2");
    expect(apiIdHref(plain, "pkg.indexes")).toBe("/api/pkg/indexes");
  });
});

describe("parseApiRoute and addresses", () => {
  it("takes a page named index at its slash", () => {
    expect(parse("/api/ver/v2.0/index/")).toEqual({
      mount: { name: "ver", version: "v2.0", site: null },
      slug: ["index"],
      canonical: true,
      path: "/api/ver/v2.0/index/",
    });
    expect(parse("/api/ver/v2.0/index")).toMatchObject({
      slug: ["index"],
      canonical: false,
      path: "/api/ver/v2.0/index/",
    });
    expect(parse("/api/pkg/a/index/")).toMatchObject({
      slug: ["a", "index"],
      canonical: true,
    });
    expect(parse("/api/pkg/a/index")).toMatchObject({
      canonical: false,
      path: "/api/pkg/a/index/",
    });
  });

  it("keeps the version's index apart from a page named index", () => {
    expect(parse("/api/ver/v2.0/")).toMatchObject({
      slug: [],
      canonical: true,
      path: "/api/ver/v2.0/",
    });
  });

  it("reads a page by either spelling of a name and gives its address", () => {
    for (const path of ["/api/pkg/C/()", "/api/pkg/C/%28%29"]) {
      expect(parse(path)).toMatchObject({
        slug: ["C", "%28%29"],
        canonical: true,
        path: "/api/pkg/C/()",
      });
    }
    for (const path of ["/api/pkg/%24", "/api/pkg/$"]) {
      expect(parse(path)).toMatchObject({
        slug: ["$"],
        canonical: true,
        path: "/api/pkg/%24",
      });
    }
  });

  it("redirects to a page named index once", () => {
    for (const path of ["/api/ver/v2.0/index", "/api/pkg/a/index"]) {
      const once = parse(path)!;
      const twice = parse(once.path)!;
      expect(twice).toMatchObject({ canonical: true, path: once.path });
    }
  });
});

describe("parseApiRoute", () => {
  it("accepts canonical paths", () => {
    expect(parse("/api/pkg")).toEqual({
      mount: plain,
      slug: [],
      canonical: true,
      path: "/api/pkg",
    });
    expect(parse("/api/pkg/Class/method")).toMatchObject({
      mount: plain,
      slug: ["Class", "method"],
      canonical: true,
    });
  });

  it("drops the trailing slash", () => {
    expect(parse("/api/pkg/jobs/")).toEqual({
      mount: plain,
      slug: ["jobs"],
      canonical: false,
      path: "/api/pkg/jobs",
    });
    expect(parse("/api/pkg/")).toMatchObject({
      path: "/api/pkg",
      canonical: false,
    });
    expect(parse("/api/")).toMatchObject({
      mount: null,
      path: "/api",
      canonical: false,
    });
  });

  it("drops empty segments in the middle", () => {
    expect(parse("/api//pkg//a")).toMatchObject({
      mount: plain,
      slug: ["a"],
      path: "/api/pkg/a",
      canonical: false,
    });
  });

  it("splits the dotted form without touching an escaped dot", () => {
    expect(parse("/api/pkg/Widget.name")).toMatchObject({
      slug: ["Widget", "name"],
      path: "/api/pkg/Widget/name",
      canonical: false,
    });
    expect(parse("/api/pkg/%5BSymbol%2Eiterator%5D")).toMatchObject({
      slug: ["%5BSymbol%2Eiterator%5D"],
      canonical: true,
    });
  });

  it("upper-cases percent escapes without asking for a redirect", () => {
    expect(parse("/api/pkg/a%5bb%5d")).toMatchObject({
      slug: ["a%5Bb%5D"],
      path: "/api/pkg/a%5Bb%5D",
      canonical: true,
    });
  });

  // The server sees the escaped request, a router may hand the browser the
  // same address with ":" unescaped; both must name the same page, or the
  // server's data is discarded and the page shows a 404 after loading.
  it("reads the same page however a reserved character is spelled", () => {
    const server = parse("/api/pkg/J/%5Bkey%3A%20string%5D");
    const browser = parse("/api/pkg/J/%5Bkey:%20string%5D");
    expect(browser).toEqual(server);
    expect(server).toMatchObject({
      slug: ["J", "%5Bkey%3A%20string%5D"],
      path: "/api/pkg/J/%5Bkey%3A%20string%5D",
      canonical: true,
    });
  });

  it("keeps a dotted API name whole", () => {
    expect(parse("/api/my.api/A")).toMatchObject({
      mount: { name: "my.api", version: null, site: null },
      slug: ["A"],
      canonical: true,
    });
  });

  it("ignores the query string and hash", () => {
    expect(parse("/api/pkg/a?x=1#top")).toMatchObject({
      path: "/api/pkg/a",
      canonical: true,
    });
  });

  it("returns null outside /api", () => {
    expect(parse("/docs/x")).toBeNull();
    expect(parse("/apis/x")).toBeNull();
    expect(parse("api/x")).toBeNull();
    // Only a known site version holds APIs of its own.
    expect(parse("/guide/api/pkg")).toBeNull();
  });
});

describe("parseApiRoute on a versioned API", () => {
  const ver = (version: string): ApiMount => ({
    name: "ver",
    version,
    site: null,
  });

  it("keeps the version whole, dots included", () => {
    expect(parse("/api/ver/v2.0/Widget/name")).toEqual({
      mount: ver("v2.0"),
      slug: ["Widget", "name"],
      canonical: true,
      path: "/api/ver/v2.0/Widget/name",
    });
  });

  it("keeps the trailing slash of the version index", () => {
    expect(parse("/api/ver/v1.4/")).toEqual({
      mount: ver("v1.4"),
      slug: [],
      canonical: true,
      path: "/api/ver/v1.4/",
    });
    expect(parse("/api/ver/v1.4")).toMatchObject({
      canonical: false,
      path: "/api/ver/v1.4/",
    });
    expect(parse("/api/ver/v1.4//")).toMatchObject({
      canonical: false,
      path: "/api/ver/v1.4/",
    });
  });

  it("drops the trailing slash of an item", () => {
    expect(parse("/api/ver/v1.4/A/")).toMatchObject({
      canonical: false,
      path: "/api/ver/v1.4/A",
    });
  });

  it("sends the API's own path to the latest version", () => {
    for (const path of ["/api/ver", "/api/ver/"]) {
      expect(parse(path)).toEqual({
        mount: ver("v2.0"),
        slug: [],
        canonical: false,
        path: "/api/ver/v2.0/",
      });
    }
  });

  it("reads a branch version", () => {
    expect(parse("/api/ver/feature-x/A")).toMatchObject({
      mount: ver("feature-x"),
      slug: ["A"],
      canonical: true,
    });
  });
});

describe("parseApiRoute in a past site version", () => {
  it("reads the site version, the API, and the item", () => {
    expect(parse("/v1.0/api/pkg/A.b")).toEqual({
      mount: past,
      slug: ["A", "b"],
      canonical: false,
      path: "/v1.0/api/pkg/A/b",
    });
    expect(parse("/v1.0/api/pkg")).toMatchObject({
      mount: past,
      canonical: true,
    });
  });

  it("shows every API unversioned", () => {
    expect(parse("/v1.0/api/ver/v2.0")).toMatchObject({
      mount: { name: "ver", version: null, site: "v1.0" },
      slug: ["v2", "0"],
    });
  });

  it("leaves a path that names none of the site's APIs to the content pages", () => {
    expect(parse("/api/guide/a.b")).toBeNull();
    expect(parse("/api/guide")).toBeNull();
    expect(apiRedirect("/api/guide/a.b", CATALOG)).toBeNull();
  });

  it("leaves a path that names none of the site version's APIs to the content pages", () => {
    expect(parse("/v1.0/api/guide/a.b")).toBeNull();
    expect(parse("/v1.0/api/guide")).toBeNull();
    expect(parse("/v0.9/api/pkg/A")).toBeNull();
  });

  it("reads the site version's own /api", () => {
    expect(parse("/v1.0/api/")).toEqual({
      mount: null,
      slug: [],
      canonical: false,
      path: "/v1.0/api",
    });
  });
});

describe("parseApiRoute redirects", () => {
  it("is idempotent, so a redirect cannot loop", () => {
    for (const path of [
      "/api/pkg/jobs/",
      "/api//pkg/Widget.name/",
      "/api/pkg/a%5bb%5d/c.d",
      "/api/",
      "/api/ver",
      "/api/ver/v1.4",
      "/api/ver/v1.4/A.b/",
      "/v1.0/api/pkg/x/",
      "/v1.0/api/",
    ]) {
      const once = parse(path)!;
      const twice = parse(once.path)!;
      expect(twice.canonical).toBe(true);
      expect(twice.path).toBe(once.path);
    }
  });
});

describe("versionCanonicalPath", () => {
  const ver = (version: string): ApiMount => ({
    name: "ver",
    version,
    site: null,
  });
  const versions = CATALOG.versions.ver!;

  it("points the latest version's pages at themselves", () => {
    expect(versionCanonicalPath(ver("v2.0"), versions, "ver.A", true)).toBe(
      "/api/ver/v2.0/A",
    );
    expect(versionCanonicalPath(ver("v2.0"), versions, null, true)).toBe(
      "/api/ver/v2.0/",
    );
  });

  it("points another version's item at the same item in latest", () => {
    expect(versionCanonicalPath(ver("v1.4"), versions, "ver.A", true)).toBe(
      "/api/ver/v2.0/A",
    );
    expect(versionCanonicalPath(ver("v1.4"), versions, null, true)).toBe(
      "/api/ver/v2.0/",
    );
  });

  it("points at latest's index when the item is gone there", () => {
    expect(
      versionCanonicalPath(ver("feature-x"), versions, "ver.Gone", false),
    ).toBe("/api/ver/v2.0/");
  });

  it("keeps an unversioned page's own path", () => {
    expect(versionCanonicalPath(plain, null, "pkg.A", false)).toBe(
      "/api/pkg/A",
    );
    expect(versionCanonicalPath(past, null, null, false)).toBe("/v1.0/api/pkg");
  });
});

describe("apiContentPath", () => {
  // Content paths never end in a slash; a version's index route does.
  it("finds a hand-written page at a version's index", () => {
    expect(apiContentPath("/api/pkg/v2.0/")).toBe("/api/pkg/v2.0");
  });
  it("keeps any other path", () => {
    expect(apiContentPath("/api/pkg")).toBe("/api/pkg");
    expect(apiContentPath("/api")).toBe("/api");
  });
});

describe("showsContentPage", () => {
  // The API page shows a hand-written page above an API's index, and in
  // place of a page it cannot read.
  it("shows the hand-written page at an index", () => {
    expect(showsContentPage(parse("/api/pkg"), { notFound: false })).toBe(true);
    expect(showsContentPage(parse("/api"), null)).toBe(true);
    expect(showsContentPage(null, null)).toBe(true);
  });
  it("shows it at an item only when the API cannot be read", () => {
    expect(showsContentPage(parse("/api/pkg/Queue"), { notFound: false })).toBe(
      false,
    );
    expect(showsContentPage(parse("/api/pkg/Queue"), { notFound: true })).toBe(
      false,
    );
    expect(showsContentPage(parse("/api/pkg/Queue"), null)).toBe(true);
  });
});

describe("apiRedirect", () => {
  const redirect = (path: string) => apiRedirect(path, CATALOG);

  it("renders a canonical path of a known version, and paths outside the APIs", () => {
    expect(redirect("/api/ver/v1.4/A")).toBeNull();
    expect(redirect("/api/ver/v1.4/")).toBeNull();
    expect(redirect("/api/pkg/A")).toBeNull();
    expect(redirect("/guide/a.b")).toBeNull();
  });

  // The target is a router path: the router and the server put the site's
  // base path before it, once.
  it("sends another form of a page to its canonical path, permanently", () => {
    expect(redirect("/api/ver")).toEqual({
      path: "/api/ver/v2.0/",
      status: 301,
    });
    expect(redirect("/api/ver/")).toEqual({
      path: "/api/ver/v2.0/",
      status: 301,
    });
    expect(redirect("/api/ver/v1.4/A.b")).toEqual({
      path: "/api/ver/v1.4/A/b",
      status: 301,
    });
  });

  // A version can be added later, so the redirect is not cached.
  it("sends a version the API does not have to the latest version's index", () => {
    for (const path of ["/api/ver/v9/A/b", "/api/ver/v9", "/api/ver/v9/A.b/"]) {
      expect(redirect(path)).toEqual({ path: "/api/ver/v2.0/", status: 302 });
    }
  });
});

describe("apiRedirect targets", () => {
  it("are rendered, so a redirect cannot loop", () => {
    for (const path of [
      "/api/pkg/jobs/",
      "/api//pkg/Widget.name/",
      "/api/",
      "/api/ver",
      "/api/ver/v1.4",
      "/api/ver/v1.4/A.b/",
      "/api/ver/v9/A",
      "/api/ver/v9",
      "/v1.0/api/pkg/x/",
    ]) {
      const target = apiRedirect(path, CATALOG);
      expect(target).not.toBeNull();
      expect(apiRedirect(target!.path, CATALOG)).toBeNull();
    }
  });
});

describe("missingItemRedirect", () => {
  it("sends a missing item of a version to that version's index", () => {
    expect(missingItemRedirect(v20)).toBe("/api/pkg/v2.0/");
  });
  it("leaves a missing item of an unversioned API a missing page", () => {
    expect(missingItemRedirect(plain)).toBeNull();
    expect(missingItemRedirect(past)).toBeNull();
  });
});

describe("versionSwitchPath", () => {
  // The target version's page itself redirects to its index when it lacks
  // the item, so switching reads no file.
  it("opens the same item in the target version", () => {
    expect(versionSwitchPath(v20, "v1.4", "pkg.A.b")).toBe("/api/pkg/v1.4/A/b");
  });
  it("opens the target's index from an index", () => {
    expect(versionSwitchPath(v20, "v1.4", null)).toBe("/api/pkg/v1.4/");
  });
});

describe("versionTargetPath", () => {
  it("keeps the item when the target version has it", () => {
    expect(versionTargetPath(v20, "v1.4", "pkg.A.b", true)).toBe(
      "/api/pkg/v1.4/A/b",
    );
  });
  it("opens the target's index otherwise", () => {
    expect(versionTargetPath(v20, "v1.4", "pkg.A.b", false)).toBe(
      "/api/pkg/v1.4/",
    );
    expect(versionTargetPath(v20, "v1.4", null, true)).toBe("/api/pkg/v1.4/");
  });
});

describe("versionLabel", () => {
  it("names a release by its slug and a branch by its name", () => {
    const [release, , branch] = CATALOG.versions.ver!.versions;
    expect(versionLabel(release!)).toEqual({
      label: "v2.0",
      description: "v2.0.3",
    });
    expect(versionLabel(branch!)).toEqual({
      label: "feature/x",
      description: "unreleased",
    });
  });

  it("marks a pre-release", () => {
    expect(
      versionLabel({
        slug: "v2.0",
        version: "v2.0.0-rc.1",
        unreleased: false,
        prerelease: true,
      }),
    ).toEqual({ label: "v2.0 · pre-release", description: "v2.0.0-rc.1" });
  });
});

describe("canonicalUrl", () => {
  it("joins the site origin, the base path, and the path", () => {
    expect(canonicalUrl("https://example.org", "/pets/", "/api/pkg")).toBe(
      "https://example.org/pets/api/pkg",
    );
    expect(canonicalUrl("https://example.org/", "/", "/api/pkg")).toBe(
      "https://example.org/api/pkg",
    );
  });
  it("encodes letters outside ASCII", () => {
    expect(canonicalUrl("https://example.org", "/", "/api/pkg/café")).toBe(
      "https://example.org/api/pkg/caf%C3%A9",
    );
  });
  it("is absent without a site url", () => {
    expect(canonicalUrl("", "/pets/", "/api/pkg")).toBeNull();
    expect(canonicalUrl(undefined, "/", "/api/pkg")).toBeNull();
  });
});

describe("prerenderRoute", () => {
  // Nitro's prerenderer decodes a route with decodeURI, requests encodeURI
  // of that, and writes the response to the file named by the decoded
  // route. A static host serves that file at the address whose segments
  // decodeURIComponent turns into the file's name.
  const prerender = (address: string) => {
    const route = prerenderRoute(address);
    if (route === null) return null;
    const decoded = decodeURI(route);
    return { requested: encodeURI(decoded), file: decoded };
  };
  const served = (address: string) =>
    address.split("/").map(decodeURIComponent).join("/");

  it("spells the escapes a request path may hold as characters", () => {
    expect(prerenderRoute("/api/pkg/JsonObject/%5Bkey%3A%20string%5D")).toBe(
      "/api/pkg/JsonObject/%5Bkey:%20string%5D",
    );
    expect(prerenderRoute("/api/pkg/a%24%26%2B%2C%3A%3B%3D%40b")).toBe(
      "/api/pkg/a$&+,:;=@b",
    );
    expect(prerenderRoute("/api/pkg/a%3a%3b")).toBe("/api/pkg/a:;");
    expect(prerenderRoute("/api/pkg/()")).toBe("/api/pkg/()");
    expect(prerenderRoute("/api/pkg/100%25")).toBe("/api/pkg/100%25");
    expect(prerenderRoute("/api/pkg/v2.0/")).toBe("/api/pkg/v2.0/");
  });

  it("has the prerenderer request the page and write the file served at its address", () => {
    for (const address of [
      "/api/pkg/JsonObject/%5Bkey%3A%20string%5D",
      "/api/pkg/a%26b",
      "/api/pkg/a%2Bb%2Cc%3Bd%3De%40f",
      "/api/pkg/total%24",
      "/api/pkg/find%20pets%3Call%3E",
      "/api/pkg/count(pets)",
      "/api/pkg/100%25",
      "/api/pkg/caf%C3%A9",
    ]) {
      const run = prerender(address)!;
      // The page reads the request as the item of the address, without a
      // redirect.
      const asked = parse(run.requested)!;
      expect(asked.canonical, address).toBe(true);
      expect(asked.slug, address).toEqual(parse(address)!.slug);
      expect(run.file, address).toBe(served(address));
    }
  });

  // A "#" or "?" ends the path, a "/" separates segments, a "." splits one
  // (the dotted form), and a "~" starts a tag suffix.
  it("gives no route for a page whose address no route can carry", () => {
    for (const segment of [
      "%5BSymbol%2Eiterator%5D",
      "a%2eb",
      "a%7Eb",
      "a%23b",
      "a%3Fb",
      "a%2Fb",
    ]) {
      expect(prerenderRoute(`/api/pkg/Queue/${segment}`), segment).toBeNull();
    }
  });
});

describe("apiLinkHref", () => {
  // No build has a page for an item whose name holds a character no route
  // can carry: the prerenderer cannot request it, and a server's router
  // gives the page the name with the escape decoded.
  it("links an item without a page to its card on its parent's page", () => {
    expect(apiLinkHref(plain, "pkg.Iterable.%5BSymbol%2Eiterator%5D")).toBe(
      "/api/pkg/Iterable#m-_5BSymbol_2Eiterator_5D",
    );
    expect(apiLinkHref(v20, "pkg.a%7Eb")).toBe("/api/pkg/v2.0/#m-a_7Eb");
    expect(apiLinkHref(past, "pkg.a%2Fb~2")).toBe("/v1.0/api/pkg#m-a_2Fb~2");
    expect(apiLinkHref(plain, "pkg.C.a%3Fb")).toBe("/api/pkg/C#m-a_3Fb");
  });

  // The items below it have no page either. The card of the first item on
  // the way without one carries an anchor for each (see apiView), so each
  // link leads to a place of its own on the page that has the card.
  it("links an item below such an item to its own place at that item's card", () => {
    expect(apiLinkHref(plain, "pkg.a%2Eb.C.d")).toBe("/api/pkg#m-a_2Eb/C/d");
    expect(apiSlugLinkHref(plain, ["A", "b%23c", "d"])).toBe(
      "/api/pkg/A#m-b_23c/d",
    );
    expect(apiSlugLinkHref(plain, ["A", "b%23c", "d"])).not.toBe(
      apiSlugLinkHref(plain, ["A", "b%23c", "e"]),
    );
  });

  it("links every other item to its own page", () => {
    for (const id of [
      "pkg.JsonObject.%5Bkey%3A%20string%5D",
      "pkg.a%26b",
      "pkg.total%24",
      "pkg.%28%29",
      "pkg.index",
      "pkg.point~macro",
      "pkg",
    ]) {
      expect(apiLinkHref(plain, id), id).toBe(apiIdHref(plain, id));
      expect(apiLinkHref(v20, id), id).toBe(apiIdHref(v20, id));
    }
  });
});

describe("cardAnchor", () => {
  it("is a member's card anchor, and a path of anchors below it", () => {
    expect(cardAnchor(["a%2Eb"])).toBe("m-a_2Eb");
    expect(cardAnchor(["pets%2Ev1", "listV1"])).toBe("m-pets_2Ev1/listV1");
  });
});

// A build on Windows cannot write a file whose name holds a character
// Windows forbids, so an item named with one has no page there.
describe("the file names of a build", () => {
  const signature = "pkg.JsonObject.%5Bkey%3A%20string%5D";

  it("gives an item named with a character Windows forbids a page elsewhere", () => {
    expect(apiLinkHref(plain, signature, "posix")).toBe(
      "/api/pkg/JsonObject/%5Bkey%3A%20string%5D",
    );
    expect(hasApiPage("/api/pkg/a%7Cb", "posix")).toBe(true);
    expect(prerenderRoute("/api/pkg/find%20pets%3Call%3E", "posix")).toBe(
      "/api/pkg/find%20pets%3Call%3E",
    );
  });

  it("links such an item to its card on Windows, and prerenders no page of it", () => {
    expect(apiLinkHref(plain, signature, "windows")).toBe(
      "/api/pkg/JsonObject#m-_5Bkey_3A_20string_5D",
    );
    for (const name of [
      "a%3Ab",
      "a%7Cb",
      "a%3Cb%3E",
      "a*b",
      "a%22b",
      "a%5Cb",
    ]) {
      expect(hasApiPage(`/api/pkg/${name}`, "windows"), name).toBe(false);
      expect(prerenderRoute(`/api/pkg/${name}`, "windows"), name).toBeNull();
      expect(apiSlugLinkHref(plain, [name, "c"], "windows"), name).toBe(
        `/api/pkg#${cardAnchor([name, "c"])}`,
      );
    }
    // The other reserved characters stay writable there.
    for (const name of ["total%24", "a%26b", "%28%29", "a%40b"]) {
      expect(hasApiPage(`/api/pkg/${name}`, "windows"), name).toBe(true);
    }
  });

  it("follows DOCYARD_FILE_NAMES where nothing compiled it in", async () => {
    expect(BUILD_FILE_NAMES).toBe("posix");
    expect(apiLinkHref(plain, signature)).toBe(apiIdHref(plain, signature));
    vi.stubEnv("DOCYARD_FILE_NAMES", "windows");
    vi.resetModules();
    try {
      const windows = await import("./apiRoute");
      expect(windows.BUILD_FILE_NAMES).toBe("windows");
      expect(windows.apiLinkHref(plain, signature)).toBe(
        "/api/pkg/JsonObject#m-_5Bkey_3A_20string_5D",
      );
      expect(windows.prerenderRoute("/api/pkg/ratio%3Apets")).toBeNull();
    } finally {
      vi.unstubAllEnvs();
      vi.resetModules();
    }
  });
});

// A server's router decodes an escaped "." or "/", which the page would read
// as a separator; the page reads the request's own spelling and sends it
// where links to the item lead.
describe("apiRedirect of an item without a page", () => {
  const redirect = (path: string) => apiRedirect(path, CATALOG);

  it("sends it to the item's card on its parent's page, permanently", () => {
    expect(redirect("/api/pkg/A/sum%2Epets")).toEqual({
      path: "/api/pkg/A",
      hash: "#m-sum_2Epets",
      status: 301,
    });
    for (const [name, anchor] of [
      ["a%7Eb", "m-a_7Eb"],
      ["a%2Fb", "m-a_2Fb"],
      ["a%23b", "m-a_23b"],
      ["a%3Fb", "m-a_3Fb"],
      ["a%2eb", "m-a_2Eb"],
    ]) {
      expect(redirect(`/api/pkg/A/${name}`), name).toEqual({
        path: "/api/pkg/A",
        hash: `#${anchor}`,
        status: 301,
      });
    }
  });

  it("sends an item below it to its own place at that card", () => {
    expect(redirect("/api/pkg/pets%2Ev1/listV1")).toEqual({
      path: "/api/pkg",
      hash: "#m-pets_2Ev1/listV1",
      status: 301,
    });
    expect(redirect("/api/ver/v1.4/a%2Eb")).toEqual({
      path: "/api/ver/v1.4/",
      hash: "#m-a_2Eb",
      status: 301,
    });
    expect(redirect("/v1.0/api/pkg/A/a%2Eb/")).toEqual({
      path: "/v1.0/api/pkg/A",
      hash: "#m-a_2Eb",
      status: 301,
    });
  });

  it("renders an item named with an escape a route can carry", () => {
    expect(redirect("/api/pkg/JsonObject/%5Bkey%3A%20string%5D")).toBeNull();
    expect(redirect("/api/pkg/a%26b")).toBeNull();
  });
});

describe("middlewarePath", () => {
  it("reads the request's spelling for the route the request names", () => {
    const to = { path: "/api/pkg/A/sum.pets" };
    expect(middlewarePath(to, "/api/pkg/A/sum%2Epets?x=1", "/")).toBe(
      "/api/pkg/A/sum%2Epets",
    );
    expect(middlewarePath(to, "/docs/api/pkg/A/sum%2Epets", "/docs/")).toBe(
      "/api/pkg/A/sum%2Epets",
    );
    expect(middlewarePath(to, undefined, "/")).toBe("/api/pkg/A/sum.pets");
  });

  // The request stays the first route's while the router follows a
  // redirect, so reading it again would redirect without end.
  it("reads the target's own path after a redirect", () => {
    const to = { path: "/api/ver/v2.0/", redirectedFrom: { path: "/api/ver" } };
    expect(middlewarePath(to, "/api/ver", "/")).toBe("/api/ver/v2.0/");
    expect(
      apiRedirect(middlewarePath(to, "/api/ver", "/"), CATALOG),
    ).toBeNull();
  });
});
