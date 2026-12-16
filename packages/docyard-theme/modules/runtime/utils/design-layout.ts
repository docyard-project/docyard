// A design's `layout:` block (DESIGN.md frontmatter) selects structural site
// options: navigation mode, breadcrumbs, search and sidebar treatment, table of
// contents placement, and forced color mode. This file maps the block onto the
// matching app config keys and validates it. It has no Node or Nuxt imports so
// both the build-time design module and client code (a runtime preset switcher)
// can use it.

// How a site navigates. "sidebar": only the left sidebar, which lists the
// whole site; the header has no navigation. "tabs": the sidebar's sections
// are tabs in the header and the sidebar lists the active tab's pages.
// "header": the header lists the top-level sections and the sidebar lists the
// active section's pages.
export type Navigation = "sidebar" | "tabs" | "header";

export type NetworkBar = {
  mark?: string;
  label?: string;
  url?: string;
  links?: Array<{ label: string; to: string }>;
};

export type SiteLink = { label: string; to: string; description?: string };

export type DesignLayout = {
  navigation?: Navigation;
  breadcrumbs?: "none" | "inline" | "bar";
  search?: {
    style?: "auto" | "field" | "button";
    placement?: "header" | "sidebar";
  };
  // title: true or "section" shows the active section's title (the site
  // name outside any section); "site" always shows the site name.
  sidebar?: { title?: boolean | "section" | "site"; filter?: boolean };
  toc?: {
    placement?: "rail" | "sidebar";
    bottomPlacement?: "rail" | "article" | "header";
    title?: string;
  };
  header?: {
    toggleSide?: "left" | "right";
    menuDropdowns?: boolean;
  };
  colorMode?: "auto" | "light" | "dark";
  // A bar above the site header that is the same on every site using the
  // design: a name (`mark` set apart in the accent color, then `label`) that
  // links to `url`, and links to the sibling sites.
  network?: NetworkBar;
  // The sites of one family. The site title in the header becomes a menu that
  // lists them, so a reader can switch between the sites of the design.
  sites?: SiteLink[];
  // Build time only: selects the code highlighting theme. "github" keeps the
  // fixed GitHub light/dark themes; "variables" colors tokens through CSS
  // variables that a design can override.
  syntax?: "github" | "variables";
};

export type LayoutAppConfig = {
  header?: {
    navigation?: Navigation;
    searchStyle?: "auto" | "field" | "button";
    searchPlacement?: "header" | "sidebar";
    sidebarTitle?: boolean | "section" | "site";
    sidebarFilter?: boolean;
    toggleSide?: "left" | "right";
    menuDropdowns?: boolean;
    network?: NetworkBar;
    sites?: SiteLink[];
  };
  docyard?: {
    breadcrumbs?: "none" | "inline" | "bar";
    colorMode?: "auto" | "light" | "dark";
  };
  toc?: {
    placement?: "rail" | "sidebar";
    title?: string;
    bottom?: { placement?: "rail" | "article" | "header" };
  };
};

// Every app config key a layout block can set, as dotted paths. A runtime
// switcher snapshots exactly these before applying a layout so it can restore
// the site's own values later.
export const LAYOUT_APP_CONFIG_PATHS = [
  "header.navigation",
  "header.searchStyle",
  "header.searchPlacement",
  "header.sidebarTitle",
  "header.sidebarFilter",
  "header.toggleSide",
  "header.menuDropdowns",
  "header.network",
  "header.sites",
  "docyard.breadcrumbs",
  "docyard.colorMode",
  "toc.placement",
  "toc.title",
  "toc.bottom.placement",
] as const;

type Rule =
  | { kind: "enum"; values: readonly string[] }
  // `also` lists string values accepted besides true and false.
  | { kind: "boolean"; also?: readonly string[] }
  | { kind: "string" }
  | { kind: "object"; fields: Record<string, Rule> }
  // A list of objects; each item must set every key in `required`.
  | {
      kind: "list";
      fields: Record<string, Rule>;
      required: readonly string[];
    };

