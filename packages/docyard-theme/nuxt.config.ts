import { createRequire } from "node:module";
import { defineNuxtConfig } from "nuxt/config";
import { createResolver } from "@nuxt/kit";
import { PRERENDER_UNSAFE } from "./app/utils/apiFile";
import remarkCite from "./remark/cite";
import remarkCrossref from "./remark/crossref";
import rehypeCrossrefFloats from "./remark/crossref-floats";
import { variablesHighlightTheme } from "./modules/runtime/utils/syntax-theme";
import {
  resolveContentPrerender,
  resolveOgImage,
  resolvePageAliases,
  resolveRender,
  resolveRouteRules,
  type RenderMode,
  type RenderTarget,
} from "./nitro/resolve";
import { sitemapOptions } from "./nitro/sitemap";

const { resolve } = createResolver(import.meta.url);

// Render mode/target come from [render] in docyard.toml, mirroring
// DOCYARD_SEARCH_BACKEND. Unset, the build is purely static.
const renderMode = (
  ["static", "hybrid", "ssr"].includes(process.env.DOCYARD_RENDER_MODE ?? "")
    ? process.env.DOCYARD_RENDER_MODE
    : "static"
) as RenderMode;
const renderTarget = (
  ["node", "cloudflare-pages", "cloudflare-workers"].includes(
    process.env.DOCYARD_RENDER_TARGET ?? "",
  )
    ? process.env.DOCYARD_RENDER_TARGET
    : "node"
) as RenderTarget;
const render = resolveRender(renderMode, renderTarget);

function parseJsonEnv<T>(value: string | undefined, fallback: T): T {
  if (!value) return fallback;
  try {
    return JSON.parse(value) as T;
  } catch {
    return fallback;
  }
}
const _parsedPrerender = parseJsonEnv<unknown>(
  process.env.DOCYARD_RENDER_PRERENDER,
  [],
);
const extraPrerender = Array.isArray(_parsedPrerender)
  ? (_parsedPrerender as string[])
  : [];

const _parsedRouteRules = parseJsonEnv<unknown>(
  process.env.DOCYARD_RENDER_ROUTE_RULES,
  {},
);
const extraRouteRules =
  _parsedRouteRules !== null &&
  typeof _parsedRouteRules === "object" &&
  !Array.isArray(_parsedRouteRules)
    ? (_parsedRouteRules as Record<string, Record<string, unknown>>)
    : {};

// Set through [env] in docyard.toml (typography is otherwise chosen by the
// DESIGN.md): bare family names for headings/body text, registered below with
// `provider: "none"` so @nuxt/fonts never attempts to resolve them over the
// network during a sandboxed build; main.css's --font-display/--font-sans
// vars are what actually apply the family, via the site's own CSS.
const themeFonts = parseJsonEnv<{ display?: string; sans?: string }>(
  process.env.DOCYARD_THEME_FONTS,
  {},
);
// Replaces the default Google Fonts link below when the theme fonts are
// served from elsewhere (e.g. a custom Google Fonts css2 URL).
const fontsLinkHref =
  process.env.DOCYARD_THEME_FONTS_LINK ??
  "https://fonts.googleapis.com/css2?family=Source+Serif+4:ital,opsz,wght@0,8..60,200..900;1,8..60,200..900&family=DM+Sans:ital,opsz,wght@0,9..40,100..1000;1,9..40,100..1000&family=JetBrains+Mono:ital,wght@0,400;0,500;0,700;1,400&display=swap";

// Syntax highlighting palette. Unset keeps the fixed GitHub light/dark themes.
// "variables" switches to a theme whose token colors are CSS custom properties
// (--shiki-token-*, defaults in main.css), so a design preset can recolor code
// by token kind at runtime. Every theme key a lower layer could merge in
// (light/default/dark) gets the same theme, so no fixed-color theme remains.
// Changing it requires a rebuild and a fresh content cache.
type HighlightThemeRef = string | typeof variablesHighlightTheme.default;
const syntaxHighlightTheme: {
  default: HighlightThemeRef;
  [mode: string]: HighlightThemeRef;
} =
  process.env.DOCYARD_SYNTAX === "variables"
    ? {
        ...variablesHighlightTheme,
      }
    : { default: "github-light", dark: "github-dark" };

