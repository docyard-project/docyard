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
import { markdownFailureText } from "../../../../nitro/markdown/failures";
import {
  blogListing,
  papersListing,
} from "../../../../nitro/markdown/listings";
import { pageToMarkdown } from "../../../../nitro/markdown/page";
import type { ApiRoute } from "../../../../app/utils/apiRoute";
import {
  apiMarkdownRedirect,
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
import { prerendering } from "./prerendering";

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
  // An API item no build has a page for: its Markdown address leads to the
  // Markdown of the page that links to the item lead to.
  const moved =
    pagePath === null ? null : apiMarkdownRedirect(pagePath, site.catalog);
  if (moved) {
    setResponseStatus(event, 301);
    setResponseHeader(event, "location", siteAddress(moved, site.base, ""));
    return "";
  }
  const target = pagePath === null ? null : site.pages.markdownOf(pagePath);
  let page: Rendered | null;
  try {
    page = target ? await render(event, site, target) : null;
  } catch (err) {
    // A server answers it as any other error. The prerenderer gets the page
    // and the cause in plain text, and the build fails naming them
    // (modules/markdown.ts).
    if (!prerendering()) throw err;
    console.error(
      `[docyard] the Markdown of ${pagePath} cannot be written:`,
      err,
    );
    setResponseStatus(event, 500);
    setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
    return markdownFailureText(pagePath ?? path, err);
  }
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

// The kinds of read that have failed. Each is warned about once per process,
// as loadMarkdownSite does, since a cause such as a missing database fails
// every request alike.
const warned = new Set<string>();

async function read<T>(
  load: Promise<T>,
  kind: "page" | "context",
  path: string,
): Promise<T | typeof UNREADABLE> {
  try {
    return await load;
  } catch (err) {
    if (!warned.has(kind)) {
      warned.add(kind);
      console.warn(
        `[docyard] the ${kind === "page" ? "page" : "context of the page"} ${path} could not be read, so its Markdown address answers 404 (later failures of this kind are not logged):`,
        err,
      );
    }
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
      const stored = await read(
        loadPage(event, entry.path),
        "page",
        entry.path,
      );
      if (!stored || stored === UNREADABLE) return null;
      const ctx = await read(
        buildPageContext(event, site, stored),
        "context",
        entry.path,
      );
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
  // The page index tells whether there is a hand-written page. A site whose
  // content cannot be read has an empty index, so it still answers its API
  // pages, without a hand-written part. A listed hand-written page that
  // cannot be read makes the address answer 404, as a content page would.
  const listed = showsContentPage(route, view)
    ? site.pages.page(apiContentPath(route.path))
    : undefined;
  const written = listed
    ? await read(loadPage(event, listed.path), "page", listed.path)
    : null;
  if (written === UNREADABLE) return null;

  // The page index already turned the address off for a hand-written page
  // with `markdown: false` (markdownPages).
  if (!index) {
    if (!written) return null;
    const ctx = await read(
      buildPageContext(event, site, written),
      "context",
      route.path,
    );
    if (ctx === UNREADABLE) return null;
    return { markdown: pageToMarkdown(written, ctx), htmlPath: route.path };
  }

  // The view is built whenever the file is read.
  if (!view) return null;
  const ctx = written?.body
    ? await read(buildPageContext(event, site, written), "context", route.path)
    : null;
  if (ctx === UNREADABLE) return null;
  const content =
    written?.body && ctx ? bodyToMarkdown(written.body.value, ctx) : null;
  const spec = view.file.spec;
  const markdown = apiPageToMarkdown({
    index,
    view,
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
