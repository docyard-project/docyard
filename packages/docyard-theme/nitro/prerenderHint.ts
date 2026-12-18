// Nitro's prerenderer adds the routes an HTML page names in its
// `x-nitro-prerender` response header to the routes it prerenders. It splits
// the header at commas and decodes each part with decodeURIComponent, then
// prerenders the route decodeURI gives of that.

/**
 * The header value that names `paths` (decoded paths, such as a content
 * page's): each spelled as a link to it is, escapes and all, so the
 * prerenderer takes it for the page its crawler finds through a link, and
 * then escaped once more, so a comma in a path does not split it.
 */
export function prerenderHint(paths: readonly string[]): string {
  return paths.map((path) => encodeURIComponent(encodeURI(path))).join(",");
}

/** A response as Nitro's `render:response` hook passes it. */
export interface RenderResponse {
  statusCode?: number;
  headers?: Record<string, string>;
}

/**
 * Whether the prerenderer reads the links of this response: it does for an
 * HTML page that answered 200, not for an error page or a page's payload.
 */
export function carriesLinks(response: RenderResponse): boolean {
  const status = response.statusCode ?? 200;
  const type = response.headers?.["content-type"] ?? "";
  return status === 200 && type.startsWith("text/html");
}