// The file names the build can write (FileNames in app/utils/apiRoute.ts):
// the docyard command passes "windows" on Windows. The app and the server
// bundle read it as a constant compiled in; code that runs at build time,
// such as the planned prerender routes, reads the variable itself.
const fileNames =
  process.env.DOCYARD_FILE_NAMES === "windows" ? "windows" : "posix";
const fileNamesDefine = {
  __DOCYARD_FILE_NAMES__: JSON.stringify(fileNames),
};

// `docyard design preview` builds its specimens with every page unlisted.
const unlisted = process.env.DOCYARD_UNLISTED === "1";

// Content runtime: "build" (default) keeps the shipped SQLite dump path
// exactly as today. "d1" binds @nuxt/content to a Cloudflare D1 database
// at the edge (Cloudflare targets only; docyard.toml validation enforces this).
const contentRuntime = process.env.DOCYARD_CONTENT_RUNTIME ?? "build";
const d1BindingName = process.env.DOCYARD_D1_BINDING ?? "DB";

// isCfTarget is false in static mode even when renderTarget is a CF target:
// static mode uses the Nitro "static" preset (nuxt generate), not a CF preset,
// so no CF bundling step occurs and native addons (better-sqlite3) must remain
// intact for @nuxt/content's SQLite driver to work during local prerendering.
const isCfTarget =
  renderMode !== "static" &&
  (renderTarget === "cloudflare-pages" ||
    renderTarget === "cloudflare-workers");

// Dev-only modules are listed only when resolvable from the theme itself —
// when the theme is consumed from the Nix store (no node_modules), they are
// skipped instead of breaking the consumer app.
const require = createRequire(import.meta.url);
function optionalModule(name: string): string[] {
  try {
    require.resolve(name);
    return [name];
  } catch {
    return [];
  }
}

