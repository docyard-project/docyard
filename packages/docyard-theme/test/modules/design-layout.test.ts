import { describe, it, expect, afterEach } from "vitest";
import { parse } from "yaml";
import { defu } from "defu";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import {
  designLayoutToAppConfig,
  insertLayoutAppConfig,
  LAYOUT_APP_CONFIG_PATHS,
  validateLayout,
} from "../../modules/runtime/utils/design-layout";
import {
  resolveExtends,
  validateTokens,
} from "../../modules/runtime/utils/design-tokens";

describe("validateLayout", () => {
  it("accepts an absent or null block", () => {
    expect(() => validateLayout(undefined)).not.toThrow();
    expect(() => validateLayout(null)).not.toThrow();
  });

  it("accepts a block using every key", () => {
    expect(() =>
      validateLayout({
        navigation: "header",
        breadcrumbs: "bar",
        search: { style: "field", placement: "sidebar" },
        sidebar: { title: true, filter: false },
        toc: {
          placement: "sidebar",
          bottomPlacement: "article",
          title: "Contents",
        },
        header: { toggleSide: "left", menuDropdowns: false },
        colorMode: "dark",
        syntax: "variables",
      }),
    ).not.toThrow();
  });

  it("accepts a network bar with a list of links", () => {
    expect(() =>
      validateLayout({
        network: {
          mark: "P8N",
          label: "docs",
          url: "https://example.org/",
          links: [{ label: "One", to: "https://example.org/one/" }],
        },
      }),
    ).not.toThrow();
  });

  it("rejects network links that are not a list of labeled targets", () => {
    expect(() => validateLayout({ network: { links: "one" } })).toThrow(
      /layout\.network\.links must be a list/,
    );
    expect(() => validateLayout({ network: { links: ["one"] } })).toThrow(
      /layout\.network\.links\[0\] must be an object/,
    );
    expect(() =>
      validateLayout({ network: { links: [{ label: "One" }] } }),
    ).toThrow(/layout\.network\.links\[0\] needs a "to"/);
    expect(() =>
      validateLayout({ network: { links: [{ label: "One", to: "/", x: 1 }] } }),
    ).toThrow(/Unknown design layout key "layout\.network\.links\[0\]\.x"/);
  });

  it("accepts a list of sites", () => {
    expect(() =>
      validateLayout({
        sites: [
          { label: "One", to: "https://example.org/one/" },
          { label: "Two", to: "/two/", description: "The second" },
        ],
      }),
    ).not.toThrow();
  });

  it("rejects sites that are not a list of labeled targets", () => {
    expect(() => validateLayout({ sites: "one" })).toThrow(
      /layout\.sites must be a list/,
    );
    expect(() => validateLayout({ sites: [{ label: "One" }] })).toThrow(
      /layout\.sites\[0\] needs a "to"/,
    );
    expect(() =>
      validateLayout({ sites: [{ label: "One", to: "/", x: 1 }] }),
    ).toThrow(/Unknown design layout key "layout\.sites\[0\]\.x"/);
  });

  it("rejects a non-object block", () => {
    expect(() => validateLayout("top")).toThrow(/"layout" must be an object/);
    expect(() => validateLayout(["top"])).toThrow(/must be an object/);
  });

  it("rejects an unknown top-level key", () => {
    expect(() => validateLayout({ nav: "top" })).toThrow(
      /Unknown design layout key "layout\.nav"/,
    );
  });

  it("rejects an unknown nested key", () => {
    expect(() => validateLayout({ toc: { foo: 1 } })).toThrow(
      /Unknown design layout key "layout\.toc\.foo"/,
    );
  });

  it("rejects an out-of-range enum value", () => {
    expect(() => validateLayout({ navigation: "bottom" })).toThrow(
      /layout\.navigation must be one of sidebar, tabs, header \(got: "bottom"\)/,
    );
    expect(() => validateLayout({ search: { placement: "footer" } })).toThrow(
      /layout\.search\.placement/,
    );
  });

  it("rejects a non-boolean flag", () => {
    expect(() => validateLayout({ sidebar: { filter: "yes" } })).toThrow(
      /layout\.sidebar\.filter must be true or false/,
    );
  });

  it("accepts the sidebar title's string values and rejects others", () => {
    for (const title of [true, false, "section", "site"]) {
      expect(() => validateLayout({ sidebar: { title } })).not.toThrow();
    }
    expect(designLayoutToAppConfig({ sidebar: { title: "site" } })).toEqual({
      header: { sidebarTitle: "site" },
    });
    expect(() => validateLayout({ sidebar: { title: "yes" } })).toThrow(
      /layout\.sidebar\.title must be true, false, section, or site \(got: "yes"\)/,
    );
  });

  it("rejects a non-string title and a non-object group", () => {
    expect(() => validateLayout({ toc: { title: 3 } })).toThrow(
      /layout\.toc\.title must be a string/,
    );
    expect(() => validateLayout({ search: "field" })).toThrow(
      /layout\.search must be an object/,
    );
  });

  it("is applied by validateTokens", () => {
    expect(() => validateTokens({ layout: { colorMode: "dim" } })).toThrow(
      /layout\.colorMode/,
    );
    expect(() =>
      validateTokens({ layout: { navigation: "tabs" } }),
    ).not.toThrow();
  });
});

