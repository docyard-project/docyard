import { readFileSync } from "node:fs";
import { describe, expect, it, vi } from "vitest";
import {
  applyHeader,
  CACHE_PREFIX,
  readSitesFile,
  refreshedHeader,
  refreshFamily,
  sameOrigin,
  scriptAddress,
  type RefreshContext,
  type SitesFile,
} from "./familySites";
import { switcherItems } from "./siteSwitcher";

// The KHWS form of the file the root writes (task 4.1's SitesJSON).
const file: SitesFile = {
  version: 1,
  switcher: true,
  network: {
    mark: "KHWS",
    label: "docs",
    url: "https://docs.khws.io/",
    links: [{ label: "GitHub", to: "https://github.com/khwstolle" }],
  },
  sites: [
    { label: "All projects", to: "https://docs.khws.io/" },
    {
      label: "Laco",
      to: "https://docs.khws.io/laco/",
      description: "Configuration.",
      icon: "i-lucide-braces",
    },
  ],
};
const copy = () => JSON.parse(JSON.stringify(file)) as Record<string, unknown>;
// The address the file is read from; its origin is the root's.
const ROOT = "https://docs.khws.io/sites.json";

describe("readSitesFile", () => {
  it("reads a version 1 file", () => {
    expect(readSitesFile(copy(), ROOT)).toEqual(file);
    const { network: _, switcher: __, ...bare } = file;
    expect(readSitesFile(JSON.parse(JSON.stringify(bare)), ROOT)).toEqual(bare);
  });

  it("keeps only the keys the theme reads", () => {
    const data = copy();
    data.extra = { a: 1 };
    (data.sites as Record<string, unknown>[])[0]!.target = "_blank";
    const read = readSitesFile(data, ROOT);
    expect(read).toEqual(file);
    expect(read).not.toHaveProperty("extra");
    expect(read!.sites[0]).not.toHaveProperty("target");
  });

  it("refuses another version or shape", () => {
    const with_ = (change: (data: Record<string, unknown>) => void) => {
      const data = copy();
      change(data);
      return data;
    };
    for (const [name, data] of Object.entries({
      "version 2": with_((d) => (d.version = 2)),
      "version as a string": with_((d) => (d.version = "1")),
      "no sites": with_((d) => delete d.sites),
      "sites not a list": with_((d) => (d.sites = {})),
      "a site without to": with_(
        (d) => delete (d.sites as Record<string, unknown>[])[1]!.to,
      ),
      "a site's label not a string": with_(
        (d) => ((d.sites as Record<string, unknown>[])[0]!.label = 3),
      ),
      "a description not a string": with_(
        (d) => ((d.sites as Record<string, unknown>[])[1]!.description = 1),
      ),
      "switcher not a boolean": with_((d) => (d.switcher = "yes")),
      "network not an object": with_((d) => (d.network = "KHWS")),
      "network links not a list": with_(
        (d) => ((d.network as Record<string, unknown>).links = {}),
      ),
      "a link without a label": with_(
        (d) =>
          ((d.network as Record<string, unknown>).links = [
            { to: "https://x/" },
          ]),
      ),
      null: null,
      "a string": "{}",
      "a list": [file],
    })) {
      expect(readSitesFile(data, ROOT), name).toBeNull();
    }
  });

  // The menu's addresses follow the build's rule for [[family.sites]]:
  // absolute http or https on the root's origin.
  it("refuses a site address the build would refuse", () => {
    for (const to of [
      "/laco/",
      "laco/",
      "//docs.khws.io/laco/",
      "https://other.io/laco/",
      "http://docs.khws.io/laco/",
      "https://docs.khws.io:8443/laco/",
      "ftp://docs.khws.io/laco/",
      "javascript:alert(1)",
      "not an address",
    ]) {
      const data = copy();
      (data.sites as Record<string, unknown>[])[1]!.to = to;
      expect(readSitesFile(data, ROOT), to).toBeNull();
    }
    // The default port is the same origin.
    const data = copy();
    (data.sites as Record<string, unknown>[])[1]!.to =
      "https://docs.khws.io:443/laco/";
    expect(readSitesFile(data, ROOT)).not.toBeNull();
    // The root's origin comes from the address read.
    expect(readSitesFile(copy(), "https://other.io/sites.json")).toBeNull();
    expect(readSitesFile(copy(), "not an address")).toBeNull();
  });

  // Bar links follow the build's rule for [family.bar] links: absolute
  // http or https on any origin. A relative one would resolve below each
  // member's own path.
  it("refuses a bar link that is not an absolute http or https address", () => {
    for (const to of [
      "javascript:alert(1)",
      "JavaScript:alert(1)",
      " \tjavascript:alert(1)",
      "\u0001javascript:alert(1)",
      "java\nscript:alert(1)",
      "data:text/html,<p>x</p>",
      "DATA:text/html,x",
      "vbscript:msgbox(1)",
    ]) {
      const data = copy();
      (data.network as { links: Array<{ to: string }> }).links[0]!.to = to;
      expect(readSitesFile(data, ROOT), JSON.stringify(to)).toBeNull();
    }
    for (const to of [
      "/about/",
      "../other/",
      "about/",
      "//docs.khws.io/about/",
      "mailto:a@b.io",
      "ftp://docs.khws.io/",
      "https://docs.khws.io:99999/",
      "#top",
      "",
    ]) {
      const data = copy();
      (data.network as { links: Array<{ to: string }> }).links[0]!.to = to;
      expect(readSitesFile(data, ROOT), JSON.stringify(to)).toBeNull();
    }
    for (const to of [
      "https://github.com/khwstolle",
      "http://example.org/about/",
      "https://docs.khws.io/laco/",
    ]) {
      const data = copy();
      (data.network as { links: Array<{ to: string }> }).links[0]!.to = to;
      expect(readSitesFile(data, ROOT), to).not.toBeNull();
    }
  });

  it("refuses a list that repeats an address", () => {
    const sites = copy();
    (sites.sites as Record<string, unknown>[]).push({
      label: "Again",
      to: "https://docs.khws.io/laco/",
    });
    expect(readSitesFile(sites, ROOT)).toBeNull();
    const links = copy();
    (
      links.network as { links: Array<{ label: string; to: string }> }
    ).links.push({ label: "Again", to: "https://github.com/khwstolle" });
    expect(readSitesFile(links, ROOT)).toBeNull();
    // A bar link that repeats a member which the root's sites = true
    // appends to the bar: the build refuses this root too.
    const member = copy();
    (
      member.network as { links: Array<{ label: string; to: string }> }
    ).links.push(
      { label: "Laco", to: "https://docs.khws.io/laco/" },
      { label: "Laco", to: "https://docs.khws.io/laco/" },
    );
    expect(readSitesFile(member, ROOT)).toBeNull();
    // The same address in both lists is fine.
    const both = copy();
    (
      both.network as { links: Array<{ label: string; to: string }> }
    ).links.push({ label: "Laco", to: "https://docs.khws.io/laco/" });
    expect(readSitesFile(both, ROOT)).not.toBeNull();
  });
});

