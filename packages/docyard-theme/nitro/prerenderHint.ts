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

/**
 * The status text of the page the prerenderer failed to name the content
 * pages with (see contentHint), which the build looks for among the failed
 * routes (see contentUnreadable).
 */
export const CONTENT_UNREADABLE = "Docyard could not read the content pages";

/** What contentHint needs of the request it answers. */
export interface ContentHintOptions<E> {
  /** The paths of every content page. */
  read: (event: E) => Promise<string[]>;
  /** A header of the request, by its lower-case name. */
  header: (event: E, name: string) => string | undefined;
  /** Adds a value to the response's `x-nitro-prerender` header. */
  send: (event: E, value: string) => void;
}

/**
 * A `render:response` hook that names every content page to the prerenderer
 * once, with the first page of its own requests it reads links from (not the
 * error page Nuxt renders for one of them). When
 * the content pages cannot be read, it fails that page with the status text
 * CONTENT_UNREADABLE, so the build can stop: pages nothing links to would
 * otherwise be missing without a word.
 */
export function contentHint<E>({
  read,
  header,
  send,
}: ContentHintOptions<E>): (
  response: RenderResponse,
  context: { event: E },
) => Promise<void> {
  // Nitro sets `x-nitro-prerender` on each of its own prerender requests.
  // Nuxt's error handler renders the error page of a failed request with a
  // request of its own that carries every header of the failed one, Nitro's
  // included, and adds `x-nuxt-error`; that page answers 200, but the
  // prerenderer gets the failed page's 404 or 500 and reads no links from it.
  const fromPrerenderer = (event: E) =>
    header(event, "x-nitro-prerender") !== undefined &&
    header(event, "x-nuxt-error") === undefined;
  let named = false;
  return async (response, { event }) => {
    if (named || !carriesLinks(response) || !fromPrerenderer(event)) return;
    named = true;
    let paths: string[];
    try {
      paths = await read(event);
    } catch (err) {
      console.error("[docyard] the content pages could not be read:", err);
      throw Object.assign(new Error(CONTENT_UNREADABLE, { cause: err }), {
        statusCode: 500,
        statusMessage: CONTENT_UNREADABLE,
      });
    }
    const hint = prerenderHint(paths);
    if (hint) send(event, hint);
  };
}

/** A route as Nitro's prerenderer reports it. */
export interface PrerenderedRoute {
  route: string;
  error?: { statusMessage?: string };
}

/** Whether contentHint failed one of these routes. */
export function contentUnreadable(
  failed: readonly PrerenderedRoute[],
): boolean {
  return failed.some(
    (route) => route.error?.statusMessage === CONTENT_UNREADABLE,
  );
}
