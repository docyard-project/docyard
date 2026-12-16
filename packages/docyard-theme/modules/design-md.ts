import { defineNuxtModule, addTemplate, createResolver } from "@nuxt/kit";
import { createHash } from "node:crypto";
import { existsSync, readFileSync, realpathSync } from "node:fs";
import { dirname, join } from "node:path";
import { createRequire } from "node:module";
import {
  designLayoutToAppConfig,
  insertLayoutAppConfig,
  type DesignLayout,
} from "./runtime/utils/design-layout";
import {
  generateCss,
  parseFrontmatter,
  readDesignFile,
  readSiteCss,
  resolveExtends,
  validateTokens,
} from "./runtime/utils/design-tokens";
import { variablesHighlightTheme } from "./runtime/utils/syntax-theme";

// Compares files by their resolved location, since a theme installed through
// symlinks is reachable under more than one path.
function realpathOrSelf(path: string): string {
  try {
    return realpathSync(path);
  } catch {
    return path;
  }
}

// The preset a site gets when it chooses no design of its own.
export const DEFAULT_PRESET = "pontoon";

export default defineNuxtModule({
  meta: {
    name: "docyard-theme-design-md",
    configKey: "designMd",
  },
  setup(options, nuxt) {
    const resolver = createResolver(import.meta.url);
    const defaultDesignPath = resolver.resolve("../DESIGN.md");
    // Built-in presets ship inside the theme package; DOCYARD_DESIGNS_PATH
    // points a build at another set.
    const designsDir =
      process.env.DOCYARD_DESIGNS_PATH || resolver.resolve("../designs");

    const require = createRequire(nuxt.options.rootDir + "/");
    const { parse } = require("yaml");
    const { defu } = require("defu");

    // Check default file exists before reading it
    if (!existsSync(defaultDesignPath)) {
      throw new Error(
        `[docyard:theme] Default DESIGN.md template not found at: ${defaultDesignPath}`,
      );
    }

    // Read and parse default tokens
    const defaultYaml = readFileSync(defaultDesignPath, "utf-8");
    const defaultFrontmatter = parseFrontmatter(defaultYaml, parse);

    let userFrontmatter: Record<string, unknown> = {};
    // Any DESIGN.md (a shipped preset, a repo-root auto-discovered file, or
    // an explicit path override) picks up a sibling extra.css if one exists.
    // Resolved here but injected further down, after the generated
    // token-overrides stylesheet, so extra.css's own unscoped
    // `:root { --ui-bg: ... }`-style rules can win the cascade over the token
    // defaults instead of being overwritten by them.
    let extraCss: string | null = null;
    // Every file the design is read from, for the development server to watch.
    const designFiles: string[] = [];
    const mode = process.env.DOCYARD_THEME_MODE || "auto";

    if (mode === "disabled") {
      // Apply only defaults
    } else if (mode === "json") {
      try {
        userFrontmatter = JSON.parse(
          process.env.DOCYARD_THEME_JSON_OVERRIDE || "{}",
        ) as Record<string, unknown>;
      } catch (err) {
        throw new Error(
          `[docyard:theme] Failed to parse JSON overrides: ${err}`,
          { cause: err },
        );
      }
    } else {
      let path = "";
      if (mode === "path") {
        path = process.env.DOCYARD_THEME_PATH_OVERRIDE || "";
        if (!path) {
          throw new Error(
            "[docyard:theme] DOCYARD_THEME_MODE is 'path' but DOCYARD_THEME_PATH_OVERRIDE is not set.",
          );
        }
        if (!existsSync(path)) {
          throw new Error(
            `[docyard:theme] DESIGN.md not found at path: ${path}`,
          );
        }
      } else if (mode === "auto") {
        const repoRoot = nuxt.options.rootDir;
        const candidate = join(repoRoot, "DESIGN.md");
        if (existsSync(candidate)) {
          path = candidate;
        } else {
          // A site that picks no design gets the default preset.
          userFrontmatter = { extends: DEFAULT_PRESET };
        }
      }

      if (path) {
        const design = readDesignFile(path, parse);
        userFrontmatter = design.tokens;
        extraCss = design.extraCss;
        designFiles.push(...design.files);
      }
    }

    // `extends: <preset>` (DESIGN.md frontmatter or the Nix attrset form)
    // layers the site's tokens over a built-in preset's, which in turn sit
    // over the theme defaults; the preset's extra.css loads before the
    // site's own.
    const resolved = resolveExtends(userFrontmatter, designsDir, parse);
    designFiles.push(...resolved.files);

    // The design reaches the app config, the content module's highlight
    // option, and hashed stylesheet links, all fixed when modules run, so an
    // edit restarts the development server, which runs this module again.
    // Nuxt watches an absolute path outside the source directory as well.
    if (nuxt.options.dev) {
      nuxt.options.watch.push(...designFiles);
    }
    const merged = defu(
      resolved.tokens,
      resolved.parent,
      defaultFrontmatter,
    ) as Record<string, unknown>;

    // Validate token values
    validateTokens(merged);
    const layout = (merged.layout ?? undefined) as DesignLayout | undefined;

    // `layout.syntax: variables` switches code highlighting to the CSS
    // variable theme. This module runs before @nuxt/content (see the module
    // order in nuxt.config.ts), so the highlight option is still unread here.
    // An explicit DOCYARD_SYNTAX in the environment takes precedence.
    if (layout?.syntax === "variables" && !process.env.DOCYARD_SYNTAX) {
      process.env.DOCYARD_SYNTAX = "variables";
      const options = nuxt.options as unknown as {
        content?: {
          build?: { markdown?: { highlight?: Record<string, unknown> } };
        };
      };
      const highlight = ((((options.content ??= {}).build ??= {}).markdown ??=
        {}).highlight ??= {});
      highlight.theme = { ...variablesHighlightTheme };
    }

    // The `layout:` block becomes an app config file that ranks between the
    // site's own app.config (which wins) and the theme's defaults.
    const layoutAppConfig = designLayoutToAppConfig(layout);
    if (Object.keys(layoutAppConfig).length) {
      // Plain JavaScript, since production builds keep the build directory
      // under node_modules/.cache, where Nitro does not transpile
      // TypeScript. The declaration file beside it gives the values their
      // literal types, so the merged app config type keeps the option unions
      // (e.g. "left" | "right") instead of widening to string.
      const layoutJson = JSON.stringify(layoutAppConfig, null, 2);
      const layoutTemplate = addTemplate({
        filename: "docyard-design-layout.app.config.mjs",
        getContents: () => `export default ${layoutJson};\n`,
        write: true,
      });
      addTemplate({
        filename: "docyard-design-layout.app.config.d.mts",
        getContents: () =>
          `declare const config: ${layoutJson};\nexport default config;\n`,
        write: true,
      });
      const themeAppConfig = realpathOrSelf(
        resolver.resolve("../app/app.config.ts"),
      );
      const isThemeConfig = (path: string) =>
        realpathOrSelf(path) === themeAppConfig;
      nuxt.hook("app:resolve", (app) => {
        app.configs = insertLayoutAppConfig(
          app.configs,
          isThemeConfig,
          layoutTemplate.dst,
        );
      });
    }

    // Generate CSS
    const css = generateCss(merged);

    // Write CSS template
    const template = addTemplate({
      filename: "theme-overrides.css",
      getContents: () => css,
      write: true,
    });

    // Injects into CSS arrays
    nuxt.options.css.push(template.dst);

    // A preset's extra.css and the site's own extra.css (if any; see the
    // resolution comment above), in that order so the site's can override
    // the preset's, form one stylesheet served as a static file.
    //
    // It is linked twice with the same URL. The link in the head blocks
    // rendering like any stylesheet, so a page never shows without it. The
    // identical link at the end of the body comes after every component
    // stylesheet, including those added to the head when a route's chunk
    // loads, so the preset wins ties with the theme's own component styles.
    // Bundled through nuxt.options.css it would sit in the entry stylesheet,
    // before the component styles, and lose every tie on a production site.
    // The second link is served from the browser cache.
    // The project's own stylesheets (`site.css`) come last.
    const siteCss = readSiteCss(process.env.DOCYARD_SITE_CSS);
    if (nuxt.options.dev) nuxt.options.watch.push(...siteCss.files);
    const designCss = [resolved.parentExtraCss, extraCss, siteCss.css]
      .filter((css): css is string => css !== null)
      .join("\n");
    if (designCss) {
      const hash = createHash("sha256")
        .update(designCss)
        .digest("hex")
        .slice(0, 12);
      const fileName = `design.${hash}.css`;
      // Written as a template, since the build directory is emptied after
      // modules run and before templates are written.
      const designTemplate = addTemplate({
        filename: `docyard-design/${fileName}`,
        getContents: () => designCss,
        write: true,
      });
      const assetDir = dirname(designTemplate.dst);
      nuxt.options.nitro.publicAssets ??= [];
      nuxt.options.nitro.publicAssets.push({
        dir: assetDir,
        baseURL: "/_docyard",
        maxAge: 60 * 60 * 24 * 365,
      });
      const baseURL = nuxt.options.app.baseURL || "/";
      const href = `${
        baseURL.endsWith("/") ? baseURL : `${baseURL}/`
      }_docyard/${fileName}`;
      nuxt.options.app.head.link ??= [];
      nuxt.options.app.head.link.push(
        { key: "docyard-design", rel: "stylesheet", href },
        {
          key: "docyard-design-last",
          rel: "stylesheet",
          href,
          tagPosition: "bodyClose",
        },
      );
    }

    // Injects fonts link
    const typography = (merged.typography || {}) as Record<string, unknown>;
    if (typeof typography.link === "string" && typography.link) {
      nuxt.options.app.head.link ??= [];
      nuxt.options.app.head.link.push({
        rel: "stylesheet",
        href: typography.link,
      });
    }
  },
});
