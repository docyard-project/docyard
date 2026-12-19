import { withoutBase } from "ufo";
import { addressSegment, canonicalSlug, idSlug } from "./apiId";

/** Where every generated API of the current site version lives. */
export const API_PREFIX = "/api";

/** One version of a versioned API (an entry of `<name>.versions.json`). */
export interface ApiVersion {
  /** The URL segment ("v2.0", or a branch name with "/" written as "-"). */
  slug: string;
  /** The release or branch as the source writes it ("v2.0.3", "feature/x"). */
  version: string;
  /** True for a branch. */
  unreleased: boolean;
  /** True for a pre-release (a release candidate, a beta). */
  prerelease?: boolean;
}

/** The versions of a versioned API: releases newest first, then branches. */
export interface ApiVersions {
  /** Slug of the version the API's own URL leads to. */
  latest: string;
  versions: ApiVersion[];
}

/**
 * Where the pages of one extracted file live: an API of the current site
 * version (`version` set when the API is versioned), or an API of a past site
 * version (`site` set; those are never versioned).
 */
export interface ApiMount {
  name: string;
  version: string | null;
  site: string | null;
}

/** What route parsing needs to know about the site's APIs. */
export interface ApiCatalog {
  /** The version lists of the versioned APIs of the current site version. */
  versions: Readonly<Record<string, ApiVersions>>;
  /** The API names of the current site version (`/api/<name>/…`). */
  apis: readonly string[];
  /**
   * The API names of each past site version that has APIs, by its slug
   * (`/<slug>/api/<name>/…`).
   */
  sites: Readonly<Record<string, readonly string[]>>;
}

/** The URL of a mount's API root, without a trailing slash. */
export function apiRoot(mount: ApiMount): string {
  const site = mount.site ? `/${mount.site}` : "";
  const version = mount.version ? `/${mount.version}` : "";
  return `${site}${API_PREFIX}/${mount.name}${version}`;
}

// The prerenderer writes a page whose route ends in "/index" as
// `<parent>/index.html`, the file of a version's index, and Cloudflare's
// static assets serve that file at "<parent>/" only. Such a page's address
// ends in "/index/" instead, which every host serves from
// `<parent>/index/index.html`.
function pageAddress(path: string): string {
  return path.endsWith("/index") ? `${path}/` : path;
}

/**
 * The URL of an API's index page. A version's index keeps its trailing slash,
 * so a static build writes `v2.0/index.html` rather than a file named `v2.0`.
 */
export function apiIndexHref(mount: ApiMount): string {
  return mount.version ? `${apiRoot(mount)}/` : pageAddress(apiRoot(mount));
}

/** URL of the item `id` in the API at `mount`. */
export function apiIdHref(mount: ApiMount, id: string): string {
  return apiSlugHref(mount, idSlug(id));
}

/**
 * URL of the item whose id segments below the API root are `slug`, each
 * spelled as `addressSegment` spells it. A page named index ends in a slash.
 */
export function apiSlugHref(mount: ApiMount, slug: readonly string[]): string {
  return slug.length === 0
    ? apiIndexHref(mount)
    : pageAddress(`${apiRoot(mount)}/${slug.map(addressSegment).join("/")}`);
}

// Nitro's prerenderer decodes a route with decodeURI and requests encodeURI
// of that. decodeURI keeps the escape of a reserved character, whose "%"
// encodeURI then escapes again ("%3A" becomes "%253A"), and decodes an
// escaped "." or "~" (unreserved) to the character itself.
//
// These escapes stand for characters that a request path may hold as
// themselves ("$ & + , : ; = @"): encodeURI keeps each, and the page reads
// one as its escape (see normalizeSegment). A route spells them as
// characters, and the file is named so, which is the name a static host
// looks up for the address a link spells with the escape.
const SPELLED_IN_ROUTE = /%(?:24|26|2[bBcC]|3[aAbBdD]|40)/g;

// The escapes no route can carry: "#" and "?" as characters end the path,
// "/" separates its segments, "." splits a segment (a dotted form such as
// `Widget.name`), and "~" starts a tag suffix (see canonicalSlug). The
// prerenderer cannot request a page whose address holds one, so no build
// writes the page; a server's router gives the page the path with such an
// escape decoded, so the page redirects a request for it (apiRedirect).
const NO_ROUTE = /%(?:23|2[eEfF]|3[fF]|7[eE])/;