describe("scriptAddress", () => {
  it("reads the scheme as a browser does", () => {
    expect(scriptAddress("javascript:x")).toBe(true);
    expect(scriptAddress("\u0000 \r\nJaVaScRiPt:x")).toBe(true);
    expect(scriptAddress("jav\tascript:x")).toBe(true);
    expect(scriptAddress("data:,x")).toBe(true);
    expect(scriptAddress("vbscript:x")).toBe(true);
    expect(scriptAddress("https://javascript.info/")).toBe(false);
    expect(scriptAddress("/javascript:x")).toBe(false);
  });
});

describe("sameOrigin", () => {
  it("accepts sites.json on the page's origin", () => {
    expect(sameOrigin("https://a.io/sites.json", "https://a.io/x/page")).toBe(
      true,
    );
    expect(
      sameOrigin(
        "http://127.0.0.1:9060/sites.json",
        "http://127.0.0.1:9060/one/",
      ),
    ).toBe(true);
    // The default port is the same origin.
    expect(sameOrigin("https://a.io:443/sites.json", "https://a.io/")).toBe(
      true,
    );
  });

  it("refuses another origin or a malformed address", () => {
    expect(sameOrigin("https://b.io/sites.json", "https://a.io/x/page")).toBe(
      false,
    );
    expect(sameOrigin("http://a.io/sites.json", "https://a.io/")).toBe(false);
    expect(sameOrigin("https://a.io:8443/sites.json", "https://a.io/")).toBe(
      false,
    );
    expect(sameOrigin("not an address", "https://a.io/")).toBe(false);
    expect(sameOrigin("/sites.json", "https://a.io/")).toBe(false);
    expect(sameOrigin("https://a.io/sites.json", "not an address")).toBe(false);
    // Two opaque origins are both "null" and not the same.
    expect(sameOrigin("data:application/json,{}", "about:blank")).toBe(false);
  });
});

