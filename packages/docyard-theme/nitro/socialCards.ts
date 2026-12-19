// A prerendered page names its social card (the `og:image` nuxt-og-image
// renders) by an address below /_og/s/, and the prerenderer writes the card
// there after the page. These functions find the pages that name a card the
// build did not write, and keep the prerenderer from starting more card
// renders at once than it can finish in time.

// The cards the prerenderer writes. Cards below /_og/d/ are rendered by a
// server on request.
const PRERENDERED = "/_og/s/";

const META_TAG = /<meta\b[^>]*>/gi;
const SOCIAL_IMAGE = /\s(?:property|name)="(?:og:image|twitter:image)"/i;
const CONTENT = /\scontent="([^"]*)"/i;

const ENTITIES: Record<string, string> = {
  amp: "&",
  lt: "<",
  gt: ">",
  quot: '"',
  apos: "'",
};

function unescapeHtml(value: string): string {
  return value.replace(/&(#x[0-9a-f]+|#[0-9]+|[a-z]+);/gi, (entity, name) => {
    const lower = String(name).toLowerCase();
    if (lower.startsWith("#x"))
      return String.fromCodePoint(parseInt(lower.slice(2), 16));
    if (lower.startsWith("#"))
      return String.fromCodePoint(parseInt(lower.slice(1), 10));
    return ENTITIES[lower] ?? entity;
  });
}

/** The addresses of the social images a page names, each once. */
export function socialImageUrls(html: string): string[] {
  const urls = new Set<string>();
  for (const [tag] of html.matchAll(META_TAG)) {
    if (!SOCIAL_IMAGE.test(tag)) continue;
    const content = CONTENT.exec(tag)?.[1];
    if (content) urls.add(unescapeHtml(content));
  }
  return [...urls];
}

/** Where a site is served: its origin, if it has a URL, and its base path. */
export interface SiteAddress {
  origin?: string;
  baseURL: string;
}

// Stands in for the origin of an address without one, which is the site's.
const OWN_ORIGIN = "http://docyard.invalid";

/**
 * The file below the public directory that holds the card at `url`, as the
 * prerenderer names it, or null for an image the prerenderer does not write,
 * such as one on another host. The prerenderer decodes the address it is
 * given with decodeURIComponent and then decodeURI, and writes the file
 * without the base path.
 */
export function cardFile(url: string, site: SiteAddress): string | null {
  let path: string;
  try {
    const parsed = new URL(url, OWN_ORIGIN);
    if (parsed.origin !== OWN_ORIGIN) {
      const own = site.origin ? new URL(site.origin).origin : null;
      if (parsed.origin !== own) return null;
    }
    path = decodeURI(decodeURIComponent(parsed.pathname));
  } catch {
    return null;
  }
  path = withoutBase(path, site.baseURL);
  return path.startsWith(PRERENDERED) ? path : null;
}

/**
 * A prerendered route without the base path, which is the file the
 * prerenderer writes for a card. The route of a card that failed is the
 * key of its cause: the prerenderer names the file of an error answered
 * with an HTML page `<route>.html`.
 */
export function withoutBase(route: string, baseURL: string): string {
  const base = baseURL.replace(/\/+$/, "");
  return base && route.startsWith(`${base}/`)
    ? route.slice(base.length)
    : route;
}

/** A page that names a card the build did not write. */
export interface MissingCard {
  page: string;
  image: string;
  cause: string;
}

/**
 * The cards that `pages` (each page's route and the social image addresses
 * it names) name on `site` but the build did not write. `written` tells
 * whether the build wrote a file, and `causes` holds why the prerenderer did
 * not write a card, by the card's route without the base path (see
 * withoutBase).
 */
export function missingCards(
  pages: ReadonlyMap<string, readonly string[]>,
  site: SiteAddress,
  written: (file: string) => boolean,
  causes: ReadonlyMap<string, string>,
): MissingCard[] {
  const missing: MissingCard[] = [];
  for (const [page, images] of pages) {
    for (const image of images) {
      const file = cardFile(image, site);
      if (file === null || written(file)) continue;
      missing.push({
        page,
        image,
        cause: causes.get(file) ?? "the build did not write it",
      });
    }
  }
  return missing;
}

/** The error that fails a build whose pages name cards it did not write. */
export function missingCardsMessage(missing: readonly MissingCard[]): string {
  const pages = new Set(missing.map((m) => m.page)).size;
  const subject =
    pages === 1
      ? "1 page names a social image"
      : `${pages} pages name a social image`;
  return [
    `${subject} the build did not write:`,
    ...missing.map((m) => `  ${m.page}: ${m.image} (${m.cause})`),
  ].join("\n");
}

