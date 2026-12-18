import type { H3Event } from "h3";
import { getRequestURL } from "h3";
import { joinURL } from "ufo";
import {
  queryCollection,
  queryCollectionNavigation,
} from "@nuxt/content/nitro";
import { useAppConfig } from "#imports";
import { useRuntimeConfig } from "nitropack/runtime";
import manifest from "#docyard/api-manifest.mjs";
import { apiCatalog, parseApiFile } from "../../../../app/utils/apiFile";
import { createApiFileCache } from "../../../../app/utils/apiFileCache";
import { apiFileUrl, type ApiMount } from "../../../../app/utils/apiRoute";
import { indexApiFile, type ApiIndex } from "../../../../app/utils/apiView";
import { parseBibTeX, type BibEntry } from "../../../../app/utils/bibtex";
import {
  collectCrossrefs,
  type CrossrefEntry,
} from "../../../../app/utils/crossrefIndex";
import {
  bibliographyPaths,
  linkRewriter,
} from "../../../../nitro/markdown/links";
import { llmsApis, llmsPages } from "../../../../nitro/markdown/llms";
import type { PageContext, StoredPage } from "../../../../nitro/markdown/page";
import {
  archivedPage,
  landingFirstPath,
  markdownPages,
  type MarkdownPages,
  type PageIndex,
  type PageIndexEntry,
} from "../../../../nitro/markdown/route";
import {
  flatFrontmatter,
  type MarkdownSettings,
} from "../../../../nitro/markdown/settings";

// What the Markdown middleware and the LLM files read: the content pages,
// the cross-references and bibliographies of their bodies, and the API files.
// Outside development the content does not change while the process runs, so
// each is read once; in development every request reads it again, so an
// edit shows at once.

const catalog = apiCatalog(manifest);

// Cloudflare's binding for a site's static files.
interface AssetBinding {
  fetch(url: URL): Promise<Response>;
}

// The text of one of the site's public files, such as an API file or a
// bibliography, as usePublicFile reads it: from Cloudflare's static assets,
// then from the public directory (the site root while prerendering,
// `.output/public` in a Node server), then from the site's own address.
// Null when none has it.
export async function readPublicFile(
  event: H3Event,
  path: string,
): Promise<string | null> {
  const origin = getRequestURL(event).origin;
  const assets = (
    event.context as { cloudflare?: { env?: { ASSETS?: AssetBinding } } }
  ).cloudflare?.env?.ASSETS;
  if (assets) {
    try {
      const response = await assets.fetch(new URL(path, origin));
      if (response.ok) return await response.text();
    } catch {
      // Not among the static assets: read it below.
    }
  }
  try {
    const { readFile } = await import("node:fs/promises");
    const { join } = await import("node:path");
    return await readFile(join(process.cwd(), "public", path), "utf8");
  } catch {
    // Not on disk: fetch it from the site's own address.
  }
  try {
    const baseURL = joinURL(origin, useRuntimeConfig(event).app.baseURL);
    return (await $fetch(path, { baseURL, responseType: "text" })) as string;
  } catch {
    return null;
  }
}

// A value read once per process outside development, and again on every
// call in development. A failed read is not kept.
function once<T>(load: (event: H3Event) => Promise<T>) {
  let kept: Promise<T> | null = null;
  return (event: H3Event): Promise<T> => {
    if (import.meta.dev) return load(event);
    if (!kept) {
      const loading = load(event);
      kept = loading;
      loading.catch(() => {
        if (kept === loading) kept = null;
      });
    }
    return kept;
  };
}

// Every content page's path, title, description, and front matter.
export const loadPageIndex = once(async (event): Promise<PageIndex> => {
  const rows = await queryCollection(event, "content")
    .select("path", "title", "description", "meta")
    .all();
  return new Map(
    rows.map((row): [string, PageIndexEntry] => [
      row.path,
      {
        path: row.path,
        title: row.title ?? "",
        description: row.description || undefined,
        frontmatter: flatFrontmatter(row as Record<string, unknown>),
      },
    ]),
  );
});

// The stored content page at `path`, body included, or null.
export async function loadPage(
  event: H3Event,
  path: string,
): Promise<StoredPage | null> {
  const page = await queryCollection(event, "content").path(path).first();
  return (page as StoredPage | null) ?? null;
}

// Every stored content page, bodies included.
export async function loadPages(event: H3Event): Promise<StoredPage[]> {
  const pages = await queryCollection(event, "content").all();
  return pages as unknown as StoredPage[];
}

// The number of every figure, table, equation, section, and listing of the
// site, as useCrossrefs numbers them.
export const loadCrossrefs = once(
  async (event): Promise<ReadonlyMap<string, CrossrefEntry>> => {
    const docs = await queryCollection(event, "content")
      .select("path", "body")
      .all();
    const map: Record<string, CrossrefEntry> = {};
    for (const doc of docs) {
      collectCrossrefs(
        (doc as { body?: { value?: unknown } }).body?.value,
        {},
        doc.path ?? "",
        map,
      );
    }
    return new Map(Object.entries(map));
  },
);

const bibliographies = new Map<string, Promise<BibEntry[] | null>>();