describe("refreshedHeader", () => {
  it("replaces the bar's links when the bar is inherited", () => {
    // Only the links: the mark, label, and address stay as built.
    expect(refreshedHeader(file, { bar: true, menu: false })).toEqual({
      network: { links: file.network!.links },
    });
    const noLinks: SitesFile = { ...file, network: { mark: "KHWS" } };
    expect(refreshedHeader(noLinks, { bar: true, menu: false })).toEqual({
      network: { links: [] },
    });
  });

  it("replaces the menu when it is inherited", () => {
    expect(refreshedHeader(file, { bar: false, menu: true })).toEqual({
      sites: file.sites,
    });
  });

  it("leaves the bar alone when the file has none", () => {
    const { network: _, ...bare } = file;
    const header = refreshedHeader(bare, { bar: true, menu: false });
    expect(header).toEqual({});
    expect(header).not.toHaveProperty("network");
  });
});

describe("applyHeader", () => {
  // Nuxt's updateAppConfig would merge index by index and key by key; the
  // header keys are replaced whole.
  it("replaces a longer list, drops fields the root removed, and keeps the bar's name", () => {
    const header = {
      network: {
        mark: "OLD",
        label: "old",
        url: "https://docs.khws.io/",
        links: [
          { label: "A", to: "https://docs.khws.io/a/" },
          { label: "B", to: "https://docs.khws.io/b/" },
        ],
      },
      sites: [
        { label: "Root", to: "https://docs.khws.io/" },
        {
          label: "B",
          to: "https://docs.khws.io/b/",
          description: "Gone.",
          icon: "i-lucide-x",
        },
        { label: "C", to: "https://docs.khws.io/c/" },
      ],
    };
    applyHeader(header, {
      network: { links: [{ label: "C", to: "https://docs.khws.io/c/" }] },
      sites: [
        { label: "Root", to: "https://docs.khws.io/" },
        { label: "C", to: "https://docs.khws.io/c/" },
      ],
    });
    expect(header).toEqual({
      network: {
        mark: "OLD",
        label: "old",
        url: "https://docs.khws.io/",
        links: [{ label: "C", to: "https://docs.khws.io/c/" }],
      },
      sites: [
        { label: "Root", to: "https://docs.khws.io/" },
        { label: "C", to: "https://docs.khws.io/c/" },
      ],
    });
  });

  it("leaves a key the refresh does not give", () => {
    const header = { network: null, sites: [{ label: "A", to: "/a/" }] };
    applyHeader(header, {});
    // A site built without a bar gets none.
    applyHeader(header, { network: { links: [] } });
    expect(header).toEqual({
      network: null,
      sites: [{ label: "A", to: "/a/" }],
    });
  });
});

// A refreshed menu marks the current site as the built one does, whatever
// form the root writes its address in (switcherItems compares in
// normalPath's form).
it("marks the current site in a refreshed menu written without slashes", () => {
  const sites = refreshedHeader(
    {
      version: 1,
      sites: [
        { label: "All", to: "https://docs.khws.io" },
        { label: "Laco", to: "https://docs.khws.io/laco" },
      ],
    },
    { bar: false, menu: true },
  ).sites!;
  const items = switcherItems(sites, "/laco/", { label: "Laco", to: "/" });
  expect(items.map((item) => [item.label, item.current])).toEqual([
    ["All", false],
    ["Laco", true],
  ]);
});