describe("designLayoutToAppConfig", () => {
  it("returns an empty object for an absent or empty block", () => {
    expect(designLayoutToAppConfig(undefined)).toEqual({});
    expect(designLayoutToAppConfig(null)).toEqual({});
    expect(designLayoutToAppConfig({})).toEqual({});
  });

  it("contains only the keys the block sets", () => {
    expect(designLayoutToAppConfig({ navigation: "tabs" })).toEqual({
      header: { navigation: "tabs" },
    });
    expect(
      designLayoutToAppConfig({ toc: { bottomPlacement: "article" } }),
    ).toEqual({
      toc: { bottom: { placement: "article" } },
    });
  });

  it("maps the network bar onto the header config", () => {
    const network = {
      mark: "P8N",
      label: "docs",
      url: "https://example.org/",
      links: [{ label: "One", to: "https://example.org/one/" }],
    };
    expect(designLayoutToAppConfig({ network })).toEqual({
      header: { network },
    });
  });

  it("maps the sites onto the header config", () => {
    const sites = [{ label: "One", to: "https://example.org/one/" }];
    expect(designLayoutToAppConfig({ sites })).toEqual({ header: { sites } });
  });

  it("keeps false flags", () => {
    expect(designLayoutToAppConfig({ sidebar: { filter: false } })).toEqual({
      header: { sidebarFilter: false },
    });
  });

  it("maps every key and drops the build-time syntax key", () => {
    expect(
      designLayoutToAppConfig({
        navigation: "header",
        breadcrumbs: "inline",
        search: { style: "button", placement: "sidebar" },
        sidebar: { title: true, filter: true },
        toc: {
          placement: "sidebar",
          bottomPlacement: "header",
          title: "Contents",
        },
        header: { toggleSide: "left", menuDropdowns: false },
        colorMode: "light",
        syntax: "variables",
      }),
    ).toEqual({
      header: {
        navigation: "header",
        searchStyle: "button",
        searchPlacement: "sidebar",
        sidebarTitle: true,
        sidebarFilter: true,
        toggleSide: "left",
        menuDropdowns: false,
      },
      docyard: { breadcrumbs: "inline", colorMode: "light" },
      toc: {
        placement: "sidebar",
        title: "Contents",
        bottom: { placement: "header" },
      },
    });
  });

  it("lists every produced key in LAYOUT_APP_CONFIG_PATHS", () => {
    const full = designLayoutToAppConfig({
      navigation: "header",
      breadcrumbs: "inline",
      search: { style: "button", placement: "sidebar" },
      sidebar: { title: true, filter: true },
      toc: { placement: "sidebar", bottomPlacement: "header", title: "T" },
      header: { toggleSide: "left", menuDropdowns: false },
      colorMode: "light",
      network: { label: "docs", links: [{ label: "One", to: "/one" }] },
      sites: [{ label: "One", to: "/one" }],
    });
    const leaves: string[] = [];
    const walk = (obj: Record<string, unknown>, prefix: string) => {
      for (const [k, v] of Object.entries(obj)) {
        const path = prefix ? `${prefix}.${k}` : k;
        // The network bar and the sites are set and restored as one value.
        if (
          v &&
          typeof v === "object" &&
          path !== "header.network" &&
          path !== "header.sites"
        )
          walk(v as Record<string, unknown>, path);
        else leaves.push(path);
      }
    };
    walk(full as Record<string, unknown>, "");
    expect([...leaves].sort()).toEqual([...LAYOUT_APP_CONFIG_PATHS].sort());
  });
});

describe("insertLayoutAppConfig", () => {
  const isTheme = (p: string) => p === "/theme/app/app.config.ts";
  const layoutPath = "/build/docyard-design-layout.app.config.mjs";

  it("goes directly before the theme's own config", () => {
    expect(
      insertLayoutAppConfig(
        [
          "/site/app/app.config.ts",
          "/mid/app/app.config.ts",
          "/theme/app/app.config.ts",
        ],
        isTheme,
        layoutPath,
      ),
    ).toEqual([
      "/site/app/app.config.ts",
      "/mid/app/app.config.ts",
      layoutPath,
      "/theme/app/app.config.ts",
    ]);
  });

  it("goes first when the site has no config of its own", () => {
    expect(
      insertLayoutAppConfig(["/theme/app/app.config.ts"], isTheme, layoutPath),
    ).toEqual([layoutPath, "/theme/app/app.config.ts"]);
  });

  it("goes last when the theme config is absent", () => {
    expect(
      insertLayoutAppConfig(["/site/app/app.config.ts"], isTheme, layoutPath),
    ).toEqual(["/site/app/app.config.ts", layoutPath]);
  });

  it("does not duplicate the entry when run again", () => {
    const once = insertLayoutAppConfig(
      ["/site/app/app.config.ts", "/theme/app/app.config.ts"],
      isTheme,
      layoutPath,
    );
    expect(insertLayoutAppConfig(once, isTheme, layoutPath)).toEqual(once);
  });
});

describe("layout with extends", () => {
  const tmpDirs: string[] = [];
  afterEach(() => {
    for (const dir of tmpDirs.splice(0))
      rmSync(dir, { recursive: true, force: true });
  });

  it("merges the site's layout over the preset's, key by key", () => {
    const dir = mkdtempSync(join(tmpdir(), "docyard-designs-layout-test-"));
    tmpDirs.push(dir);
    mkdirSync(join(dir, "base"));
    writeFileSync(
      join(dir, "base", "DESIGN.md"),
      "---\nlayout:\n  navigation: header\n  breadcrumbs: bar\n  toc:\n    placement: sidebar\n---",
    );
    const res = resolveExtends(
      { extends: "base", layout: { breadcrumbs: "inline" } },
      dir,
      parse,
    );
    const merged = defu(res.tokens, res.parent) as Record<string, unknown>;
    expect(merged.layout).toEqual({
      navigation: "header",
      breadcrumbs: "inline",
      toc: { placement: "sidebar" },
    });
  });
});