// The entries of the bibliography file at the public path `path`, or null
// when it cannot be read or parsed, as useBibliography gives the HTML page.
export function loadBibliography(
  event: H3Event,
  path: string,
): Promise<BibEntry[] | null> {
  const read = async () => {
    const text = await readPublicFile(event, path);
    if (text === null) return null;
    try {
      return parseBibTeX(text);
    } catch (err) {
      console.error(
        `[docyard] the bibliography ${path} cannot be parsed:`,
        err,
      );
      return null;
    }
  };
  if (import.meta.dev) return read();
  let kept = bibliographies.get(path);
  if (!kept) {
    kept = read();
    bibliographies.set(path, kept);
  }
  return kept;
}

const apiIndexes = createApiFileCache<ApiIndex>({
  dev: import.meta.dev,
  max: 32,
  parse: (text, path) => indexApiFile(parseApiFile(text, path)),
});

// The API file of `mount` with its lookup tables, or null when it cannot be
// read.
export function loadApiIndex(
  event: H3Event,
  mount: ApiMount,
): Promise<ApiIndex | null> {
  return apiIndexes.load(apiFileUrl(mount), async (path) => {
    const text = await readPublicFile(event, path);
    if (text === null) throw new Error(`${path} cannot be read`);
    return text;
  });
}

// What every page's Markdown of the site shares.
export interface MarkdownSite {
  settings: MarkdownSettings;
  // The runtime app.baseURL.
  base: string;
  catalog: typeof catalog;
  manifest: typeof manifest;
  // The slugs of the past site versions.
  versionSlugs: string[];
  // Every content page; empty when the content cannot be read.
  index: PageIndex;
  pages: MarkdownPages;
  // The address a site link or file gets in Markdown (linkRewriter).
  link: (href: string) => string;
}

let warned = false;

// The Markdown settings and pages of the site. Where the content cannot be
// read (a Cloudflare server without D1), no content page has Markdown, and
// the API pages keep theirs.
export async function loadMarkdownSite(event: H3Event): Promise<MarkdownSite> {
  const runtime = useRuntimeConfig(event);
  const settings = runtime.public.docyardMarkdown as MarkdownSettings;
  const base = runtime.app.baseURL;
  let index: PageIndex;
  try {
    index = await loadPageIndex(event);
  } catch (err) {
    if (!warned) {
      warned = true;
      console.warn(
        "[docyard] the content pages could not be read, so their Markdown is not served:",
        err,
      );
    }
    index = new Map();
  }
  const pages = markdownPages(settings, catalog, index);
  const versions = useAppConfig().docyard?.versions ?? [];
  return {
    settings,
    base,
    catalog,
    manifest,
    versionSlugs: versions.map((v: { slug: string }) => v.slug),
    index,
    pages,
    link: linkRewriter({
      base,
      origin: settings.origin,
      hasMarkdown: pages.hasMarkdown,
      isPage: pages.isPage,
    }),
  };
}

// The context pageToMarkdown converts `page` in: the cross-references and
// bibliographies its body reads, the site's settings, and, on the landing
// page, the first page of the navigation.
export async function buildPageContext(
  event: H3Event,
  site: MarkdownSite,
  page: Pick<StoredPage, "path" | "body">,
): Promise<PageContext> {
  const docyard = useAppConfig().docyard ?? {};
  const body = page.body?.value ?? [];
  const [crossrefs, files, navigation] = await Promise.all([
    loadCrossrefs(event),
    Promise.all(
      bibliographyPaths(body).map(
        async (path) => [path, await loadBibliography(event, path)] as const,
      ),
    ),
    page.path === "/"
      ? queryCollectionNavigation(event, "content")
      : Promise.resolve(null),
  ]);
  const loaded = new Map<string, readonly BibEntry[]>();
  for (const [path, entries] of files) if (entries) loaded.set(path, entries);
  return {
    path: page.path,
    crossrefs,
    bibliographies: loaded,
    csl: docyard.csl ?? null,
    bibliographyPath: docyard.bibliographyPath ?? "",
    link: site.link,
    pages: docyard.pages,
    siteName: docyard.name ?? "",
    repoUrl: docyard.repoUrl ?? "",
    firstPagePath: navigation
      ? landingFirstPath(navigation, site.manifest, site.versionSlugs)
      : null,
    authors: docyard.authors ?? {},
    archived: archivedPage(page.path, site.versionSlugs, site.manifest),
  };
}

// What the LLM files list: the content pages in them, bodies included, in
// their order, and the API indexes (see nitro/markdown/llms.ts). Where the
// content cannot be read, no page is listed.
export interface LlmsListing {
  site: MarkdownSite;
  pages: StoredPage[];
  apis: { title: string; path: string }[];
}

export async function loadLlmsListing(event: H3Event): Promise<LlmsListing> {
  const site = await loadMarkdownSite(event);
  let stored: StoredPage[] = [];
  try {
    stored = await loadPages(event);
  } catch (err) {
    console.warn(
      "[docyard] the content pages could not be read, so the LLM files list none:",
      err,
    );
  }
  return {
    site,
    pages: llmsPages(site.settings, stored, site.versionSlugs),
    apis: llmsApis(site.settings, site.manifest),
  };
}