describe("refreshFamily", () => {
  const address = "https://docs.khws.io/sites.json";
  const page = "https://docs.khws.io/laco/guide/";

  // The header as built.
  const built = {
    links: [{ label: "Built", to: "https://docs.khws.io/built/" }],
    sites: [{ label: "Built", to: "https://docs.khws.io/" }],
  };
  const key = `${CACHE_PREFIX}${address}`;
  // A stored copy that differs from the built values and from the file.
  const storedFile: SitesFile = {
    version: 1,
    network: {
      links: [{ label: "Stored", to: "https://docs.khws.io/stored/" }],
    },
    sites: [{ label: "Stored", to: "https://docs.khws.io/" }],
  };
  const answer = (
    status: number,
    body: () => Promise<unknown>,
    url = address,
  ) => ({ ok: status >= 200 && status < 300, status, url, json: body });

  function context(overrides: Partial<RefreshContext> = {}) {
    const store = new Map<string, string>();
    const applied: unknown[] = [];
    const debug = vi.fn();
    const fetch = vi.fn(async () => answer(200, async () => copy()));
    const ctx: RefreshContext = {
      sitesJson: address,
      refresh: { bar: true, menu: true },
      page,
      storage: {
        getItem: (key) => store.get(key) ?? null,
        setItem: (key, value) => void store.set(key, value),
        removeItem: (key) => void store.delete(key),
      },
      fetch,
      apply: (header) => void applied.push(header),
      built,
      debug,
      ...overrides,
    };
    return { ctx, store, applied, debug, fetch };
  }

  it("fetches the file, stores it, and applies it", async () => {
    const { ctx, store, applied, debug, fetch } = context();
    expect(await refreshFamily(ctx)).toBe("refreshed");
    expect(fetch).toHaveBeenCalledWith(address, {
      headers: { Accept: "application/json" },
    });
    expect(JSON.parse(store.get(`${CACHE_PREFIX}${address}`)!)).toEqual(file);
    expect(applied).toEqual([
      { network: { links: file.network!.links }, sites: file.sites },
    ]);
    expect(debug).not.toHaveBeenCalled();
  });

  it("applies the stored copy first, then the fetched file", async () => {
    const stored: SitesFile = {
      version: 1,
      sites: [{ label: "Stored", to: "https://docs.khws.io/" }],
    };
    const { ctx, store, applied } = context({
      refresh: { bar: false, menu: true },
    });
    store.set(`${CACHE_PREFIX}${address}`, JSON.stringify(stored));
    expect(await refreshFamily(ctx)).toBe("refreshed");
    expect(applied).toEqual([{ sites: stored.sites }, { sites: file.sites }]);
  });

  it("does nothing without an address, a refresh, or the same origin", async () => {
    for (const overrides of [
      { sitesJson: undefined },
      { refresh: undefined },
      { refresh: { bar: false, menu: false } },
      { page: "https://other.io/laco/" },
      { sitesJson: "http://docs.khws.io/sites.json" },
    ]) {
      const { ctx, applied, fetch, debug } = context(overrides);
      expect(await refreshFamily(ctx), JSON.stringify(overrides)).toBe(
        "skipped",
      );
      expect(fetch).not.toHaveBeenCalled();
      expect(applied).toEqual([]);
      expect(debug).not.toHaveBeenCalled();
    }
  });

  // A network error says nothing about the file: what is shown stays,
  // the stored copy included.
  it("keeps what is shown after a network error or a server error", async () => {
    const answers: Record<string, RefreshContext["fetch"]> = {
      "the fetch rejects": async () => {
        throw new TypeError("Failed to fetch");
      },
      "the fetch times out": async () => {
        throw new DOMException("The operation timed out.", "TimeoutError");
      },
      "the body read fails": async () =>
        answer(200, async () => {
          throw new TypeError("network error");
        }),
      "a 500": async () => answer(500, async () => ({})),
      "a 503": async () => answer(503, async () => ({})),
    };
    for (const [name, fetch] of Object.entries(answers)) {
      // Without a stored copy: the built values stay, nothing is stored.
      const fresh = context({ fetch });
      expect(await refreshFamily(fresh.ctx), name).toBe("kept");
      expect(fresh.applied, name).toEqual([]);
      expect(fresh.store.size, name).toBe(0);
      expect(fresh.debug, name).toHaveBeenCalledTimes(1);
      // With one: it stays shown and stored.
      const { ctx, store, applied, debug } = context({ fetch });
      store.set(key, JSON.stringify(storedFile));
      expect(await refreshFamily(ctx), name).toBe("kept");
      expect(applied, name).toEqual([
        { network: storedFile.network, sites: storedFile.sites },
      ]);
      expect(store.get(key), name).toBe(JSON.stringify(storedFile));
      expect(debug, name).toHaveBeenCalledTimes(1);
    }
  });

  // A definite answer says the root has no usable file: the stored copy goes
  // and the built values show again.
  it("clears the stored copy after a definite answer", async () => {
    const answers: Record<string, RefreshContext["fetch"]> = {
      "a 404": async () => answer(404, async () => ({})),
      "a 410": async () => answer(410, async () => ({})),
      "not JSON": async () =>
        answer(200, async () => {
          throw new SyntaxError("Unexpected token <");
        }),
      "version 2": async () =>
        answer(200, async () => ({ ...copy(), version: 2 })),
      "a site without to": async () =>
        answer(200, async () => ({ version: 1, sites: [{ label: "A" }] })),
      "a site on another origin": async () =>
        answer(200, async () => ({
          version: 1,
          sites: [{ label: "A", to: "https://other.io/" }],
        })),
      "a bar link with a script address": async () =>
        answer(200, async () => ({
          version: 1,
          network: { links: [{ label: "A", to: "javascript:alert(1)" }] },
          sites: [],
        })),
      "a repeated address": async () =>
        answer(200, async () => ({
          version: 1,
          sites: [
            { label: "A", to: "https://docs.khws.io/a/" },
            { label: "B", to: "https://docs.khws.io/a/" },
          ],
        })),
      "a redirect to another origin": async () =>
        answer(200, async () => copy(), "https://other.io/sites.json"),
    };
    for (const [name, fetch] of Object.entries(answers)) {
      // Without a stored copy the built values are already shown.
      const fresh = context({ fetch });
      expect(await refreshFamily(fresh.ctx), name).toBe("cleared");
      expect(fresh.applied, name).toEqual([]);
      expect(fresh.debug, name).toHaveBeenCalledTimes(1);
      // With one: shown first, then replaced by the built values, and gone.
      const { ctx, store, applied, debug } = context({ fetch });
      store.set(key, JSON.stringify(storedFile));
      expect(await refreshFamily(ctx), name).toBe("cleared");
      expect(applied, name).toEqual([
        { network: storedFile.network, sites: storedFile.sites },
        { network: { links: built.links }, sites: built.sites },
      ]);
      expect(store.has(key), name).toBe(false);
      expect(debug, name).toHaveBeenCalledTimes(1);
    }
  });

  it("puts back only what the site refreshes", async () => {
    const { ctx, store, applied } = context({
      refresh: { bar: false, menu: true },
      fetch: async () => answer(404, async () => ({})),
    });
    store.set(key, JSON.stringify(storedFile));
    expect(await refreshFamily(ctx)).toBe("cleared");
    expect(applied).toEqual([
      { sites: storedFile.sites },
      { sites: built.sites },
    ]);
  });

  // A built bar without links or a built menu that is absent shows empty
  // after a definite answer, as the apply path does for a file without them.
  it("puts back an empty list when the built one had none", async () => {
    const { ctx, store, applied } = context({
      built: {},
      fetch: async () => answer(404, async () => ({})),
    });
    store.set(key, JSON.stringify(storedFile));
    expect(await refreshFamily(ctx)).toBe("cleared");
    expect(applied).toEqual([
      { network: storedFile.network, sites: storedFile.sites },
      { network: { links: [] }, sites: [] },
    ]);
    expect(store.has(key)).toBe(false);
  });

  it("follows a redirect that stays on the origin", async () => {
    const { ctx, applied } = context({
      fetch: async () =>
        answer(200, async () => copy(), "https://docs.khws.io/v2/sites.json"),
    });
    expect(await refreshFamily(ctx)).toBe("refreshed");
    expect(applied).toHaveLength(1);
  });

  it("ignores storage that throws and a damaged stored copy", async () => {
    const throwing = {
      getItem: () => {
        throw new DOMException("blocked", "SecurityError");
      },
      setItem: () => {
        throw new DOMException("full", "QuotaExceededError");
      },
      removeItem: () => {
        throw new DOMException("blocked", "SecurityError");
      },
    };
    for (const storage of [throwing, null]) {
      const { ctx, applied, debug } = context({ storage });
      expect(await refreshFamily(ctx)).toBe("refreshed");
      expect(applied).toHaveLength(1);
      expect(debug).not.toHaveBeenCalled();
      const gone = context({
        storage,
        fetch: async () => answer(404, async () => ({})),
      });
      expect(await refreshFamily(gone.ctx)).toBe("cleared");
    }
    for (const damaged of ["{not json", JSON.stringify({ version: 2 })]) {
      const { ctx, store, applied } = context();
      store.set(`${CACHE_PREFIX}${address}`, damaged);
      expect(await refreshFamily(ctx)).toBe("refreshed");
      expect(applied).toEqual([
        { network: { links: file.network!.links }, sites: file.sites },
      ]);
    }
  });

  // A root that removed its bar: the stored copy's links give way to the
  // built ones, as the menu gives way to the file's.
  it("puts back the built links when the fetched file has no bar", async () => {
    const { network: _, ...bare } = file;
    const { ctx, store, applied } = context({
      fetch: async () =>
        answer(200, async () => JSON.parse(JSON.stringify(bare))),
    });
    store.set(key, JSON.stringify(storedFile));
    expect(await refreshFamily(ctx)).toBe("refreshed");
    expect(applied).toEqual([
      { network: storedFile.network, sites: storedFile.sites },
      { network: { links: built.links }, sites: file.sites },
    ]);
  });

  it("applies nothing when the file has nothing the site refreshes", async () => {
    const { ctx, applied } = context({
      refresh: { bar: true, menu: false },
      fetch: async () => answer(200, async () => ({ version: 1, sites: [] })),
    });
    expect(await refreshFamily(ctx)).toBe("refreshed");
    expect(applied).toEqual([]);
  });
});

// The plugin passes the browser's storage, fetch, and app config, and starts
// after hydration has finished, so hydration sees the built values.
it("wires the plugin to the app config after hydration", () => {
  const plugin = readFileSync(
    new URL("../plugins/family-refresh.client.ts", import.meta.url),
    "utf8",
  );
  expect(plugin).toMatch(/^ {2}onNuxtReady\(\(\) => \{$/m);
  expect(plugin).not.toMatch(/app:mounted"/);
  expect(plugin).toMatch(/sitesJson: family\?\.sitesJson/);
  expect(plugin).toMatch(/refresh: family\?\.refresh/);
  expect(plugin).toMatch(/page: window\.location\.href/);
  expect(plugin).toMatch(/applyHeader\(appConfig\.header, header\)/);
  // The built lists are copied before anything is applied.
  expect(plugin).toMatch(
    /const built = JSON\.parse\(\s*JSON\.stringify\(\{\s*links: appConfig\.header\?\.network\?\.links,\s*sites: appConfig\.header\?\.sites \?\? undefined,/,
  );
  expect(plugin.indexOf("const built")).toBeLessThan(
    plugin.indexOf("void refreshFamily"),
  );
  expect(plugin).toMatch(/console\.debug\(message\)/);
});
