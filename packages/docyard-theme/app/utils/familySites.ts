// A member of a family refreshes its menu of sites and its bar's links from
// the root's /sites.json after the page has hydrated, so a site added to the root
// shows on the members without a member deploy. The build-time values stay
// the content of the HTML. A network error keeps what is shown; a definite
// answer that gives no usable file (404, 410, another version or shape, a
// refused address) clears the stored copy and shows the built values.
import type {
  NetworkBar,
  SiteLink,
} from "../../modules/runtime/utils/design-layout";

/** The root's /sites.json, version 1 (written by the command's SitesJSON). */
export interface SitesFile {
  version: 1;
  switcher?: boolean;
  network?: NetworkBar;
  sites: SiteLink[];
}

/** What of the family a member's browser may refresh (docyard.family.refresh). */
export type FamilyRefresh = { bar: boolean; menu: boolean };

/** The prefix of the localStorage key that holds a fetched file, before its address. */
export const CACHE_PREFIX = "docyard-family:";

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

const isString = (value: unknown): value is string => typeof value === "string";

// The optional string fields of an object, each kept only when it is a
// string; undefined when one is present with another type.
function strings<K extends string>(
  value: Record<string, unknown>,
  keys: readonly K[],
): Partial<Record<K, string>> | undefined {
  const out: Partial<Record<K, string>> = {};
  for (const key of keys) {
    if (value[key] === undefined) continue;
    if (!isString(value[key])) return undefined;
    out[key] = value[key];
  }
  return out;
}

/**
 * Whether an address uses a scheme that runs script or embeds a document
 * (javascript:, data:, vbscript:), read as a browser does: leading spaces
 * and control characters are dropped, tabs and line breaks are dropped
 * anywhere, and case is ignored.
 */
export function scriptAddress(to: string): boolean {
  const text = to.replace(/[\t\n\r]/g, "");
  let start = 0;
  while (start < text.length && text.charCodeAt(start) <= 0x20) start++;
  return /^(javascript|data|vbscript):/i.test(text.slice(start));
}

// Whether the to values of a list are all different.
const distinct = (links: Array<{ to: string }>) =>
  new Set(links.map((link) => link.to)).size === links.length;

// A menu entry: its address must be absolute http or https on the root's
// origin, as the build requires of [[family.sites]].
function readSite(value: unknown, root: string): SiteLink | null {
  if (!isObject(value) || !isString(value.label) || !isString(value.to))
    return null;
  if (origin(value.to) !== root) return null;
  const optional = strings(value, ["description", "icon"] as const);
  if (!optional) return null;
  return { label: value.label, to: value.to, ...optional };
}

// The bar: each link is an absolute http or https address on any origin, as
// the build requires of [family.bar] links. A relative one would resolve
// below each member's own path. A script address is not http or https, and
// scriptAddress names it in case the rule widens.
function readNetwork(value: unknown): NetworkBar | null {
  if (!isObject(value)) return null;
  const fields = strings(value, ["mark", "label", "url"] as const);
  if (!fields) return null;
  const out: NetworkBar = { ...fields };
  if (value.links !== undefined) {
    if (!Array.isArray(value.links)) return null;
    const links: Array<{ label: string; to: string }> = [];
    for (const link of value.links) {
      if (!isObject(link) || !isString(link.label) || !isString(link.to))
        return null;
      if (scriptAddress(link.to) || origin(link.to) === null) return null;
      links.push({ label: link.label, to: link.to });
    }
    if (!distinct(links)) return null;
    out.links = links;
  }
  return out;
}

/**
 * The file at the address sitesJson when it is version 1 and well formed,
 * as a new object holding only the keys the theme reads; null otherwise.
 * Every site needs a string label and a to that is an absolute http or
 * https address on the origin of sitesJson (the root's); a bar link needs a
 * string label and a to that is an absolute http or https address on any
 * origin; the to values of each list differ. These are the same rules the
 * build applies to [[family.sites]] and [family.bar]; the one gap is a host
 * that Go's URL parser accepts and the browser's refuses, such as malformed
 * punycode. A field present with the wrong type rejects the whole file.
 */
