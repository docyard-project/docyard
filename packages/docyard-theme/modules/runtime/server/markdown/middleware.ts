import {
  defineEventHandler,
  setResponseHeader,
  setResponseStatus,
  type H3Event,
} from "h3";
import {
  apiContentPath,
  apiFileUrl,
  showsContentPage,
} from "../../../../app/utils/apiRoute";
import { buildApiView } from "../../../../app/utils/apiView";
import {
  headerPath,
  pagePathOf,
  siteAddress,
} from "../../../../nitro/markdown/address";
import { apiPageToMarkdown } from "../../../../nitro/markdown/api";
import { bodyToMarkdown } from "../../../../nitro/markdown/content";
import {
  blogListing,
  papersListing,
} from "../../../../nitro/markdown/listings";
import { pageToMarkdown } from "../../../../nitro/markdown/page";
import type { ApiRoute } from "../../../../app/utils/apiRoute";
import {
  archivedPage,
  type MarkdownTarget,
} from "../../../../nitro/markdown/route";
import {
  buildPageContext,
  loadApiIndex,
  loadMarkdownSite,
  loadPage,
  type MarkdownSite,
} from "./data";

// Answers a request for a page's address plus ".md" with the page as
// Markdown (see nitro/markdown/route.ts for which pages have it). A file of
// the site, such as a prerendered page's Markdown, is served before this
// runs; every other request passes through.
export default defineEventHandler(async (event) => {
  if (event.method !== "GET" && event.method !== "HEAD") return;
  // The path as the request spells it, an API page's address telling an
  // escaped "." or "/" from a separator: h3 decodes `event.path`, while
  // `req.url` keeps the request's spelling. Nitro mounts the middleware at
  // the base path, which h3 removes from both.
  const path = (event.node.req.url ?? event.path).replace(/[?#].*$/, "");
  if (!path.endsWith(".md")) return;

  const site = await loadMarkdownSite(event);
  const pagePath = pagePathOf(path);
  const target = pagePath === null ? null : site.pages.markdownOf(pagePath);
  const page = target ? await render(event, site, target) : null;
  if (!page) {
    setResponseStatus(event, 404);
    setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
    return `Not found: ${siteAddress(path, site.base, "")}\n`;
  }
  setResponseHeader(event, "content-type", "text/markdown; charset=utf-8");
  setResponseHeader(
    event,
    "link",
    `<${siteAddress(headerPath(page.htmlPath), site.base, site.settings.origin)}>; rel="canonical"`,
  );
  return page.markdown;
});

// What `read` returns when reading the site's data fails, such as the
// content query of a server whose content cannot be read: the page then has
// no Markdown, as when loadMarkdownSite finds no content pages. Only reading
// is caught; a failing conversion is a server error.
const UNREADABLE = Symbol("unreadable");

async function read<T>(
  load: Promise<T>,
  path: string,
): Promise<T | typeof UNREADABLE> {
  try {
    return await load;
  } catch (err) {
    console.warn(
      `[docyard] the page ${path} could not be read, so its Markdown address answers 404:`,
      err,
    );
    return UNREADABLE;
  }
}

interface Rendered {
  markdown: string;
  // The page's own address, for the canonical link.
  htmlPath: string;
}

async function render(
  event: H3Event,
  site: MarkdownSite,
  target: MarkdownTarget,
): Promise<Rendered | null> {
  switch (target.kind) {
    case "content": {
      const entry = site.pages.page(target.path);
      if (!entry) return null;
      const stored = await read(loadPage(event, entry.path), entry.path);
      if (!stored || stored === UNREADABLE) return null;
      const ctx = await read(buildPageContext(event, site, stored), entry.path);
      if (ctx === UNREADABLE) return null;
      return { markdown: pageToMarkdown(stored, ctx), htmlPath: target.path };
    }
    case "blog":
    case "papers": {
      const prefix = `/${target.kind}/`;
      const entries = [...pagesBelow(site, prefix)];
      const listing = target.kind === "blog" ? blogListing : papersListing;
      return {
        markdown: listing(entries, site.link),
        htmlPath: `/${target.kind}`,
      };
    }
    case "api":
      return renderApi(event, site, target.route);
  }
}

function* pagesBelow(site: MarkdownSite, prefix: string) {
  for (const entry of site.index.values()) {
    if (entry.path.startsWith(prefix)) {
      yield {
        path: entry.path,
        title: entry.title,
        description: entry.description,
        meta: entry.frontmatter,
      };
    }
  }
}

// An API page, with the hand-written page that shows at its address above
// it; or that page alone when the API's file cannot be read, as the HTML API
// page shows it.
async function renderApi(
  event: H3Event,
  site: MarkdownSite,
  route: ApiRoute,
): Promise<Rendered | null> {
  const mount = route.mount!;
  const index = await loadApiIndex(event, mount);
  const view = index ? buildApiView(index, route.slug) : null;
  if (view?.notFound) return null;
  // The page index tells whether there is a hand-written page, so a site
  // whose content cannot be read still answers its API pages.
  const listed = showsContentPage(route, view)
    ? site.pages.page(apiContentPath(route.path))
    : undefined;
  const written = listed
    ? await read(loadPage(event, listed.path), listed.path)
    : null;
  if (written === UNREADABLE) return null;

  // The page index already turned the address off for a hand-written page
  // with `markdown: false` (markdownPages).
  if (!index) {
    if (!written) return null;
    const ctx = await read(buildPageContext(event, site, written), route.path);
    if (ctx === UNREADABLE) return null;
    return { markdown: pageToMarkdown(written, ctx), htmlPath: route.path };
  }

  const ctx = written?.body
    ? await read(buildPageContext(event, site, written), route.path)
    : null;
  if (ctx === UNREADABLE) return null;
  const content =
    written?.body && ctx ? bodyToMarkdown(written.body.value, ctx) : null;
  const spec = view?.file.spec;
  const markdown = apiPageToMarkdown({
    index,
    slug: route.slug,
    mount,
    versions: mount.version
      ? (site.catalog.versions[mount.name] ?? null)
      : null,
    contentPage: content,
    contentTitle: written?.title,
    contentDescription: written?.description,
    specUrl: spec ? site.link(apiFileUrl(mount, spec)) : null,
    link: site.link,
    archived: archivedPage(route.path, site.versionSlugs, site.manifest),
  });
  return markdown === null ? null : { markdown, htmlPath: route.path };
}
