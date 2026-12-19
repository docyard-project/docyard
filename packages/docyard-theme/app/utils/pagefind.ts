// `resolveAssetPath` is a Nuxt auto-import (it lives in app/utils/), but we
// import it explicitly here so this module's reference is unambiguous.
import { resolveAssetPath } from "./resolveAssetPath";

// Minimal typings for the slice of the Pagefind browser API we use. The full
// bundle is generated at build time and served as a static asset, so it is
// imported at runtime rather than as an npm dependency.

export interface PagefindSubResult {
  title: string;
  url: string;
  excerpt: string;
  anchor?: { element: string; id: string; text?: string };
}

export interface PagefindResultData {
  url: string;
  meta: { title?: string; [key: string]: string | undefined };
  excerpt: string;
  sub_results: PagefindSubResult[];
}

interface PagefindSearchResult {
  id: string;
  data: () => Promise<PagefindResultData>;
}

interface PagefindSearchResponse {
  results: PagefindSearchResult[];
}

export interface PagefindApi {
  options: (opts: Record<string, unknown>) => Promise<void>;
  search: (term: string) => Promise<PagefindSearchResponse>;
  init?: () => Promise<void>;
}

let pagefindPromise: Promise<PagefindApi | null> | undefined;

/**
 * Lazily import the Pagefind bundle produced at build time
 * (`/pagefind/pagefind.js`). The path is resolved through `resolveAssetPath` so
 * subpath deploys (e.g. GitHub Pages project sites) work.
 *
 * The bundle only exists after a production build: in dev the import 404s and we
 * resolve to `null` so the UI degrades to "no results" instead of throwing on
 * every keystroke. The promise is cached so a missing index is not re-attempted
 * (and re-logged) repeatedly.
 */
export function loadPagefind(): Promise<PagefindApi | null> {
  if (pagefindPromise) return pagefindPromise;

  pagefindPromise = (async () => {
    if (import.meta.server) return null;
    try {
      const path = resolveAssetPath("/pagefind/pagefind.js");
      if (!path) return null;
      const mod = (await import(/* @vite-ignore */ path)) as PagefindApi;
      await mod.options?.({ excerptLength: 15 });
      return mod;
    } catch {
      // Index not built yet (dev) or the fetch failed — degrade gracefully.
      // Clear the cached promise so a later search can retry (e.g. after a
      // transient network error), rather than being stuck on this null forever.
      pagefindPromise = undefined;
      return null;
    }
  })();

  return pagefindPromise;
}

/**
 * The site's address of a Pagefind result. Pagefind names a result by its
 * file: "<path>.html", a directory index as "<dir>/" (or "<dir>/index.html"),
 * and a name as the file name spells it ("total$", "count(pets)"). The site
 * serves a page without ".html" and spells each segment of its address as
 * encodeURIComponent does (see addressSegment), the one spelling Cloudflare's
 * static assets serve without a redirect. The pages whose names keep an
 * escaped "." or "~" are never prerendered (see prerenderRoute), so Pagefind
 * indexes none of them. An origin, a query, and an anchor are kept.
 */
export function pagefindAddress(url: string): string {
  const [, origin = "", path = "", rest = ""] =
    /^((?:[a-z][a-z0-9+.-]*:\/\/[^/?#]*)?)([^?#]*)(.*)$/i.exec(url) ?? [];
  const page = path.replace(/\/index\.html$/, "/").replace(/\.html$/, "");
  const spelled = page
    .split("/")
    .map((segment) => {
      try {
        return encodeURIComponent(decodeURIComponent(segment));
      } catch {
        return segment;
      }
    })
    .join("/");
  return origin + spelled + rest;
}
