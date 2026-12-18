import { existsSync } from "node:fs";
import { join, resolve as resolvePath } from "node:path";
import { addServerHandler, createResolver, defineNuxtModule } from "@nuxt/kit";
import { planApis } from "../app/utils/apiFile";
import { llmsApis, llmsFiles, llmsPages } from "../nitro/markdown/llms";
import { markdownSettings } from "../nitro/markdown/settings";
import { readApiDir } from "./lib/apiDir";
import { readContentRows, type ContentRow } from "./lib/contentRows";

// The LLM files and their handlers in runtime/server/markdown.
const LLM_FILES = [
  { name: "llms.txt", handler: "llms-txt" },
  { name: "llms-full.txt", handler: "llms-full-txt" },
];

// Where Nuxt Content keeps its local database unless configured otherwise.
const CONTENT_DATABASE = ".data/content/contents.sqlite";

// Serves each page as Markdown at its address plus ".md" (see
// runtime/server/markdown/middleware.ts), and the site's llms.txt and
// llms-full.txt (see nitro/markdown/llms.ts). The middleware runs in every
// render mode: during prerendering it writes the Markdown files a static
// host serves, and a server answers the pages it did not prerender. The LLM
// files are prerendered in every render mode.
export default defineNuxtModule({
  meta: { name: "docyard-markdown" },
  setup(_options, nuxt) {
    // nuxt-llms read its settings from an `llms` block; the theme writes the
    // files itself.
    if ((nuxt.options as { llms?: unknown }).llms !== undefined) {
      throw new Error(
        "[docyard:theme] the llms option is not used: the theme writes llms.txt from site.title and site.description; remove the llms block from nuxt.config",
      );
    }
    const { resolve } = createResolver(import.meta.url);
    // The settings come from the environment `docyard` sets; runtime code
    // reads them from the public runtime config.
    const settings = markdownSettings(process.env);
    nuxt.options.runtimeConfig.public.docyardMarkdown = settings;
    addServerHandler({
      middleware: true,
      handler: resolve("./runtime/server/markdown/middleware"),
    });

    // The content pages, read once before prerendering starts, after Nuxt
    // Content has written its database.
    let rows: ContentRow[] = [];
    nuxt.hook("build:before", () => {
      const database =
        (
          nuxt.options as {
            content?: { _localDatabase?: { filename?: string } };
          }
        ).content?._localDatabase?.filename ?? CONTENT_DATABASE;
      rows = readContentRows(resolvePath(nuxt.options.rootDir, database));
    });

    // A preview publishes no LLM files.
    if (settings.preview) return;
    // A file the project puts in its public directory is served as it is.
    const publicDir = resolvePath(
      nuxt.options.rootDir,
      nuxt.options.dir.public,
    );
    const files = LLM_FILES.filter(({ name }) => {
      if (!existsSync(join(publicDir, name))) return true;
      console.info(
        `[docyard:theme] ${name} comes from the project's public files, so the build does not write one`,
      );
      return false;
    });
    if (files.length === 0) return;
    for (const { name, handler } of files) {
      addServerHandler({
        route: `/${name}`,
        handler: resolve(`./runtime/server/markdown/${handler}`),
      });
    }

    // The files are written when they list something (llmsFiles): both for a
    // content page of the current site version, llms.txt alone when only
    // APIs are listed (with the site's llms setting on). The handlers answer
    // 404 otherwise, so the build does not request them.
    nuxt.hook("prerender:routes", ({ routes }) => {
      const versions =
        (
          nuxt.options.appConfig as {
            docyard?: { versions?: { slug: string }[] };
          }
        ).docyard?.versions ?? [];
      const listsPage =
        llmsPages(
          settings,
          rows,
          versions.map((v) => v.slug),
        ).length > 0;
      const listsApi = () => {
        const read = readApiDir(join(nuxt.options.rootDir, "public/docyard"));
        const plan = planApis(read.files, read.versionLists);
        return llmsApis(settings, plan.manifest).length > 0;
      };
      const written = llmsFiles(listsPage, !listsPage && listsApi());
      for (const { name } of files) {
        if (written.includes(name)) routes.add(`/${name}`);
      }
    });
  },
});
