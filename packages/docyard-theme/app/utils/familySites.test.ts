import { readFileSync } from "node:fs";
import { describe, expect, it, vi } from "vitest";
import {
  applyHeader,
  CACHE_PREFIX,
  readSitesFile,
  refreshedHeader,
  refreshFamily,
  sameOrigin,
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

describe("readSitesFile", () => {
  it("reads a version 1 file", () => {
    expect(readSitesFile(copy())).toEqual(file);
    const { network: _, switcher: __, ...bare } = file;
    expect(readSitesFile(JSON.parse(JSON.stringify(bare)))).toEqual(bare);
  });

  it("keeps only the keys the theme reads", () => {
    const data = copy();
    data.extra = { a: 1 };
    (data.sites as Record<string, unknown>[])[0]!.target = "_blank";
    const read = readSitesFile(data);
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
      expect(readSitesFile(data), name).toBeNull();
    }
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

  function context(overrides: Partial<RefreshContext> = {}) {
    const store = new Map<string, string>();
    const applied: unknown[] = [];
    const debug = vi.fn();
    const fetch = vi.fn(async () => ({
      ok: true,
      status: 200,
      json: async () => copy(),
    }));
    const ctx: RefreshContext = {
      sitesJson: address,
      refresh: { bar: true, menu: true },
      page,
      storage: {
        getItem: (key) => store.get(key) ?? null,
        setItem: (key, value) => void store.set(key, value),
      },
      fetch,
      apply: (header) => void applied.push(header),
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

  it("keeps what is shown when the fetch gives no readable file", async () => {
    const answers: Record<string, RefreshContext["fetch"]> = {
      "a network error": async () => {
        throw new TypeError("Failed to fetch");
      },
      "a 404": async () => ({ ok: false, status: 404, json: async () => ({}) }),
      "not JSON": async () => ({
        ok: true,
        status: 200,
        json: async () => {
          throw new SyntaxError("Unexpected token <");
        },
      }),
      "version 2": async () => ({
        ok: true,
        status: 200,
        json: async () => ({ ...copy(), version: 2 }),
      }),
      "a site without to": async () => ({
        ok: true,
        status: 200,
        json: async () => ({ version: 1, sites: [{ label: "A" }] }),
      }),
    };
    for (const [name, fetch] of Object.entries(answers)) {
      const { ctx, store, applied, debug } = context({ fetch });
      expect(await refreshFamily(ctx), name).toBe("kept");
      expect(applied, name).toEqual([]);
      expect(store.size, name).toBe(0);
      expect(debug, name).toHaveBeenCalledTimes(1);
    }
  });

  it("ignores storage that throws and a damaged stored copy", async () => {
    const throwing = {
      getItem: () => {
        throw new DOMException("blocked", "SecurityError");
      },
      setItem: () => {
        throw new DOMException("full", "QuotaExceededError");
      },
    };
    for (const storage of [throwing, null]) {
      const { ctx, applied, debug } = context({ storage });
      expect(await refreshFamily(ctx)).toBe("refreshed");
      expect(applied).toHaveLength(1);
      expect(debug).not.toHaveBeenCalled();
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

  it("applies nothing when the file has nothing the site refreshes", async () => {
    const { ctx, applied } = context({
      refresh: { bar: true, menu: false },
      fetch: async () => ({
        ok: true,
        status: 200,
        json: async () => ({ version: 1, sites: [] }),
      }),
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
  expect(plugin).toMatch(/console\.debug\(message\)/);
});
