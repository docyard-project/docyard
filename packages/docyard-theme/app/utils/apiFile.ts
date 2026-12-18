import { DOCYARD_SCHEMA_VERSION, type DocyardFile } from "../types/docyard-api";
import type { ApiNavLink } from "./apiNav";
import {
  API_PREFIX,
  apiIdHref,
  apiIndexHref,
  apiRoot,
  parseApiRoute,
  type ApiCatalog,
  type ApiMount,
  type ApiVersion,
  type ApiVersions,
} from "./apiRoute";

/**
 * Parse the text of a `<name>.docs.json` file. Only schema version 2 is read;
 * any other version is an error that tells the author to extract again.
 */
export function parseApiFile(text: string, label: string): DocyardFile {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch (err) {
    const reason = (err as Error).message;
    throw new Error(
      `${label} is not valid JSON: ${reason}. Extract the API again.`,
      { cause: err },
    );
  }
  const version = (value as { docyard?: unknown } | null)?.docyard;
  if (version !== DOCYARD_SCHEMA_VERSION) {
    const found = JSON.stringify(version);
    throw new Error(
      `${label} has docs schema version ${found}; this theme reads "${DOCYARD_SCHEMA_VERSION}". Extract the API again.`,
    );
  }
  return value as DocyardFile;
}

function isVersion(value: unknown): value is ApiVersion {
  const v = value as Partial<ApiVersion> | null;
  return (
    typeof v?.slug === "string" &&
    v.slug !== "" &&
    typeof v.version === "string" &&
    typeof v.unreleased === "boolean" &&
    (v.prerelease === undefined || typeof v.prerelease === "boolean")
  );
}

/** Parse the text of a `<name>.versions.json` file. */
export function parseApiVersions(
  text: string,
  label: string,
): { name: string; versions: ApiVersions } {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch (err) {
    throw new Error(`${label} is not valid JSON. Extract the API again.`, {
      cause: err,
    });
  }
  const v = value as {
    name?: unknown;
    latest?: unknown;
    versions?: unknown;
  } | null;
  if (
    typeof v?.name !== "string" ||
    typeof v.latest !== "string" ||
    !Array.isArray(v.versions) ||
    v.versions.length === 0 ||
    !v.versions.every(isVersion)
  ) {
    throw new Error(
      `${label} is not a version list (name, latest, versions). Extract the API again.`,
    );
  }
  const versions = v.versions as ApiVersion[];
  if (!versions.some((x) => x.slug === v.latest)) {
    throw new Error(
      `${label} names the latest version ${v.latest}, which is not in its list. Extract the API again.`,
    );
  }
  return { name: v.name, versions: { latest: v.latest, versions } };
}

/**
 * Every page route of an API file at `mount`: the index and one route per
 * item (the root's own route is the index). Nothing is reachable only by
 * typing its URL, so every one of them is prerendered. A version's index ends
 * in a slash, so the prerenderer writes `<version>/index.html`, and so does a
 * page named index (`index/index.html`). The prerenderer requests a route as
 * encodeURI spells its decodeURI, which keeps "%24" and escapes its "%"
 * again, so a "$" goes as itself; the crawler skips the "%24" a link spells
 * (PRERENDER_UNSAFE), so the page is prerendered once.
 */
export function apiPageRoutes(file: DocyardFile, mount: ApiMount): string[] {
  return apiPagePaths(file, mount)
    .map((path) => path.replace(/%24/g, "$"))
    .filter((route) => !PRERENDER_UNSAFE.test(route));
}

/**
 * Every page path of an API file at `mount`, the ones the prerenderer cannot
 * request (see PRERENDER_UNSAFE) included: a server renders those on request.
 */
function apiPagePaths(file: DocyardFile, mount: ApiMount): string[] {
  const paths = new Set<string>([apiIndexHref(mount)]);
  for (const item of file.items) paths.add(apiIdHref(mount, item.id));
  return [...paths];
}

// The prerenderer decodes a route and encodes it again to request it. That
// turns an escaped reserved character into one with its "%" escaped again
// ("%3A" becomes "%253A"), an escaped dot into a path separator, and an
// escaped "~" into the start of a tag suffix ("a%7Eb" becomes "a~b", item
// "a" tagged "b"), so the request never finds its item. A page whose name
// needs such an escape (an index signature such as `[key: string]`, a symbol
// key) is left out of the prerendered list; a server still renders it on
// demand.
export const PRERENDER_UNSAFE =
  /%(?:23|24|26|2[bBcCeEfF]|3[aAbBdDfF]|40|7[eE])/;

