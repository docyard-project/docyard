import { defineNuxtModule } from "@nuxt/kit";
import type { FileBeforeParseHook, FileAfterParseHook } from "@nuxt/content";
import { createHash } from "node:crypto";
import {
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  writeFileSync,
} from "node:fs";
import { join, resolve } from "node:path";
import {
  NotebookMetadataError,
  normalizeIpynbFile,
  notebookToMarkdown,
  stripIpynbMeta,
  type EmitAsset,
} from "../remark/ipynb";
import { transformProse } from "../remark/prose";

/**
 * Render Jupyter notebooks (`.ipynb`) as content:
 *  - `beforeParse` rewrites `.ipynb`→`.md`, converts the notebook JSON into
 *    Markdown/MDC text, then runs the same Quarto text transforms as `.qmd` so
 *    markdown cells get callouts/tables/equations (and cite/crossref downstream).
 *  - `afterParse` strips notebook-only metadata, scoped to `.ipynb` sources.
 *
 * Image outputs are extracted (base64-decoded) into `<public>/_nb/<hash>.<ext>`
 * and referenced by path. Asset names are content-hashed, so extraction is
 * deterministic and idempotent. Uses Node builtins only — no bare npm import —
 * so the module stays loadable when the theme is consumed from the Nix store.
 */
export default defineNuxtModule({
  meta: { name: "docyard-ipynb" },
  setup(_options, nuxt) {
    // Resolve to an absolute path at setup: `rootDir` may be relative and the
    // prerender worker's cwd differs, so a relative `assetDir` would write to
    // the wrong place (and skip writes when a stale path coincidentally exists).
    const assetDir = resolve(
      nuxt.options.rootDir,
      nuxt.options.dir.public,
      "_nb",
    );

    const emitAsset: EmitAsset = (base64, ext) => {
      const bytes = Buffer.from(base64, "base64");
      const hash = createHash("sha256")
        .update(bytes)
        .digest("hex")
        .slice(0, 16);
      const name = `${hash}.${ext}`;
      const dest = join(assetDir, name);
      if (!existsSync(dest)) {
        mkdirSync(assetDir, { recursive: true });
        writeFileSync(dest, bytes);
      }
      return `/_nb/${name}`;
    };

    // Extract notebook images eagerly into the source `public/` dir at build
    // setup. `nuxt generate` parses content during prerender — *after* public
    // assets are copied to the output — so extracting lazily in `beforeParse`
    // would write the images too late to be copied. Doing it here (before the
    // copy) guarantees they reach the build output; the content hash keeps it
    // consistent with the paths `beforeParse` emits.
    // `resolve` keeps an absolute DOCYARD_CONTENT_DIR as-is, and anchors a
    // relative one (or the default) to rootDir rather than the cwd.
    const contentDir = resolve(
      nuxt.options.rootDir,
      process.env.DOCYARD_CONTENT_DIR || "content",
    );
    if (existsSync(contentDir)) {
      try {
        for (const entry of readdirSync(contentDir, { recursive: true })) {
          const rel = typeof entry === "string" ? entry : entry.toString();
          if (!rel.endsWith(".ipynb")) continue;
          try {
            const nb = JSON.parse(readFileSync(join(contentDir, rel), "utf8"));
            notebookToMarkdown(nb, { emitAsset }); // side effect: writes images
          } catch {
            // Malformed notebook — skip; `beforeParse` surfaces the parse error.
          }
        }
      } catch (err) {
        // `contentDir` is not a readable directory — nothing to pre-extract.
        console.warn(
          "[docyard-ipynb] failed to pre-extract notebook images:",
          err,
        );
      }
    }

    // Notebook metadata that cannot set the page keys fails the build,
    // naming the notebook, as an invalid page key of a Markdown page does
    // (see modules/markdown.ts). Nuxt Content leaves a file whose parse
    // threw out of its cache, so the next build checks it again.
    const invalid = new Set<string>();
    nuxt.hook("build:before", () => {
      if (invalid.size > 0) {
        throw new Error(`[docyard-ipynb] ${[...invalid].join("\n")}`);
      }
    });

    nuxt.hook("content:file:beforeParse", (ctx: FileBeforeParseHook) => {
      if (!ctx.file.path?.endsWith(".ipynb")) return;
      normalizeIpynbFile(ctx.file);
      if (typeof ctx.file.body !== "string") return;
      try {
        const md = notebookToMarkdown(JSON.parse(ctx.file.body), { emitAsset });
        ctx.file.body = transformProse(md);
      } catch (err) {
        if (err instanceof NotebookMetadataError) {
          const line = `${ctx.file.path}: ${err.message}`;
          invalid.add(line);
          throw new Error(line, { cause: err });
        }
        // A malformed `.ipynb` shouldn't crash the build — render the error.
        const message = err instanceof Error ? err.message : String(err);
        console.error(`[docyard-ipynb] failed to parse ${ctx.file.path}:`, err);
        ctx.file.body = `> **Notebook parse error**\n>\n> \`${ctx.file.path}\` could not be parsed: ${message}`;
      }
    });

    nuxt.hook("content:file:afterParse", (ctx: FileAfterParseHook) => {
      // `normalizeIpynbFile` rewrites `id`/`extension` but leaves `path`, so an
      // `.ipynb` source still has a `.ipynb` path here.
      if (!ctx.file.path?.endsWith(".ipynb")) return;
      stripIpynbMeta(ctx.content);
      // Flag the page as notebook-sourced so the renderer can suppress the
      // generated title/description header — a notebook's first cell already
      // carries its own H1 and intro, so the header would duplicate them.
      // Non-schema fields are surfaced on `page.meta` by Nuxt Content.
      const content = ctx.content as {
        meta?: Record<string, unknown>;
        navigation?: Record<string, unknown> | boolean;
      };
      content.meta ??= {};
      content.meta.notebook = true;
      // A notebook sets only the page keys of `notebookFrontMatter`, not
      // navigation.icon the way .md/.qmd pages do -- give it a
      // fitting default here instead of falling through to the generic one.
      // A false navigation.navigation (excluded from the nav tree) is left
      // alone rather than turned back into an object.
      if (content.navigation !== false) {
        content.navigation = {
          ...(typeof content.navigation === "object" ? content.navigation : {}),
          icon:
            (content.navigation as Record<string, unknown> | undefined)?.icon ??
            "i-lucide-notebook",
        };
      }
    });
  },
});