// The characters Windows forbids in a file name, as an address spells them:
// `"`, "*", ":", "<", ">", "\\", and "|" ("/" and "?" are in NO_ROUTE).
// The prerenderer cannot write the file of a page whose address holds one.
const WINDOWS_FORBIDDEN = /%(?:22|2[aA]|3[aAcCeE]|5[cC]|7[cC])|\*/;

/**
 * The file names a build can write: any but "/" (`posix`), or none with a
 * character Windows forbids (`windows`). The docyard command passes
 * "windows" in DOCYARD_FILE_NAMES when it builds on Windows.
 */
export type FileNames = "posix" | "windows";

// The app and the server bundle get DOCYARD_FILE_NAMES compiled in (see
// nuxt.config.ts); code that runs in the build itself reads the variable.
declare const __DOCYARD_FILE_NAMES__: string | undefined;
const fileNamesSetting =
  typeof __DOCYARD_FILE_NAMES__ !== "undefined"
    ? __DOCYARD_FILE_NAMES__
    : typeof process !== "undefined"
      ? process.env.DOCYARD_FILE_NAMES
      : undefined;

/** The file names of the running build (see FileNames). */
export const BUILD_FILE_NAMES: FileNames =
  fileNamesSetting === "windows" ? "windows" : "posix";

// Whether no build with `names` has the page of an item whose address
// segment (or address) is `segment`.
function withoutPage(segment: string, names: FileNames): boolean {
  return (
    NO_ROUTE.test(segment) ||
    (names === "windows" && WINDOWS_FORBIDDEN.test(segment))
  );
}

/**
 * The route the prerenderer is given for the page at `address`, so that it
 * requests the page and writes the file a static host serves at `address`:
 * each escape of SPELLED_IN_ROUTE as its character. Null when the build has
 * no such page (see hasApiPage).
 */
export function prerenderRoute(
  address: string,
  names: FileNames = BUILD_FILE_NAMES,
): string | null {
  if (withoutPage(address, names)) return null;
  return address.replace(SPELLED_IN_ROUTE, (escape) =>
    String.fromCharCode(parseInt(escape.slice(1), 16)),
  );
}

/**
 * Whether a build has the page at `address`: not when it holds an escape no
 * route can carry (NO_ROUTE), nor, in a build that writes Windows file
 * names, a character Windows forbids in a file name.
 */
export function hasApiPage(
  address: string,
  names: FileNames = BUILD_FILE_NAMES,
): boolean {
  return !withoutPage(address, names);
}

/**
 * The anchor on the page of an item's nearest ancestor with a page that
 * shows the item whose id segments below that ancestor are `slug`: the
 * item's card (`m-<segment>`, see anchorId) for a member of the page, and
 * `m-<segment>/<segment>…` for an item further below, which the card of
 * the member it is below carries (and the OpenAPI index's row of an
 * operation, below its tag).
 */
export function cardAnchor(slug: readonly string[]): string {
  return "m-" + slug.map((segment) => segment.replace(/%/g, "_")).join("/");
}

/**
 * The address a link to the item whose id segments below the API root are
 * `slug` leads to: the item's page, as apiSlugHref gives it. A build has no
 * page for an item whose name holds a character it cannot route or write
 * (see hasApiPage), nor for the items below it; a link to one leads to its
 * place on the page of its nearest ancestor that has one (cardAnchor).
 */
export function apiSlugLinkHref(
  mount: ApiMount,
  slug: readonly string[],
  names: FileNames = BUILD_FILE_NAMES,
): string {
  const at = slug.findIndex((segment) => withoutPage(segment, names));
  if (at < 0) return apiSlugHref(mount, slug);
  return `${apiSlugHref(mount, slug.slice(0, at))}#${cardAnchor(slug.slice(at))}`;
}

/** The address a link to the item `id` leads to (see apiSlugLinkHref). */
export function apiLinkHref(
  mount: ApiMount,
  id: string,
  names: FileNames = BUILD_FILE_NAMES,
): string {
  return apiSlugLinkHref(mount, idSlug(id), names);
}

/**
 * The URL of a mount's extracted file, or of `file` (such as an OpenAPI spec)
 * beside it.
 */
export function apiFileUrl(mount: ApiMount, file?: string): string {
  const dir = mount.site
    ? `/docyard/@${mount.site}/`
    : mount.version
      ? `/docyard/${mount.name}/${mount.version}/`
      : "/docyard/";
  return dir + (file ?? `${mount.name}.docs.json`);
}