/** An API of the sidebar: its URL segment and its display title. */
export interface ApiNavEntry {
  name: string;
  title: string;
}

/** An API of the current site version, with its versions when it has any. */
export interface ApiManifestEntry extends ApiNavEntry {
  versions: ApiVersions | null;
}

/** What the theme knows about the extracted APIs without reading them. */
export interface ApiManifest {
  apis: ApiManifestEntry[];
  /** The APIs of each past site version, by its slug. */
  sites: Record<string, ApiNavEntry[]>;
}

/** An extracted file and where its pages live. */
export interface ExtractedApi {
  mount: ApiMount;
  file: DocyardFile;
}

export interface ApiPlan {
  manifest: ApiManifest;
  /**
   * Every page to prerender, a versioned API's own path (with and without
   * its slash) included: the API page redirects it to the latest version.
   */
  routes: string[];
  /**
   * The pages of the current site's APIs whose address ends in "/": the
   * index of each version of each versioned API, and each page named index.
   * The sitemap gives these addresses their slash back. A versioned API's
   * own path redirects, so it is not one of them.
   */
  directories: string[];
  /**
   * Every page of the current site's APIs, every version included, as
   * `apiIdHref` and `apiIndexHref` give it (still escaped): the pages a
   * server renders on request, which its sitemap lists. Pages the
   * prerenderer cannot request are among them; past site versions' pages
   * and a versioned API's own path, which redirects, are not.
   */
  pages: string[];
  warnings: string[];
}

/**
 * What the build makes of the extracted files: the manifest, the
 * prerender routes, and the pages for the sitemap. A version listed in
 * `<name>.versions.json` without a readable file is left out (the latest
 * becomes the first one left), and a versioned API with no readable version
 * at all is dropped.
 */
export function planApis(
  files: readonly ExtractedApi[],
  versionLists: readonly { name: string; versions: ApiVersions }[],
): ApiPlan {
  const routes: string[] = [];
  const pages: string[] = [];
  const warnings: string[] = [];
  const apis: ApiManifestEntry[] = [];
  const sites: Record<string, ApiNavEntry[]> = {};
  const titleOf = (file: DocyardFile) => file.title || file.name;
  const listed = new Set(versionLists.map((l) => l.name));

  for (const { mount, file } of files) {
    if (mount.site) {
      (sites[mount.site] ??= []).push({
        name: mount.name,
        title: titleOf(file),
      });
      routes.push(...apiPageRoutes(file, mount));
    } else if (!mount.version && !listed.has(mount.name)) {
      apis.push({ name: mount.name, title: titleOf(file), versions: null });
      routes.push(...apiPageRoutes(file, mount));
      pages.push(...apiPagePaths(file, mount));
    }
  }

  for (const { name, versions } of versionLists) {
    const byVersion = new Map(
      files
        .filter((f) => !f.mount.site && f.mount.name === name)
        .map((f) => [f.mount.version, f.file]),
    );
    const kept = versions.versions.filter((v) => byVersion.has(v.slug));
    const missing = versions.versions.filter((v) => !byVersion.has(v.slug));
    if (kept.length === 0) {
      warnings.push(`API ${name} has no readable version; extract it again.`);
      continue;
    }
    if (missing.length) {
      warnings.push(
        `API ${name} leaves out versions without a readable file: ${missing
          .map((v) => v.slug)
          .join(", ")}.`,
      );
    }
    // Same rule as the command: the newest release, then the newest
    // pre-release, then the first branch.
    const latest = kept.some((v) => v.slug === versions.latest)
      ? versions.latest
      : (
          kept.find((v) => !v.unreleased && !v.prerelease) ??
          kept.find((v) => !v.unreleased) ??
          kept[0]!
        ).slug;
    apis.push({
      name,
      title: titleOf(byVersion.get(latest)!),
      versions: { latest, versions: kept },
    });
    for (const v of kept) {
      const mount = { name, version: v.slug, site: null };
      routes.push(...apiPageRoutes(byVersion.get(v.slug)!, mount));
      pages.push(...apiPagePaths(byVersion.get(v.slug)!, mount));
    }
    const own = apiRoot({ name, version: null, site: null });
    routes.push(own, `${own}/`);
  }

  apis.sort((a, b) => a.name.localeCompare(b.name));
  const directories = pages.filter((path) => path.endsWith("/"));
  return { manifest: { apis, sites }, routes, directories, pages, warnings };
}