export const NAVIGATION_VALUES = ["sidebar", "tabs", "header"] as const;

const LAYOUT_SCHEMA: Record<string, Rule> = {
  navigation: { kind: "enum", values: NAVIGATION_VALUES },
  breadcrumbs: { kind: "enum", values: ["none", "inline", "bar"] },
  search: {
    kind: "object",
    fields: {
      style: { kind: "enum", values: ["auto", "field", "button"] },
      placement: { kind: "enum", values: ["header", "sidebar"] },
    },
  },
  sidebar: {
    kind: "object",
    fields: {
      title: { kind: "boolean", also: ["section", "site"] },
      filter: { kind: "boolean" },
    },
  },
  toc: {
    kind: "object",
    fields: {
      placement: { kind: "enum", values: ["rail", "sidebar"] },
      bottomPlacement: {
        kind: "enum",
        values: ["rail", "article", "header"],
      },
      title: { kind: "string" },
    },
  },
  header: {
    kind: "object",
    fields: {
      toggleSide: { kind: "enum", values: ["left", "right"] },
      menuDropdowns: { kind: "boolean" },
    },
  },
  colorMode: { kind: "enum", values: ["auto", "light", "dark"] },
  network: {
    kind: "object",
    fields: {
      mark: { kind: "string" },
      label: { kind: "string" },
      url: { kind: "string" },
      links: {
        kind: "list",
        fields: { label: { kind: "string" }, to: { kind: "string" } },
        required: ["label", "to"],
      },
    },
  },
  sites: {
    kind: "list",
    fields: {
      label: { kind: "string" },
      to: { kind: "string" },
      description: { kind: "string" },
    },
    required: ["label", "to"],
  },
  syntax: { kind: "enum", values: ["github", "variables"] },
};

function describe(val: unknown): string {
  if (Array.isArray(val)) return "an array";
  if (val === null) return "null";
  return typeof val === "string" ? JSON.stringify(val) : String(val);
}

function checkFields(
  obj: Record<string, unknown>,
  fields: Record<string, Rule>,
  prefix: string,
) {
  for (const [key, val] of Object.entries(obj)) {
    const name = `${prefix}.${key}`;
    const rule = fields[key];
    if (!rule) {
      throw new Error(
        `[docyard:theme] Unknown design layout key "${name}" (allowed under ${prefix}: ${Object.keys(
          fields,
        ).join(", ")})`,
      );
    }
    if (val === undefined || val === null) continue;
    switch (rule.kind) {
      case "enum":
        if (typeof val !== "string" || !rule.values.includes(val)) {
          throw new Error(
            `[docyard:theme] Invalid design layout value: ${name} must be one of ${rule.values.join(
              ", ",
            )} (got: ${describe(val)})`,
          );
        }
        break;
      case "boolean": {
        const also = rule.also ?? [];
        if (
          typeof val !== "boolean" &&
          !(typeof val === "string" && also.includes(val))
        ) {
          throw new Error(
            `[docyard:theme] Invalid design layout value: ${name} must be ${
              also.length
                ? `true, false, ${also.slice(0, -1).join(", ")}${
                    also.length > 1 ? "," : ""
                  } or ${also.at(-1)}`
                : "true or false"
            } (got: ${describe(val)})`,
          );
        }
        break;
      }
      case "string":
        if (typeof val !== "string") {
          throw new Error(
            `[docyard:theme] Invalid design layout value: ${name} must be a string (got: ${describe(
              val,
            )})`,
          );
        }
        break;
      case "object":
        if (typeof val !== "object" || Array.isArray(val)) {
          throw new Error(
            `[docyard:theme] Invalid design layout value: ${name} must be an object (got: ${describe(
              val,
            )})`,
          );
        }
        checkFields(val as Record<string, unknown>, rule.fields, name);
        break;
      case "list":
        if (!Array.isArray(val)) {
          throw new Error(
            `[docyard:theme] Invalid design layout value: ${name} must be a list (got: ${describe(
              val,
            )})`,
          );
        }
        val.forEach((item, i) => {
          const at = `${name}[${i}]`;
          if (!item || typeof item !== "object" || Array.isArray(item)) {
            throw new Error(
              `[docyard:theme] Invalid design layout value: ${at} must be an object (got: ${describe(
                item,
              )})`,
            );
          }
          checkFields(item as Record<string, unknown>, rule.fields, at);
          for (const key of rule.required) {
            if ((item as Record<string, unknown>)[key] == null) {
              throw new Error(
                `[docyard:theme] Invalid design layout value: ${at} needs a "${key}"`,
              );
            }
          }
        });
        break;
    }
  }
}