export interface ApiRoute {
  /** The API the page belongs to; null on the bare /api route. */
  mount: ApiMount | null;
  /** Canonical item slug: escaped id segments after the API root. */
  slug: string[];
  /** True when the requested path is already the canonical one. */
  canonical: boolean;
  /** The canonical path of the page. */
  path: string;
}

/**
 * Reads the API, its version, and the item slug from the still-encoded
 * request path (never from decoded route params, which cannot tell "%2E" from
 * a separator) and normalizes it: empty segments are dropped, dotted segments
 * (such as `Widget.name`) are split, and percent-escapes are normalized to the
 * escaped form of `normalizeSegment`. An item has no trailing slash; a
 * version's index and a page named index have one (see apiSlugHref). A
 * versioned API's own path leads to its latest
 * version. `canonical` is false when the structure differs, so the page can
 * redirect to `path`. Returns null for a path outside the APIs, which
 * includes a path below an `api` folder that names none of that site
 * version's APIs: a hand-written page.
 */
export function parseApiRoute(
  requestPath: string,
  catalog: ApiCatalog,
): ApiRoute | null {
  const clean = requestPath.split(/[?#]/)[0] ?? "";
  const segments = clean.split("/");
  if (segments[0] !== "") return null;
  let site: string | null = null;
  let rest: string[];
  if (segments[1] === "api") {
    rest = segments.slice(2);
  } else if (
    segments[2] === "api" &&
    Object.hasOwn(catalog.sites, segments[1] ?? "")
  ) {
    site = segments[1]!;
    rest = segments.slice(3);
  } else {
    return null;
  }
  const parts = rest.filter((s) => s !== "");
  const name = parts[0] ?? "";
  if (name === "") {
    const path = `${site ? `/${site}` : ""}${API_PREFIX}`;
    return { mount: null, slug: [], canonical: rest.length === 0, path };
  }
  // Below an `api` folder, only that site version's APIs are API pages; the
  // rest are hand-written pages.
  if (!(site ? catalog.sites[site]! : catalog.apis).includes(name)) return null;
  const versions = site ? undefined : catalog.versions[name];
  if (versions && parts.length === 1) {
    const mount = { name, version: versions.latest, site };
    return { mount, slug: [], canonical: false, path: apiIndexHref(mount) };
  }
  const mount: ApiMount = { name, version: versions ? parts[1]! : null, site };
  const skip = versions ? 2 : 1;
  const { slug, canonical: slugCanonical } = canonicalSlug(parts.slice(skip));
  const path = apiSlugHref(mount, slug);
  // Only the structure decides (no empty or dotted segments, a slash after a
  // version's index or a page named index only); how a reserved character
  // is spelled differs between the server and the browser.
  const expected = path.endsWith("/") ? [...parts, ""] : parts.slice();
  const canonical =
    slugCanonical &&
    rest.length === expected.length &&
    rest.every((s, i) => (s === "") === (expected[i] === ""));
  return { mount, slug, canonical, path };
}

/**
 * The content path of a hand-written page shown at the API route `path`.
 * Content paths never end in a slash, while a version's index route does.
 */
export function apiContentPath(path: string): string {
  return path.length > 1 ? path.replace(/\/+$/, "") : path;
}

/**
 * Whether the API page shows the hand-written page at its address
 * (`apiContentPath`): above an API's index, at a path below /api that names
 * none of the site's APIs (`route` without a mount, or null), and at any page
 * of an API whose file cannot be read (`view` null).
 */
export function showsContentPage(
  route: Pick<ApiRoute, "slug"> | null,
  view: object | null | undefined,
): boolean {
  return (route?.slug.length ?? 0) === 0 || !view;
}

/**
 * The path the API page's middleware reads for the route `to`: on the
 * server, the request's own spelling (`requestUrl`, without the base path
 * `base`, which h3 removes there already), since the server's router gives
 * `to.path` decoded and so cannot tell an escaped "." or "/" from a
 * separator; elsewhere `to.path`, which keeps the escapes. The request names
 * only the first route: a redirect's target comes back to the middleware
 * with `redirectedFrom` set while the request stays the same, so the
 * target's own path is read then, or the redirect would never end.
 */
export function middlewarePath(
  to: { path: string; redirectedFrom?: unknown },
  requestUrl: string | undefined,
  base: string,
): string {
  if (!requestUrl || to.redirectedFrom) return to.path;
  return withoutBase(requestUrl.replace(/[?#].*$/, ""), base);
}

/** A redirect of the API page: where to and with which status. */
export interface ApiRedirect {
  path: string;
  /** A fragment of the target ("#m-…"): the card of an item without a page. */
  hash?: string;
  status: 301 | 302;
}

/**
 * Where the API page sends a request before reading any file, or null to
 * render it. Another form of a page goes to its canonical path, permanently
 * (see parseApiRoute). A version the API does not have goes to the latest
 * version's index, temporarily, since that version can appear later. The
 * address of an item no build has a page for (its name holds an escape no
 * route can carry) goes where links to the item lead, permanently: the item's
 * place on an ancestor's page (apiSlugLinkHref), with `hash`. The path is a
 * router path, without the site's base path. `requestPath` is spelled as the
 * request spells it, which tells an escaped "." from a separator.
 */
export function apiRedirect(
  requestPath: string,
  catalog: ApiCatalog,
): ApiRedirect | null {
  const route = parseApiRoute(requestPath, catalog);
  if (!route) return null;
  const mount = route.mount;
  // No build has the page of an item that no route can reach; its address
  // leads where links to the item lead.
  if (mount && route.slug.some((segment) => NO_ROUTE.test(segment))) {
    const [path, hash] = apiSlugLinkHref(mount, route.slug).split("#");
    return { path: path!, hash: `#${hash}`, status: 301 };
  }
  const versions = mount?.version ? catalog.versions[mount.name] : undefined;
  if (
    mount &&
    versions &&
    !versions.versions.some((v) => v.slug === mount.version)
  ) {
    const latest = { ...mount, version: versions.latest };
    return { path: apiIndexHref(latest), status: 302 };
  }
  return route.canonical ? null : { path: route.path, status: 301 };
}

/**
 * Where a page of an item the API at `mount` lacks leads: a version's index,
 * since a link from another version (the version selector keeps the item)
 * often names an item this version does not have. Null for an unversioned
 * API or a past site version's API, where the page is missing.
 */
export function missingItemRedirect(mount: ApiMount): string | null {
  return mount.version ? apiIndexHref(mount) : null;
}

/**
 * The canonical path of a page: the page itself in the latest version or an
 * unversioned API; otherwise the same item in the latest version, or the
 * latest version's index when it has no such item (`inLatest`). `id` is null
 * on an index.
 */
export function versionCanonicalPath(
  mount: ApiMount,
  versions: ApiVersions | null,
  id: string | null,
  inLatest: boolean,
): string {
  if (!mount.version || !versions || versions.latest === mount.version) {
    return id ? apiIdHref(mount, id) : apiIndexHref(mount);
  }
  return versionTargetPath(mount, versions.latest, id, inLatest);
}

/**
 * Where switching to version `target` leads: the same item when the target
 * has it (`exists`), else the target's index.
 */
export function versionTargetPath(
  mount: ApiMount,
  target: string,
  id: string | null,
  exists: boolean,
): string {
  const to = { ...mount, version: target };
  return id && exists ? apiIdHref(to, id) : apiIndexHref(to);
}

/**
 * Where switching to version `target` leads: the same item, or the
 * target's index from an index. The target's page redirects to its index
 * when it lacks the item (see missingItemRedirect), so switching reads no
 * file.
 */
export function versionSwitchPath(
  mount: ApiMount,
  target: string,
  id: string | null,
): string {
  return versionTargetPath(mount, target, id, true);
}

/** The label of a version in the selector. */
export function versionLabel(version: ApiVersion): {
  label: string;
  description: string;
} {
  if (version.unreleased) {
    return { label: version.version, description: "unreleased" };
  }
  const label = version.prerelease
    ? `${version.slug} · pre-release`
    : version.slug;
  return { label, description: version.version };
}

/**
 * Absolute canonical URL of a page, or null when the site has no URL. The
 * site URL is the origin and `baseURL` the path the site is served under;
 * `path` is a route path, which leaves the base out. Letters outside ASCII
 * (an id keeps them as they are) are percent-encoded, as a browser would
 * request them.
 */
export function canonicalUrl(
  siteUrl: string | undefined,
  baseURL: string,
  path: string,
): string | null {
  const origin = (siteUrl ?? "").replace(/\/+$/, "");
  if (origin === "") return null;
  const base = baseURL.replace(/\/+$/, "");
  return `${origin}${base}${path.replace(/[^\x21-\x7e]/gu, encodeURIComponent)}`;
}