/** The route-parsing view of a manifest. */
export function apiCatalog(manifest: ApiManifest): ApiCatalog {
  const versions: Record<string, ApiVersions> = {};
  for (const api of manifest.apis) {
    if (api.versions) versions[api.name] = api.versions;
  }
  const sites = Object.fromEntries(
    Object.entries(manifest.sites).map(([site, apis]) => [
      site,
      apis.map((a) => a.name),
    ]),
  );
  return { versions, apis: manifest.apis.map((a) => a.name), sites };
}

/**
 * The API (and version) a route path belongs to, or null when the path is
 * outside the APIs or names an API or version the site does not have.
 */
export function apiMountOfPath(
  path: string,
  manifest: ApiManifest,
): ApiMount | null {
  const mount = parseApiRoute(path, apiCatalog(manifest))?.mount;
  if (!mount) return null;
  if (mount.site) {
    const apis = manifest.sites[mount.site] ?? [];
    return apis.some((a) => a.name === mount.name) ? mount : null;
  }
  const api = manifest.apis.find((a) => a.name === mount.name);
  if (!api) return null;
  if (mount.version === null) return mount;
  return api.versions?.versions.some((v) => v.slug === mount.version)
    ? mount
    : null;
}

/** A route of the API page in a past site version. */
export interface SiteApiPage {
  name: string;
  path: string;
}

/**
 * The router routes of the API pages of past site versions
 * (`/<site>/api/<name>/…`), one per API of each site version. A pattern such
 * as `/:site/api/…` would also take the hand-written pages of a site
 * version's `api` folder, which the content page renders.
 */
export function siteApiPages(
  sites: Readonly<Record<string, readonly ApiNavEntry[]>>,
): SiteApiPage[] {
  // In a static segment of a router path only a backslash and ":" mean more
  // than themselves.
  const literal = (s: string) => s.replace(/[\\:]/g, "\\$&");
  return Object.entries(sites).flatMap(([site, apis]) =>
    apis.map(({ name }) => ({
      name: `docyard-site-api-${site}-${name}`,
      path: `/${literal(site)}${API_PREFIX}/${literal(name)}/:slug(.*)*`,
    })),
  );
}

/**
 * Whether the static search index covers the page at `path`: every page
 * except the API pages of past site versions and of any version of an API
 * other than its latest, which repeat what the latest pages say.
 */
export function inSearchIndex(path: string, manifest: ApiManifest): boolean {
  const mount = apiMountOfPath(path, manifest);
  if (!mount) return true;
  if (mount.site) return false;
  const api = manifest.apis.find((a) => a.name === mount.name);
  return !api?.versions || api.versions.latest === mount.version;
}

/**
 * Where an API page leads in another site version (`site`, or null for the
 * current one): that API's index there (on the current site, a versioned
 * API's latest version), since the same item often does not exist in
 * another site version; that site version's home when it lacks the API.
 * Null for a path outside the APIs, which the caller maps as any other page.
 */
export function siteSwitchPath(
  path: string,
  site: string | null,
  manifest: ApiManifest,
): string | null {
  const mount = apiMountOfPath(path, manifest);
  if (!mount) return null;
  if (site) {
    const has = manifest.sites[site]?.some((a) => a.name === mount.name);
    return has
      ? apiIndexHref({ name: mount.name, version: null, site })
      : `/${site}`;
  }
  const api = manifest.apis.find((a) => a.name === mount.name);
  if (!api) return "/";
  const version = api.versions?.latest ?? null;
  return apiIndexHref({ name: mount.name, version, site: null });
}

/**
 * Where the archived banner of the page at `path` in the past site version
 * `slug` leads: the same page of the current site version, or, from an API
 * page, the API's index there (see siteSwitchPath).
 */
export function latestSitePath(
  path: string,
  slug: string,
  manifest: ApiManifest,
): string {
  return (
    siteSwitchPath(path, null, manifest) ??
    (path.slice(`/${slug}`.length) || "/")
  );
}

/**
 * The APIs of a site version (`site`, or null for the current one) as the
 * sidebar and the search link them: a versioned API at its latest version.
 */
export function apiNavLinks(
  manifest: ApiManifest,
  site: string | null,
): ApiNavLink[] {
  if (site) {
    return (manifest.sites[site] ?? []).map(({ name, title }) => ({
      mount: { name, version: null, site },
      title,
    }));
  }
  return manifest.apis.map(({ name, title, versions }) => ({
    mount: { name, version: versions?.latest ?? null, site: null },
    title,
  }));
}
