import { apiCatalog, type ApiManifest } from "./apiFile";
import { API_PREFIX, apiRoot, parseApiRoute } from "./apiRoute";

/** One entry of a breadcrumb trail. `to` is absent for entries that are not
 * links (the current page, or a section without a page of its own). */
export type Crumb = {
  label: string;
  to?: string;
  current?: boolean;
};

/** The parts of a navigation node the trail reads. */
export type BreadcrumbNavNode = {
  title?: string;
  path?: string;
  page?: boolean;
  children?: BreadcrumbNavNode[];
};

export type BreadcrumbOptions = {
  /** Label of the first crumb, which links to the site home. */
  homeLabel: string;
  /** Label for the current page, preferred over its navigation title. */
  currentTitle?: string;
  /** How to label a path segment that has no navigation entry. "title"
   * (default) title-cases the slug; "identifier" reads the segment as an API
   * item id segment: percent-escapes decoded and a "~tag" disambiguator
   * removed, so the label is the item's own name. */
  fallback?: "title" | "identifier";
  /** Labels for paths that have no navigation entry (such as the prefix of a
   * route family), used before the fallback. */
  labels?: Record<string, string>;
  /** Labels for paths that win over their navigation titles and over
   * `currentTitle`. */
  overrides?: Record<string, string>;
  /** Link segments that have no navigation entry. Off by default, since
   * such a segment need not have a page; on for route families where every
   * prefix is a page (generated API reference). A function decides per path
   * prefix, for families where only some prefixes are pages. */
  linkUnknown?: boolean | ((prefix: string) => boolean);
  /** The URL of the page at a path prefix, when it differs from the prefix
   * (a version index that keeps its trailing slash, a path that redirects).
   * By default a crumb links its prefix. */
  href?: (prefix: string) => string;
};

/** "getting-started" -> "Getting Started". */
export function titleCaseSlug(segment: string): string {
  let text = segment;
  try {
    text = decodeURIComponent(segment);
  } catch {
    // Keep the raw segment when it is not valid percent-encoding.
  }
  return text
    .split(/[-_\s]+/)
    .filter(Boolean)
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(" ");
}

/** An API id segment as the name it was escaped from: "caf%C3%A9~2" -> "café". */
export function identifierLabel(segment: string): string {
  const name = segment.replace(/~[a-z0-9]+$/, "");
  try {
    return decodeURIComponent(name);
  } catch {
    return name;
  }
}

function normalizePath(path: string): string {
  const clean = path.split(/[?#]/)[0] ?? "";
  const trimmed = clean.replace(/\/+$/, "");
  return trimmed === "" ? "/" : trimmed;
}

type NavEntry = { title: string; hasPage: boolean };

/** Every navigation path with its title and whether it has a page. A section
 * and its own index page share one path: the first title seen (the
 * section's, as it is visited before its children) wins, and the path has a
 * page when any node at it does. */
function indexNavigation(
  tree: BreadcrumbNavNode[],
  out = new Map<string, NavEntry>(),
): Map<string, NavEntry> {
  for (const node of tree) {
    if (node.path) {
      const path = normalizePath(node.path);
      const existing = out.get(path);
      const hasPage = node.page !== false;
      if (existing) {
        existing.hasPage ||= hasPage;
        if (!existing.title && node.title) existing.title = node.title;
      } else {
        out.set(path, { title: node.title ?? "", hasPage });
      }
    }
    if (node.children?.length) indexNavigation(node.children, out);
  }
  return out;
}

/**
 * The breadcrumb trail for `path`: the site home first, then one crumb per
 * path segment, labeled with the navigation tree's titles. The last crumb is
 * the current page and is never a link.
 */
export function buildBreadcrumbTrail(
  path: string,
  tree: BreadcrumbNavNode[],
  options: BreadcrumbOptions,
): Crumb[] {
  const target = normalizePath(path);
  if (target === "/") {
    return [{ label: options.homeLabel, current: true }];
  }
  const nav = indexNavigation(tree);
  const segments = target.split("/").filter(Boolean);
  const trail: Crumb[] = [{ label: options.homeLabel, to: "/" }];
  segments.forEach((segment, index) => {
    const prefix = "/" + segments.slice(0, index + 1).join("/");
    const entry = nav.get(prefix);
    const isLast = index === segments.length - 1;
    const fallback =
      options.fallback === "identifier"
        ? identifierLabel(segment)
        : titleCaseSlug(segment);
    const label =
      options.overrides?.[prefix] ||
      (isLast && options.currentTitle) ||
      entry?.title ||
      options.labels?.[prefix] ||
      fallback;
    if (isLast) {
      trail.push({ label, current: true });
      return;
    }
    const unknownLinkable =
      typeof options.linkUnknown === "function"
        ? options.linkUnknown(prefix)
        : Boolean(options.linkUnknown);
    const linkable = entry ? entry.hasPage : unknownLinkable;
    const to = options.href ? options.href(prefix) : prefix;
    trail.push(linkable ? { label, to } : { label });
  });
  return trail;
}

/**
 * The trail options of a generated API page (/api/…, and /<site>/api/… in a
 * past site version), or null for a path outside the APIs. Below the API
 * every path prefix is a page and the segments are item id segments, so a
 * segment the navigation does not list is read as the item's name
 * (title-casing would misspell it). The navigation names the APIs and the
 * items it lists; the bare API prefix is not a page of its own. The
 * qualified title a page gives itself repeats the ancestors, so below the
 * API only the item's own name labels the last crumb. A crumb links its
 * prefix's canonical path: a version's index keeps its trailing slash, and a
 * versioned API's own path leads to its latest version.
 *
 * The navigation titles a version's root with the API's title, so a
 * versioned API's own crumb takes the API's title and its version crumb the
 * version's slug: "API reference / Package / v1.4 / Queue / put".
 */
export function apiBreadcrumbOptions(
  path: string,
  manifest: ApiManifest,
  homeLabel: string,
  title?: string,
): BreadcrumbOptions | null {
  const catalog = apiCatalog(manifest);
  const route = parseApiRoute(path, catalog);
  if (!route) return null;
  const mount = route.mount;
  // The bare /api route (`/<site>/api`) is the prefix itself.
  const apiPrefix = mount
    ? `${mount.site ? `/${mount.site}` : ""}${API_PREFIX}`
    : route.path;
  const overrides: Record<string, string> = {};
  if (mount?.version) {
    const api = manifest.apis.find((a) => a.name === mount.name);
    overrides[apiRoot({ ...mount, version: null })] = api?.title ?? mount.name;
    overrides[apiRoot(mount)] = mount.version;
  }
  const apiPath = (prefix: string): string | null => {
    const parsed = parseApiRoute(prefix, catalog);
    return parsed?.mount ? parsed.path : null;
  };
  return {
    homeLabel,
    currentTitle: route.slug.length > 0 ? undefined : title,
    fallback: "identifier",
    labels: { [apiPrefix]: "API reference" },
    overrides,
    linkUnknown: (prefix) => apiPath(prefix) !== null,
    href: (prefix) => apiPath(prefix) ?? prefix,
  };
}