// Throws a descriptive error for an unknown key or an out-of-range value.
// An absent or null block is valid (no layout changes).
export function validateLayout(layout: unknown): void {
  if (layout === undefined || layout === null) return;
  if (typeof layout !== "object" || Array.isArray(layout)) {
    throw new Error(
      `[docyard:theme] Malformed token structure: "layout" must be an object (got: ${describe(
        layout,
      )})`,
    );
  }
  checkFields(layout as Record<string, unknown>, LAYOUT_SCHEMA, "layout");
}

// Places the generated layout app config in Nuxt's list of app config files,
// which is ordered highest priority first (the site's own file, then each
// extended layer's). Inserting it directly before the theme's own file makes
// the layout override the theme defaults while the site's app config, and any
// layer between the site and the theme, still wins. When the theme's file is
// absent from the list the layout goes last, above only the inline defaults.
export function insertLayoutAppConfig(
  configs: string[],
  isThemeConfig: (path: string) => boolean,
  layoutConfigPath: string,
): string[] {
  const index = configs.findIndex(isThemeConfig);
  const out = configs.filter((p) => p !== layoutConfigPath);
  const at = index < 0 ? out.length : out.findIndex(isThemeConfig);
  out.splice(at, 0, layoutConfigPath);
  return out;
}

// Maps a layout block onto a partial app config holding only the keys the
// block sets. `syntax` is build-time configuration and has no app config key.
export function designLayoutToAppConfig(
  layout: DesignLayout | null | undefined,
): LayoutAppConfig {
  const out: LayoutAppConfig = {};
  if (!layout) return out;
  const header: NonNullable<LayoutAppConfig["header"]> = {};
  const docyard: NonNullable<LayoutAppConfig["docyard"]> = {};
  const toc: NonNullable<LayoutAppConfig["toc"]> = {};

  if (layout.navigation != null) header.navigation = layout.navigation;
  if (layout.search?.style != null) header.searchStyle = layout.search.style;
  if (layout.search?.placement != null)
    header.searchPlacement = layout.search.placement;
  if (layout.sidebar?.title != null) header.sidebarTitle = layout.sidebar.title;
  if (layout.sidebar?.filter != null)
    header.sidebarFilter = layout.sidebar.filter;
  if (layout.header?.toggleSide != null)
    header.toggleSide = layout.header.toggleSide;
  if (layout.header?.menuDropdowns != null)
    header.menuDropdowns = layout.header.menuDropdowns;
  if (layout.network != null) header.network = layout.network;
  if (layout.sites != null) header.sites = layout.sites;

  if (layout.breadcrumbs != null) docyard.breadcrumbs = layout.breadcrumbs;
  if (layout.colorMode != null) docyard.colorMode = layout.colorMode;

  if (layout.toc?.placement != null) toc.placement = layout.toc.placement;
  if (layout.toc?.title != null) toc.title = layout.toc.title;
  if (layout.toc?.bottomPlacement != null)
    toc.bottom = { placement: layout.toc.bottomPlacement };

  if (Object.keys(header).length) out.header = header;
  if (Object.keys(docyard).length) out.docyard = docyard;
  if (Object.keys(toc).length) out.toc = toc;
  return out;
}
