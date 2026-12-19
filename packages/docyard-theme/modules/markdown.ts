import { existsSync, readdirSync } from "node:fs";
import { join, relative, resolve as resolvePath } from "node:path";
import {
  addServerHandler,
  createResolver,
  defineNuxtModule,
  useLogger,
} from "@nuxt/kit";
import { planApis } from "../app/utils/apiFile";
import { markdownClashes } from "../nitro/markdown/clashes";
import {
  failedMarkdown,
  markdownFailuresMessage,
  type PrerenderedRoute,
} from "../nitro/markdown/failures";
import { llmsApis, llmsFiles, llmsPages } from "../nitro/markdown/llms";
import {
  flatFrontmatter,
  invalidPageKeys,
  unlistedWithMarkdown,
  markdownSettings,
  pageFlag,
} from "../nitro/markdown/settings";
import { readApiDir } from "./lib/apiDir";
import { readContentRows, type ContentRow } from "./lib/contentRows";

// The LLM files and their handlers in runtime/server/markdown.
const LLM_FILES = [
  { name: "llms.txt", handler: "llms-txt" },
  { name: "llms-full.txt", handler: "llms-full-txt" },
];

// Where Nuxt Content keeps its local database unless configured otherwise.
const CONTENT_DATABASE = ".data/content/contents.sqlite";

// The listing pages that have Markdown once a post lies below them.
const LISTINGS = ["/blog", "/papers"];

// The `.md` files below `dir`, relative to it with "/" separators.
function markdownFiles(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith(".md"))
    .map((entry) =>
      relative(dir, join(entry.parentPath, entry.name)).split("\\").join("/"),
    )
    .sort();
}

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
    // files itself. Only an application of its own has a nuxt.config to set
    // the block in, and its title and description come from its app config.
    if ((nuxt.options as { llms?: unknown }).llms !== undefined) {
      throw new Error(
        "[docyard:theme] the llms option is not used: the theme writes llms.txt from docyard.name and docyard.description in the app config; remove the llms block from nuxt.config",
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

    // Markdown that fails to prerender fails the build, naming each page and
    // the cause, rather than publishing pages whose alternate link and page
    // actions lead nowhere. nitro:init and the prerender hooks are Nitro
    // hooks Nuxt forwards; their types are omitted from NuxtHooks.
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (nuxt.hook as (...args: any[]) => any)("nitro:init", (nitro: any) => {
      const failures = new Map<string, string>();
      nitro.hooks.hook("prerender:route", (route: PrerenderedRoute) => {
        const failed = failedMarkdown(route, nitro.options.baseURL);
        if (failed) failures.set(failed.path, failed.cause);
      });
      nitro.hooks.hook("prerender:done", () => {
        if (failures.size > 0) {
          throw new Error(markdownFailuresMessage(failures));
        }
      });
    });

    // A page key that is not a boolean fails the build, as does
    // `markdown: true` on an unlisted page, a notebook's included (its
    // `docyard` metadata is its front matter). Nuxt Content leaves a file
    // whose parse threw out of its cache, so the next build checks it again.
    const invalid = new Set<string>();
    nuxt.hook(
      "content:file:afterParse",
      (ctx: { file: { path?: string }; content: Record<string, unknown> }) => {
        const frontmatter = flatFrontmatter(ctx.content);
        const lines = invalidPageKeys(frontmatter).map(
          (key) => `${ctx.file.path}: ${key} must be true or false`,
        );
        if (unlistedWithMarkdown(frontmatter)) {
          lines.push(
            `${ctx.file.path}: an unlisted page has no Markdown; remove markdown: true`,
          );
        }
        for (const line of lines) invalid.add(line);
        if (lines.length > 0) throw new Error(lines.join("\n"));
      },
    );

    const publicDir = resolvePath(
      nuxt.options.rootDir,
      nuxt.options.dir.public,
    );
    const apiPlan = () => {
      const read = readApiDir(join(nuxt.options.rootDir, "public/docyard"));
      return planApis(read.files, read.versionLists);
    };

    // The content pages, read once before prerendering starts, after Nuxt
    // Content has written its database.
    let rows: ContentRow[] = [];
    nuxt.hook("build:before", () => {
      if (invalid.size > 0) {
        throw new Error(`[docyard:theme] ${[...invalid].join("\n")}`);
      }
      const database =
        (
          nuxt.options as {
            content?: { _localDatabase?: { filename?: string } };
          }
        ).content?._localDatabase?.filename ?? CONTENT_DATABASE;
      rows = readContentRows(resolvePath(nuxt.options.rootDir, database));
      if (settings.preview) return;
      const projectFiles = markdownFiles(publicDir);
      if (projectFiles.length === 0) return;

      // A project file at the Markdown address of a page wins: Nitro does not
      // prerender a route that is a public file, and every server serves
      // public files before the middleware.
      const pages = rows
        .filter((row) =>
          pageFlag(settings, flatFrontmatter({ ...row }), "markdown"),
        )
        .map((row) => row.path);
      if (pageFlag(settings, undefined, "markdown")) {
        for (const listing of LISTINGS) {
          if (rows.some((row) => row.path.startsWith(`${listing}/`))) {
            pages.push(listing);
          }
        }
        pages.push(...apiPlan().pages);
      }
      const logger = useLogger("docyard:theme");
      for (const { file, page } of markdownClashes(projectFiles, pages)) {
        logger.info(
          `public file ${file} is at the Markdown address of the page ${page}, so the site serves the file and Docyard writes no Markdown for that page`,
        );
      }
    });

    // A preview publishes no LLM files.
    if (settings.preview) return;
    // A file the project puts in its public directory is served as it is.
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
      const listsApi = () => llmsApis(settings, apiPlan().manifest).length > 0;
      const written = llmsFiles(listsPage, !listsPage && listsApi());
      for (const { name } of files) {
        if (written.includes(name)) routes.add(`/${name}`);
      }
    });
  },
});
