import type {
  DocyardFile,
  DocyardItem,
  DocyardKind,
} from "../types/docyard-api";
import { idSlug } from "./apiId";
import {
  apiIndexHref,
  apiRoot,
  apiSlugLinkHref,
  type ApiMount,
} from "./apiRoute";

/**
 * Sidebar tree of one API, as flat rows to keep the page payload small:
 * `[depth, name, slug]` in file order, depth 0 being the root's children and
 * the slug the item's id segments below the API joined by "/".
 */
export type ApiTreeRow = [depth: number, name: string, slug: string];

/** A node of the navigation tree (the shape the sidebar components read). */
export interface ApiNavNode {
  title: string;
  path: string;
  /** False on a group whose own page is its "Overview" child. */
  page?: boolean;
  /** True when the title is a code symbol, which the sidebar sets as code. */
  code?: boolean;
  /**
   * True on a link to a place on a page (an item without a page of its own,
   * see apiSlugLinkHref): the link is the current one only when the address's
   * fragment is that place, not anywhere on the page.
   */
  exactHash?: boolean;
  children?: ApiNavNode[];
  [key: string]: unknown;
}

/** Kinds whose members are listed under them in the sidebar. */
const EXPANDABLE: ReadonlySet<DocyardKind> = new Set<DocyardKind>([
  "module",
  "namespace",
  "class",
  "struct",
  "enum",
  "interface",
  "trait",
]);

/**
 * Whether an item is listed in the sidebar and the search: not private, not
 * inherited from another type (the base's own entry lists it), and not
 * generated, except for the implicit modules that hold other items.
 */
export function isListed(item: DocyardItem): boolean {
  if (item.visibility === "private" || item.visibility === "internal")
    return false;
  if (item.inheritedFrom) return false;
  if (item.synthesized)
    return item.kind === "module" || item.kind === "namespace";
  return true;
}

/** The tree rows of a file. A listed item hangs under listed ancestors only. */
export function buildApiTreeRows(file: DocyardFile): ApiTreeRow[] {
  const byId = new Map(file.items.map((it) => [it.id, it]));
  const rows: ApiTreeRow[] = [];
  const included = new Set<string>([file.root]);
  const depthOf = new Map<string, number>([[file.root, -1]]);
  for (const item of file.items) {
    if (item.id === file.root || !item.parent) continue;
    const parent = byId.get(item.parent);
    if (!parent || !included.has(parent.id)) continue;
    if (parent.id !== file.root && !EXPANDABLE.has(parent.kind)) continue;
    if (!isListed(item)) continue;
    included.add(item.id);
    const depth = (depthOf.get(parent.id) ?? -1) + 1;
    depthOf.set(item.id, depth);
    rows.push([depth, item.name, idSlug(item.id).join("/")]);
  }
  return rows;
}

/**
 * Nest the rows below the root node of the API at `mount`. A node with
 * children is a group and its own page is reachable through a same-path
 * "Overview" child (the navigation component renders groups as toggles only).
 */
export function nestApiTree(
  mount: ApiMount,
  title: string,
  rows: readonly ApiTreeRow[],
): ApiNavNode {
  const root: ApiNavNode = { title, path: apiIndexHref(mount), children: [] };
  // An API titled with its own name is a package name.
  if (title === mount.name) root.code = true;
  const stack: ApiNavNode[] = [root];
  for (const [depth, name, slug] of rows) {
    const path =
      slug === ""
        ? apiIndexHref(mount)
        : apiSlugLinkHref(mount, slug.split("/"));
    const node: ApiNavNode = { title: name, path, code: true };
    if (path.includes("#")) node.exactHash = true;
    // A row deeper than its predecessor's children opens a group.
    const parent = stack[Math.min(depth, stack.length - 1)]!;
    (parent.children ??= []).push(node);
    stack.length = Math.min(depth + 1, stack.length);
    stack[depth + 1] = node;
  }
  const withOverview = (node: ApiNavNode): ApiNavNode => {
    if (!node.children?.length) {
      const { children: _children, ...leaf } = node;
      return leaf;
    }
    return {
      ...node,
      page: false,
      children: [
        {
          title: "Overview",
          path: node.path,
          ...(node.exactHash ? { exactHash: true } : {}),
        },
        ...node.children.map(withOverview),
      ],
    };
  };
  return withOverview(root);
}

/** An API of the sidebar: where its link leads and its display title. */
export interface ApiNavLink {
  /** The API's own pages; for a versioned API, its latest version. */
  mount: ApiMount;
  title: string;
}

/**
 * The navigation nodes of every API: the API of the current page nested in
 * the page's own version (when its rows are known), the others as one link
 * each.
 */
export function buildApiNavNodes(
  apis: readonly ApiNavLink[],
  current: ApiMount | null,
  rows: readonly ApiTreeRow[] | null,
): ApiNavNode[] {
  return apis.map((api) => {
    const isCurrent =
      current !== null &&
      api.mount.name === current.name &&
      api.mount.site === current.site;
    if (isCurrent && rows) return nestApiTree(current, api.title, rows);
    const link: ApiNavNode = {
      title: api.title,
      path: apiIndexHref(api.mount),
    };
    if (api.title === api.mount.name) link.code = true;
    return link;
  });
}

/** A path without its trailing slash ("/" stays as it is). */
function trimSlash(path: string): string {
  return path.length > 1 ? path.replace(/\/+$/, "") : path;
}

function containsRoute(node: ApiNavNode, routePath: string): boolean {
  const path = trimSlash(node.path);
  if (path === routePath) return true;
  if (routePath.startsWith(`${path}/`)) return true;
  return (node.children ?? []).some((child) => containsRoute(child, routePath));
}

/**
 * Mark the groups that hold the current page with `aria-current="true"` (the
 * link of the page itself is marked "page" by the sidebar), so the chain from
 * the API to the current item is exposed to assistive technology.
 */
export function markApiAncestors(
  nodes: ApiNavNode[],
  routePath: string,
): ApiNavNode[] {
  const current = trimSlash(routePath);
  return nodes.map((node) => {
    if (!node.children?.length) return node;
    const children = markApiAncestors(node.children, current);
    return containsRoute(node, current)
      ? { ...node, "aria-current": "true", children }
      : { ...node, children };
  });
}

/**
 * Attach the API nodes as children of a hand-written page at `apiPath` (an
 * overview linking to the reference; `/<site>/api` in a past site version),
 * or append them as sections when there is none.
 */
export function mergeApiNav<
  T extends { title?: string; path?: string; children?: T[] },
>(nav: T[], apiNodes: ApiNavNode[], apiPath = "/api"): T[] {
  if (!apiNodes.length) return nav;
  const parent = nav.find((item) => item.path === apiPath);
  if (!parent) return [...nav, ...(apiNodes as unknown as T[])];
  return nav.map((item) =>
    item === parent
      ? {
          ...item,
          // A folder of hand-written pages takes its title from its name.
          ...(item.title === "Api" ? { title: "API" } : {}),
          children: [...(item.children ?? []), ...(apiNodes as unknown as T[])],
        }
      : item,
  );
}

/**
 * Previous/next candidates restricted to the API (and version) at `mount`,
 * so a page's neighbors never lie in another API, another version, or the
 * hand-written pages. Outside an API (`mount` null) the list is returned
 * unchanged.
 */
export function restrictToApi<T extends { path: string }>(
  flat: T[],
  mount: ApiMount | null,
): T[] {
  if (!mount) return flat;
  const base = apiRoot(mount);
  return flat.filter(
    (entry) => entry.path === base || entry.path.startsWith(`${base}/`),
  );
}
