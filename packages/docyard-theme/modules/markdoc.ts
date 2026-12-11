import { createRequire } from "node:module";
import { dirname, join, resolve as resolvePath } from "node:path";
import { pathToFileURL } from "node:url";
import { defineNuxtModule } from "@nuxt/kit";
import type { FileBeforeParseHook } from "@nuxt/content";
import type {
  MarkdocRenderableTreeNode,
  MarkdocUserConfig,
} from "../remark/markdoc/index";
import {
  isMarkdocFile,
  normalizeMarkdocFile,
  extractFrontmatter,
  mergeMarkdocConfig,
  toMdcAst,
  stringifyMdcAst,
} from "../remark/markdoc/index";
import { firstVersionSlug } from "../app/utils/versionRoutes";

interface MarkdocAPI {
  parse: (source: string) => unknown;
  validate: (
    ast: unknown,
    config: unknown,
  ) => Array<{ error: { message: string; id: string }; lines: number[] }>;
  transform: (ast: unknown, config: unknown) => MarkdocRenderableTreeNode;
}

interface JitiModule {
  createJiti: (root: string) => {
    import: (id: string, opts: { default: true }) => Promise<unknown>;
  };
}

type MdcStringifier = (
  value: unknown,
  data?: Record<string, unknown>,
) => Promise<string>;

interface MdcRuntimeModule {
  createMarkdownStringifier: (opts?: unknown) => MdcStringifier;
}

/**
 * Enables .markdoc, .mdoc, and .markdoc.md as content formats.
 *
 * Runs Markdoc's parse→validate→transform pipeline in content:file:beforeParse,
 * converts the result to an @nuxtjs/mdc AST and stringifies it back to
 * Markdown+MDC, then lets @nuxt/content's normal remark/rehype pipeline run
 * (cite, crossref, TOC, search all work unchanged).
 *
 * @markdoc/markdoc and @nuxtjs/mdc are loaded from the consumer's node_modules
 * at runtime so they do not need to be bundled with the theme (Nix store safe).
 */
export default defineNuxtModule({
  meta: { name: "docyard-markdoc" },
  async setup(_options, nuxt) {
    // Load @markdoc/markdoc from the consumer's node_modules.
    const req = createRequire(nuxt.options.rootDir + "/package.json");
    let Markdoc: MarkdocAPI;
    try {
      Markdoc = req("@markdoc/markdoc") as MarkdocAPI;
    } catch {
      console.warn(
        "[docyard-markdoc] @markdoc/markdoc not found in consumer node_modules — " +
          ".markdoc / .mdoc files will not be processed. " +
          "Add @markdoc/markdoc to your site's dependencies.",
      );
      return;
    }

    // Load @nuxtjs/mdc's stringifier from the consumer's node_modules — it's
    // already a transitive dependency via @nuxt/content, which every consumer
    // site already depends on directly. Its "./runtime" subpath only exposes
    // an ESM "import" condition (no "require"), so `req(...)` can't load it
    // directly — resolve the package's root via the bare specifier (which
    // does have a plain entry) instead, then dynamically `import()` the
    // absolute file path, bypassing the exports map entirely.
    let stringifyMdc: MdcStringifier;
    try {
      const mdcEntry = req.resolve("@nuxtjs/mdc");
      const mdcRoot = resolvePath(dirname(mdcEntry), "..");
      const runtimePath = join(mdcRoot, "dist", "runtime", "index.js");
      const { createMarkdownStringifier } = (await import(
        pathToFileURL(runtimePath).href
      )) as MdcRuntimeModule;
      stringifyMdc = createMarkdownStringifier();
    } catch {
      console.warn(
        "[docyard-markdoc] @nuxtjs/mdc not found in consumer node_modules — " +
          ".markdoc / .mdoc files will not be processed. " +
          "Add @nuxt/content to your site's dependencies.",
      );
      return;
    }

    // Load optional user markdoc.config.{ts,js,mjs} from rootDir.
    let userConfig: Partial<MarkdocUserConfig> = {};
    try {
      // jiti is a transitive dep of @nuxt/kit. Resolve it via the same `req`
      // (consumer node_modules, Nix store safe) used for @markdoc/markdoc above —
      // a bare `import("jiti")` would resolve against the theme's own location,
      // which has no node_modules when loaded from the Nix store.
      const { createJiti } = req("jiti") as JitiModule;
      const jiti = createJiti(nuxt.options.rootDir);
      const mod = await jiti
        .import("./markdoc.config", { default: true })
        .catch((err: unknown) => {
          // MODULE_NOT_FOUND just means no markdoc.config.ts exists — normal
          // and silent. Anything else (a syntax error, a throw at module
          // load time) is a real misconfiguration the user should hear about.
          if ((err as { code?: string })?.code !== "MODULE_NOT_FOUND") {
            console.warn(
              `[docyard-markdoc] failed to load markdoc.config.ts — using built-in tags/variables only: ${String(err)}`,
            );
          }
          return null;
        });
      if (mod && typeof mod === "object") {
        userConfig = mod as Partial<MarkdocUserConfig>;
      }
    } catch {
      // jiti itself not resolvable — proceed with defaults.
    }

    const config = mergeMarkdocConfig(userConfig);

    // The $docyard.version variable: the first version slot's name.
    const docyardVersion = firstVersionSlug(process.env.DOCYARD_VERSIONS);

    nuxt.hook("content:file:beforeParse", async (ctx: FileBeforeParseHook) => {
      if (!isMarkdocFile(ctx.file.path)) return;
      normalizeMarkdocFile(ctx.file);
      if (typeof ctx.file.body !== "string") return;

      const { body, raw, frontmatter } = extractFrontmatter(ctx.file.body);

      // Markdoc templates reference variables with a `$` prefix
      // (`{% $title %}`), but that prefix is grammar, not part of the name —
      // Markdoc looks the value up in config.variables by the bare key. Strip
      // any stray leading `$` rather than adding one.
      const pageVariables: Record<string, unknown> = {};
      for (const [k, v] of Object.entries(frontmatter)) {
        pageVariables[k.replace(/^\$/, "")] = v;
      }

      const ast = Markdoc.parse(body);

      const errors = Markdoc.validate(ast, config);
      for (const { error, lines } of errors) {
        if (error.id === "variable-undefined") continue; // noisy for page-level vars
        console.warn(
          `[docyard-markdoc] ${ctx.file.path ?? ""}:${lines[0] ?? 0}: ${error.message}`,
        );
      }

      const renderable = Markdoc.transform(ast, {
        ...config,
        variables: {
          ...(config.variables ?? {}),
          ...pageVariables,
          docyard: { version: docyardVersion },
        },
      });

      // Prepend the original frontmatter block verbatim so @nuxt/content
      // extracts title, description, etc. normally.
      const mdcAst = toMdcAst(renderable);
      ctx.file.body =
        (raw ? raw + "\n" : "") +
        (await stringifyMdcAst(mdcAst, (tree) => stringifyMdc(tree)));
    });
  },
});