export function readSitesFile(
  data: unknown,
  sitesJson: string,
): SitesFile | null {
  if (!isObject(data) || data.version !== 1 || !Array.isArray(data.sites))
    return null;
  const root = origin(sitesJson);
  if (root === null) return null;
  const sites: SiteLink[] = [];
  for (const entry of data.sites) {
    const site = readSite(entry, root);
    if (!site) return null;
    sites.push(site);
  }
  if (!distinct(sites)) return null;
  const out: SitesFile = { version: 1, sites };
  if (data.switcher !== undefined) {
    if (typeof data.switcher !== "boolean") return null;
    out.switcher = data.switcher;
  }
  if (data.network !== undefined) {
    const network = readNetwork(data.network);
    if (!network) return null;
    out.network = network;
  }
  return out;
}

function origin(address: string): string | null {
  try {
    const url = new URL(address);
    if (url.protocol !== "https:" && url.protocol !== "http:") return null;
    return url.origin;
  } catch {
    return null;
  }
}

/**
 * Whether the address of sites.json lies on the page's origin: the same
 * scheme, host, and port, both http or https. A malformed address is not.
 */
export function sameOrigin(sitesJson: string, page: string): boolean {
  const file = origin(sitesJson);
  return file !== null && file === origin(page);
}

/**
 * The header keys to replace: network when the bar is inherited and the file
 * has one, sites when the menu is inherited. Of the bar only its links are
 * given: its mark, label, and address change only through the lock.
 */
export function refreshedHeader(
  file: SitesFile,
  refresh: FamilyRefresh,
): { network?: NetworkBar; sites?: SiteLink[] } {
  const out: { network?: NetworkBar; sites?: SiteLink[] } = {};
  if (refresh.bar && file.network)
    out.network = { links: file.network.links ?? [] };
  if (refresh.menu) out.sites = file.sites;
  return out;
}

/**
 * Puts the refreshed bar links and menu into the header of the app config,
 * replacing each list whole and keeping the rest of the built bar. Nuxt's
 * updateAppConfig merges arrays index by index, so a shorter list from the
 * root would keep the old trailing entries, and an entry without a
 * description would keep the old one's.
 */
export function applyHeader(
  header: { network?: NetworkBar | null; sites?: SiteLink[] | null },
  refreshed: { network?: NetworkBar; sites?: SiteLink[] },
): void {
  if (refreshed.network && header.network)
    header.network.links = refreshed.network.links ?? [];
  if (refreshed.sites) header.sites = refreshed.sites;
}

/** What refreshFamily reads and calls; the plugin passes the browser's. */
export interface RefreshContext {
  /** docyard.family.sitesJson: the root's sites.json, written on a member. */
  sitesJson?: string;
  /** docyard.family.refresh. */
  refresh?: FamilyRefresh;
  /** The page's address, location.href. */
  page: string;
  /** localStorage, or null where reading it threw. Its calls may throw too. */
  storage: Pick<Storage, "getItem" | "setItem" | "removeItem"> | null;
  /** The browser's fetch; url is the address the response came from. */
  fetch: (
    address: string,
    init: { headers: Record<string, string> },
  ) => Promise<{
    ok: boolean;
    status: number;
    url?: string;
    json(): Promise<unknown>;
  }>;
  /** Puts the keys refreshedHeader gives into the app config. */
  apply: (header: { network?: NetworkBar; sites?: SiteLink[] }) => void;
  /**
   * The header as built, before any refresh: put back with apply when a
   * definite answer clears a stored copy that was shown.
   */
  built: { links?: NetworkBar["links"]; sites?: SiteLink[] };
  /** One line at debug level when the fetch gives no usable file. */
  debug: (message: string) => void;
}