/** Whether a request to the prerenderer is for a card it writes. */
export function isCardRequest(path: string): boolean {
  return path.includes(PRERENDERED);
}

/** A fixed number of slots that tasks take turns at, first come first served. */
export interface Slots {
  /** Waits for a free slot; the function it gives frees the slot again. */
  acquire(): Promise<() => void>;
}

export function createSlots(count: number): Slots {
  let free = count;
  const waiting: Array<() => void> = [];
  const take = (): (() => void) => {
    let released = false;
    return () => {
      if (released) return;
      released = true;
      const next = waiting.shift();
      if (next) next();
      else free++;
    };
  };
  return {
    acquire() {
      if (free > 0) {
        free--;
        return Promise.resolve(take());
      }
      return new Promise((resolve) => waiting.push(() => resolve(take())));
    },
  };
}

/** A request as the card throttle sees it. */
export interface CardEvent {
  path: string;
  context: Record<string, unknown>;
}

/** The part of Nitro's runtime hooks the card throttle registers with. */
export interface CardHooks {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  hook(name: string, fn: (...args: any[]) => unknown): unknown;
}

const SLOT = "docyardSocialCardSlot";

/**
 * Lets one card request at a time past Nitro's `request` hook, which runs
 * before the request's handler, so a card's render starts only once the
 * card before it is done. A request for anything else is not held up.
 *
 * The slot is freed when the response is sent (`beforeResponse`, or
 * `afterResponse` if a hook before this one failed), or when the request
 * ends in an error, which Nitro reports to the `error` hook tagged
 * "request" (from h3's error handler, or a failing `request` hook) or
 * tagged "request" and "response" (a failing response hook). An error a
 * handler captures with `event.captureError` and goes on from carries no
 * such tag unless the handler gives it one, and keeps the slot.
 */
export function throttleCards(hooks: CardHooks, slots = createSlots(1)): void {
  const release = (event: CardEvent | undefined) => {
    const free = event?.context[SLOT] as (() => void) | undefined;
    free?.();
  };
  hooks.hook("request", async (event: CardEvent) => {
    if (!isCardRequest(event.path)) return;
    event.context[SLOT] = await slots.acquire();
  });
  hooks.hook("beforeResponse", (event: CardEvent) => release(event));
  hooks.hook("afterResponse", (event: CardEvent) => release(event));
  hooks.hook(
    "error",
    (_error: unknown, context: { event?: CardEvent; tags?: string[] }) => {
      if (context.tags?.includes("request")) release(context.event);
    },
  );
}

/**
 * How long the prerenderer lets nuxt-og-image render one card, in
 * milliseconds: 5 minutes, where nuxt-og-image's own limit is 15 seconds.
 * A card renders in about a second, but a busy machine has stalled one
 * render for half a minute, and a card cut off then fails the build (see
 * missingCards). The limit only stops a render that hangs, and soon enough:
 * the cards after it wait for its slot (see throttleCards). It stays below
 * 2^31 - 1 ms, past which a timer fires after 1 ms.
 */
export const PRERENDER_CARD_TIMEOUT = 5 * 60 * 1000;

/** Nitro's build hooks, as raiseCardTimeoutWhilePrerendering uses them. */
export interface PrerenderHooks {
  hook(
    name: "prerender:config",
    fn: (config: { runtimeConfig?: Record<string, unknown> }) => unknown,
  ): unknown;
}

/**
 * Gives the prerenderer nuxt-og-image's render timeout PRERENDER_CARD_TIMEOUT.
 * The runtime config the prerenderer is built with comes from a shallow copy
 * of the built server's, so each level is copied, not changed: a server
 * rendering cards on request keeps nuxt-og-image's limit.
 */
export function raiseCardTimeoutWhilePrerendering(hooks: PrerenderHooks): void {
  hooks.hook("prerender:config", (config) => {
    const runtimeConfig = config.runtimeConfig;
    const ogImage = runtimeConfig?.["nuxt-og-image"] as
      | { security?: Record<string, unknown> }
      | undefined;
    if (!runtimeConfig || !ogImage) return;
    config.runtimeConfig = {
      ...runtimeConfig,
      "nuxt-og-image": {
        ...ogImage,
        security: {
          ...ogImage.security,
          renderTimeout: PRERENDER_CARD_TIMEOUT,
        },
      },
    };
  });
}