export default defineNuxtConfig({
  future: { compatibilityVersion: 4 },
  compatibilityDate: "2025-01-01",

  srcDir: "app/",

  // The base stylesheet is registered with an absolute path so it also
  // resolves when the theme is consumed from the Nix store; katex is a bare
  // specifier resolved from the consuming app's dependencies.
  css: [resolve("./app/assets/css/main.css"), "katex/dist/katex.min.css"],

  // Fonts are loaded with a plain <link> to Google Fonts rather than via
  // @nuxt/fonts. This is deliberate:
  //   1. It delivers Source Serif 4 and DM Sans as true *variable* fonts with
  //      their full axis ranges (opsz/wght for both), which the design system
  //      drives via `font-variation-settings`. @nuxt/fonts downloads static
  //      weight instances by default, on which those axes silently no-op.
  //   2. It defers all font fetching to the browser at runtime, so a sandboxed
  //      build (no network) never needs to download fonts at build time.
  // app.head merges across layers, so every consumer site inherits these links.
  app: {
    head: {
      link: [
        { rel: "preconnect", href: "https://fonts.googleapis.com" },
        {
          rel: "preconnect",
          href: "https://fonts.gstatic.com",
          crossorigin: "anonymous",
        },
        {
          rel: "stylesheet",
          href: fontsLinkHref,
        },
      ],
      // A `docyard design preview` build: every page asks search engines not to
      // list it. Other sites unlist a page with `unlisted: true` in its front
      // matter.
      meta: unlisted ? [{ name: "robots", content: "noindex" }] : [],
    },
  },

  // @nuxt/ui pulls in @nuxt/fonts transitively, which would otherwise
  // auto-resolve the font families referenced in our CSS and self-host
  // *static* weight instances. Those duplicate the variable fonts loaded via
  // the <link> above and compete with them as @font-face candidates; if a
  // static instance wins, the opsz axes we drive through
  // font-variation-settings silently stop working. It also fetches fonts at
  // build time, a redundant download that would hard-fail any offline/sandboxed
  // build. `provider: "none"` tells @nuxt/fonts these families are supplied
  // externally (by the <link>) and must not be resolved or downloaded.
  fonts: {
    families: [
      // Source Serif 4 is a variable serif; @nuxt/fonts would download static
      // weight instances that compete with the variable font from the <link>
      // above and break font-variation-settings. Keep it external-only.
      { name: "Source Serif 4", provider: "none" },
      // DM Sans is a variable sans-serif; same reasoning as Source Serif 4 above.
      { name: "DM Sans", provider: "none" },
      // JetBrains Mono does not use variable axes, so a static instance from
      // @nuxt/fonts is fine alongside the <link>. It also lets nuxt-og-image
      // supply real font data to Satori for OG image generation (Satori cannot
      // fetch fonts from the browser's Google Fonts link at render time).
      // Not overridable via site.theme: overriding it would silently break
      // OG-image text rendering.
      { name: "JetBrains Mono", weights: [400, 700] },
      // DOCYARD_THEME_FONTS display/sans families: registered as
      // external-only for the same reason as Source Serif 4/DM Sans above —
      // the consumer's fontsLink is responsible for actually serving them.
      ...(themeFonts.display
        ? [{ name: themeFonts.display, provider: "none" as const }]
        : []),
      ...(themeFonts.sans
        ? [{ name: themeFonts.sans, provider: "none" as const }]
        : []),
    ],
  },

  // "primary" is auto-prepended by @nuxt/ui; the rest must be listed in
  // full or the omitted ones silently stop compiling — DocyardCallout and
  // BenchSummary/AppPagefindSearchButton/BenchMachinePicker rely on
  // info/success/warning/error already having compiled component variants.
  // tertiary/quaternary are Docyard's own (see main.css and app.config.ts);
  // secondary is otherwise a Nuxt UI default (Tailwind blue) that Docyard
  // remaps to its own ramp in app.config.ts.
  ui: {
    theme: {
      colors: [
        "secondary",
        "success",
        "info",
        "warning",
        "error",
        "tertiary",
        "quaternary",
      ],
    },
  },

  // nuxt-og-image is always loaded so its auto-imported composables (e.g.
  // defineOgImage) are available in layouts and pages — omitting the module
  // entirely while pages still reference those composables causes a
  // ReferenceError at prerender time. Whether pages name images, whether the
  // server renders the images of pages it renders on request, and with which
  // renderer builds, depends on the render mode and target and, on
  // Cloudflare, on render.og_images (DOCYARD_OG_IMAGES; see resolveOgImage).
  ogImage: resolveOgImage(
    renderMode,
    renderTarget,
    process.env.DOCYARD_OG_IMAGES === "1",
  ),

  // The command sets DOCYARD_SITEMAP for a listed site that has site.url.
  sitemap: sitemapOptions(process.env),

  modules: [
    // Registers prerender routes and the manifest for API pages.
    resolve("./modules/module.ts"),
    // Absolute path so the module resolves relative to this theme layer, not
    // the consuming app's rootDir (a bare "./modules/qmd" resolves against the
    // consumer and fails to load).
    resolve("./modules/qmd"),
    // Converts Jupyter notebooks (.ipynb) into Markdown before the remark
    // pipeline runs (see modules/ipynb.ts).
    resolve("./modules/ipynb"),
    // Processes .markdoc / .mdoc files through Markdoc's parse→transform
    // pipeline, serializing the result back to Markdown+MDC before @nuxt/content
    // parses it (see modules/markdoc.ts). No-ops if @markdoc/markdoc is absent.
    resolve("./modules/markdoc"),
    // Puts the base path before links that open in a new tab
    // (see modules/links.ts).
    resolve("./modules/links"),
    // Builds the static Pagefind index after prerender when the Pagefind search
    // backend is selected (gated on DOCYARD_SEARCH_BACKEND inside the module).
    resolve("./modules/pagefind"),
    // Serves each page as Markdown at its address plus ".md"
    // (see modules/markdown.ts).
    resolve("./modules/markdown"),
    // Gives directory index addresses of the sitemap their trailing slash and
    // writes a robots.txt that names the sitemap (see modules/sitemap.ts).
    resolve("./modules/sitemap"),
    // Renders social cards one at a time while prerendering, and fails a
    // build in which a page names a card that was not written (see
    // modules/social-cards.ts).
    resolve("./modules/social-cards"),
    // Lets a server answer a request for a prerendered page from its file
    // (see modules/page-aliases.ts).
    [
      resolve("./modules/page-aliases"),
      { aliases: resolvePageAliases(renderMode, renderTarget) ?? false },
    ],
    // Prerenders every content page, linked or not, where no server can
    // render one on request: a static build, and a hybrid one on Cloudflare
    // without D1 (see resolveContentPrerender).
    [
      resolve("./modules/prerender-content"),
      {
        enabled: resolveContentPrerender(
          renderMode,
          renderTarget,
          contentRuntime,
        ),
      },
    ],
    // Loads sharp on the main thread in dev so reloaded Nitro workers can use it.
    resolve("./modules/preload-sharp"),
    // Exposes DOCYARD_VERSIONS to runtime app config for version picker/banner.
    resolve("./modules/versions"),
    // Resolves/parses DESIGN.md tokens and generates CSS custom properties.
    resolve("./modules/design-md"),
    // Listed before Nuxt Content, whose pages it reads as a sitemap source.
    "@nuxtjs/sitemap",
    "@nuxt/content",
    ...optionalModule("@nuxt/eslint"),
    "@nuxt/icon",
    "@nuxt/image",
    "@nuxt/ui",
    // Always loaded; see ogImage above.
    "nuxt-og-image",
  ],

  content: {
    build: {
      markdown: {
        highlight: {
          theme: syntaxHighlightTheme,
          // Grammars Shiki loads for fenced code blocks. A fence whose
          // language is absent here renders as plain, uncolored text. Each
          // entry must be a real `@shikijs/langs/<name>` grammar; an unknown
          // name fails the build. `cuda`/`cu` have no Shiki grammar, so they
          // are aliased to `cpp` at parse time (see modules/qmd.ts).
          langs: [
            // Systems / ML — the primary audience documents these
            "python",
            "cpp",
            "c",
            "rust",
            "go",
            // Shell / ops
            "bash",
            "shell",
            "powershell",
            "dockerfile",
            "make",
            // Config / data
            "toml",
            "yaml",
            "json",
            "jsonc",
            "json5",
            "ini",
            "sql",
            "diff",
            "nix",
            // Web / authoring
            "ts",
            "tsx",
            "jsx",
            "javascript",
            "http",
            "vue",
            "html",
            "css",
            "markdown",
            "r",
          ],
        },
        toc: { depth: 3, searchDepth: 3 },
        remarkPlugins: {
          // The theme's own transforms are registered with BOTH `instance` and
          // `src`, because two different consumers read them:
          //   * @nuxt/content's build-time parser runs the live `instance`
          //     function to transform Markdown into the content DB.
          //   * @nuxtjs/mdc serializes the config into .nuxt/mdc-imports.mjs as
          //     `import … from '<src || name>'` (it ignores `instance` for the
          //     generated import) and bundles that into the client/SSR runtime.
          // An `instance`-only entry makes mdc fall back to importing the bare
          // key (e.g. 'docyard-cite'), which does not resolve in the browser; a
          // `src`-only entry leaves the content parser unable to load the
          // plugin. `src` is an absolute path into the theme, so it resolves
          // from the Nix store too (these are the theme's own files).
          "docyard-cite": {
            instance: remarkCite,
            src: resolve("./remark/cite"),
          },
          "docyard-crossref": {
            instance: remarkCrossref,
            src: resolve("./remark/crossref"),
          },
          // remark-math / rehype-katex are registered by name and resolved
          // from the consuming app (they are dependencies of the site app) —
          // a direct import here would not resolve when the theme is loaded
          // from the Nix store, which has no node_modules.
          "remark-math": {},
        },
        rehypePlugins: {
          "docyard-crossref-floats": {
            instance: rehypeCrossrefFloats,
            src: resolve("./remark/crossref-floats"),
          },
          "rehype-katex": {},
        },
      },
    },
    experimental: { sqliteConnector: "native" },
    ...(contentRuntime === "d1"
      ? { database: { type: "d1" as const, bindingName: d1BindingName } }
      : {}),
  },

  icon: { serverBundle: "local" },

  // Sites prerender to a fully static export (GitHub Pages, no server), so
  // NuxtImg/UColorModeImage must not route through the IPX runtime provider —
  // that endpoint only exists behind a live Nitro server and 404s once
  // deployed. "none" serves the source file as-is.
  image: { provider: "none" },

  nitro: {
    preset: render.preset,
    replace: fileNamesDefine,
    prerender: {
      crawlLinks: render.prerenderCrawl,
      // blog/rss.xml is forced into the prerender set so it remains a static
      // artifact in every render mode. Under the default static preset the
      // Nitro crawler never discovers it, because nothing links to the feed
      // with an <a href>, and static mode otherwise emits only what is
      // crawled or explicitly listed here. Forcing it is safe even for sites
      // with no blog content: the route just renders an empty feed, and
      // failOnError below keeps the build resilient either way.
      routes: [...render.prerenderRoutes, "/blog/rss.xml", ...extraPrerender],
      // The crawler follows links on the pages it renders, and requests an
      // API page whose name needs an escaped reserved character with that
      // escape escaped again, so it can never be found. apiPageRoutes lists
      // such a page in a spelling the prerenderer can request, when it has
      // one (see prerenderRoute).
      ignore: [PRERENDER_UNSAFE],
      autoSubfolderIndex: false,
      failOnError: false,
    },
  },

  // Top-level so Nuxt ecosystem modules (sitemap, robots, SEO) can inspect
  // these rules during their build hooks, not just Nitro itself.
  routeRules: resolveRouteRules(renderMode, extraRouteRules),

  ssr: render.ssr,

  typescript: { strict: true, typeCheck: false },

  experimental: { asyncContext: true },

  vite: {
    define: fileNamesDefine,
    optimizeDeps: {
      // @vue/devtools-*: suggested by Nuxt at startup.
      // dayjs: CJS-only (no exports field); imported by mermaid's Gantt chunk.
      // mermaid: lazy-loaded (.client.vue) so Vite's initial scan misses its
      //   transitive dayjs import; explicit inclusion forces pre-bundling.
      // remark-math, rehype-katex: loaded on the first API page, which parses
      //   its Markdown in the browser; found at runtime they reload the page.
      include: [
        "@vue/devtools-core",
        "@vue/devtools-kit",
        "dayjs",
        "mermaid",
        "remark-math",
        "rehype-katex",
      ],
    },
  },

  // For Cloudflare targets (noExternals: true), the CF bundler cannot inline
  // native .node add-ons. Stub them so the server bundle step succeeds without
  // altering prerender behavior (prerender runs on node before the CF bundle).
  //
  // Social images, when render.og_images turns them on, render with resvg's
  // WebAssembly build on these targets (see resolveOgImage), so stubbing the
  // native add-on of resvg-js breaks nothing.
  //
  // The stub covers better-sqlite3 (the @nuxt/content default SQLite
  // driver). This is acceptable because without render.content_runtime = "d1"
  // a hybrid build prerenders every content page (see
  // resolveContentPrerender), and runtime content queries on Cloudflare use
  // D1 (the supported edge path), not the native SQLite driver.
  hooks: isCfTarget
    ? {
        "nitro:config"(nitroConfig) {
          nitroConfig.rollupConfig ??= {};
          nitroConfig.rollupConfig.plugins ??= [];
          (nitroConfig.rollupConfig.plugins as unknown[]).push({
            name: "stub-native-addons",
            resolveId(id: string) {
              if (id.startsWith("\0stub-native-addon:")) return id;
              const cleanId = id.split("?")[0]?.split("#")[0] ?? "";
              if (cleanId.endsWith(".node")) {
                return {
                  id: "\0stub-native-addon:" + cleanId,
                  external: false,
                };
              }
              return null;
            },
            load(id: string) {
              const cleanId = id.split("?")[0]?.split("#")[0] ?? "";
              if (
                id.startsWith("\0stub-native-addon:") ||
                cleanId.endsWith(".node")
              ) {
                return "export default {};";
              }
              return null;
            },
          });
        },
      }
    : {},
});