/**
 * What a refresh did: "skipped" when the site has nothing to refresh or the
 * file lies on another origin; "kept" after a network error or a server
 * error, which keep what is shown (a stored copy included); "cleared" after
 * a definite answer with no usable file, which removes the stored copy and
 * shows the built values; "refreshed" when the file applied.
 */
export type RefreshResult = "skipped" | "kept" | "cleared" | "refreshed";

/** The statuses that say the file is gone, not that the server failed. */
const GONE = new Set([404, 410]);

/**
 * Refreshes the family's header from the root's sites.json: applies the
 * copy stored by an earlier visit, then fetches the file and, when it is
 * usable, stores and applies it. A network error (the fetch or the body
 * read rejects) or another failed status keeps what is shown. A definite
 * answer, 404 or 410, a body that is not JSON, a file refused by
 * readSitesFile, or a response from another origin after a redirect,
 * removes the stored copy and puts back the built values. Each outcome
 * other than a refresh logs one debug line; storage errors are ignored.
 */
export async function refreshFamily(
  context: RefreshContext,
): Promise<RefreshResult> {
  const { sitesJson, refresh } = context;
  if (!sitesJson || !refresh || (!refresh.bar && !refresh.menu))
    return "skipped";
  if (!sameOrigin(sitesJson, context.page)) return "skipped";
  const key = CACHE_PREFIX + sitesJson;
  const show = (file: SitesFile) => {
    const header = refreshedHeader(file, refresh);
    // A file without a bar after a stored copy with one: the root removed
    // its bar, so the stored links give way to the built ones.
    if (refresh.bar && !header.network && stored?.network)
      header.network = { links: context.built.links ?? [] };
    if (header.network || header.sites) context.apply(header);
  };

  let stored: SitesFile | null = null;
  try {
    const text = context.storage?.getItem(key);
    if (text) stored = readSitesFile(JSON.parse(text), sitesJson);
  } catch {
    // Unreadable storage or a damaged copy: the fetch decides.
  }
  if (stored) show(stored);

  const kept = (why: string): RefreshResult => {
    context.debug(
      `docyard: ${sitesJson} ${why}; the family's menu and bar links stay as shown`,
    );
    return "kept";
  };
  const cleared = (why: string): RefreshResult => {
    context.debug(
      `docyard: ${sitesJson} ${why}; the family's menu and bar links are as built`,
    );
    try {
      context.storage?.removeItem(key);
    } catch {
      // Storage blocked: nothing was stored either.
    }
    if (stored) {
      const built: { network?: NetworkBar; sites?: SiteLink[] } = {};
      if (refresh.bar) built.network = { links: context.built.links ?? [] };
      if (refresh.menu) built.sites = context.built.sites ?? [];
      context.apply(built);
    }
    return "cleared";
  };

  let response: Awaited<ReturnType<RefreshContext["fetch"]>>;
  try {
    response = await context.fetch(sitesJson, {
      headers: { Accept: "application/json" },
    });
  } catch (err) {
    return kept(`could not be fetched (${String(err)})`);
  }
  if (response.url && !sameOrigin(response.url, context.page))
    return cleared(`was redirected to ${response.url}, another origin`);
  if (!response.ok) {
    return GONE.has(response.status)
      ? cleared(`answered ${response.status}`)
      : kept(`answered ${response.status}`);
  }
  let data: unknown;
  try {
    data = await response.json();
  } catch (err) {
    if (err instanceof SyntaxError) return cleared("is not JSON");
    return kept(`could not be read (${String(err)})`);
  }
  const file = readSitesFile(data, sitesJson);
  if (!file)
    return cleared(
      "is not a version 1 sites.json with addresses Docyard accepts",
    );
  try {
    context.storage?.setItem(key, JSON.stringify(file));
  } catch {
    // Storage full or blocked: the file still applies to this page.
  }
  show(file);
  return "refreshed";
}
