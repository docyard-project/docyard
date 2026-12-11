import { defineNuxtModule } from "@nuxt/kit";
import type { FileBeforeParseHook, FileAfterParseHook } from "@nuxt/content";
import { normalizeQmdFile, stripQuartoMeta } from "../remark/qmd";
import { transformCallouts } from "../remark/callout";
import { transformTables } from "../remark/table";
import { transformEquations } from "../remark/equation";
import { aliasFenceLanguages } from "../remark/fences";
import { isMarkdocFile } from "../remark/markdoc/index";

/**
 * Make Quarto-flavored content behave in Nuxt Content:
 *  - `beforeParse` rewrites `.qmd`→`.md` so the file flows through the standard
 *    Markdown parser and remark pipeline (and passes the collection's
 *    `extension` enum gate), then converts Quarto callout fenced divs into MDC
 *    block components (applies to all content, `.md` and `.qmd`).
 *  - `afterParse` strips Quarto-only frontmatter (`format`, `execute`), scoped
 *    to `.qmd` sources so ordinary Markdown pages are never touched.
 *
 * Implemented as a module (not a layer `hooks` entry) so it reliably fires when
 * the theme is consumed as a Nuxt layer.
 */
export default defineNuxtModule({
  meta: { name: "docyard-qmd" },
  setup(_options, nuxt) {
    nuxt.hook("content:file:beforeParse", (ctx: FileBeforeParseHook) => {
      // Markdoc files get their own callout/table/equation typed tags,
      // evaluated by modules/markdoc.ts. Running these Quarto-syntax regex
      // transforms on unparsed Markdoc template source would rewrite `{% %}`
      // tags and similar-looking text before Markdoc.parse ever sees it.
      if (isMarkdocFile(ctx.file.path)) return;
      normalizeQmdFile(ctx.file);
      if (typeof ctx.file.body === "string") {
        ctx.file.body = transformEquations(
          transformTables(
            transformCallouts(aliasFenceLanguages(ctx.file.body)),
          ),
        );
      }
    });
    nuxt.hook("content:file:afterParse", (ctx: FileAfterParseHook) => {
      // `normalizeQmdFile` rewrites the file's `id`/`extension` but leaves
      // `path` untouched, so a `.qmd` source still has a `.qmd` path here.
      // Scope the strip to those files so a non-Quarto `.md` page that happens
      // to use a `format:`/`execute:` frontmatter key keeps it.
      if (ctx.file.path?.endsWith(".qmd")) stripQuartoMeta(ctx.content);
    });
  },
});
