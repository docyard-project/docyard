// A member of a family refreshes its menu of sites and its bar's links from
// the root's /sites.json after the page has hydrated, so a site added to the root
// shows on the members without a member deploy. The build-time values stay
// the content of the HTML; a file that is missing, unreadable, or of another
// version leaves them in place.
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

function readLink(value: unknown): SiteLink | null {
  if (!isObject(value) || !isString(value.label) || !isString(value.to))
    return null;
  const optional = strings(value, ["description", "icon"] as const);
  if (!optional) return null;
  return { label: value.label, to: value.to, ...optional };
}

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
      links.push({ label: link.label, to: link.to });
    }
    out.links = links;
  }
  return out;
}

/**
 * The file when it is version 1 and well formed, as a new object holding
 * only the keys the theme reads; null otherwise. Every site needs a string
 * label and to; a field present with the wrong type rejects the whole file.
 */
export function readSitesFile(data: unknown): SitesFile | null {
  if (!isObject(data) || data.version !== 1 || !Array.isArray(data.sites))
    return null;
  const sites: SiteLink[] = [];
  for (const entry of data.sites) {
    const site = readLink(entry);
    if (!site) return null;
    sites.push(site);
  }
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
  storage: Pick<Storage, "getItem" | "setItem"> | null;
  fetch: (
    address: string,
    init: { headers: Record<string, string> },
  ) => Promise<{ ok: boolean; status: number; json(): Promise<unknown> }>;
  /** Puts the keys refreshedHeader gives into the app config. */
  apply: (header: { network?: NetworkBar; sites?: SiteLink[] }) => void;
  /** One line at debug level when the fetch gives no readable file. */
  debug: (message: string) => void;
}

/**
 * What a refresh did: "skipped" when the site has nothing to refresh or the
 * file lies on another origin, "kept" when the fetch gave no readable file
 * (a stored copy may still have been applied), "refreshed" when it did.
 */
export type RefreshResult = "skipped" | "kept" | "refreshed";

/**
 * Refreshes the family's header from the root's sites.json: applies the
 * copy stored by an earlier visit, then fetches the file and, when it is
 * readable, stores and applies it. Storage errors are ignored; a failed
 * fetch keeps what is shown and logs one debug line.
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
    if (header.network || header.sites) context.apply(header);
  };

  let stored: SitesFile | null = null;
  try {
    const text = context.storage?.getItem(key);
    if (text) stored = readSitesFile(JSON.parse(text));
  } catch {
    // Unreadable storage or a damaged copy: the fetch decides.
  }
  if (stored) show(stored);

  let file: SitesFile | null;
  try {
    const response = await context.fetch(sitesJson, {
      headers: { Accept: "application/json" },
    });
    if (!response.ok) {
      context.debug(
        `docyard: ${sitesJson} answered ${response.status}; the family's menu and bar stay as built`,
      );
      return "kept";
    }
    file = readSitesFile(await response.json());
  } catch (err) {
    context.debug(
      `docyard: ${sitesJson} could not be read (${String(err)}); the family's menu and bar stay as built`,
    );
    return "kept";
  }
  if (!file) {
    context.debug(
      `docyard: ${sitesJson} is not a version 1 sites.json; the family's menu and bar stay as built`,
    );
    return "kept";
  }
  try {
    context.storage?.setItem(key, JSON.stringify(file));
  } catch {
    // Storage full or blocked: the file still applies to this page.
  }
  show(file);
  return "refreshed";
}
