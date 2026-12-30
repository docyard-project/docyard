/**
 * One labeled group of top-level sidebar entries, as configured under
 * `header.sidebarSections` in app config. `paths` lists top-level navigation
 * paths in display order; the special path "/" adds a Home entry linking to
 * the landing page (which the injected navigation tree otherwise omits).
 */
export type SidebarSectionConfig = {
  label?: string;
  paths: string[];
};

export type SidebarNavItem = {
  title?: string;
  path?: string;
  icon?: string;
  children?: SidebarNavItem[];
  [key: string]: unknown;
};

export type SidebarSection<T extends SidebarNavItem> = {
  label?: string;
  /** True when the label is a code symbol, set as inline code. */
  code?: boolean;
  /** Address of the page the section belongs to, on a code symbol's section. */
  path?: string;
  items: T[];
};

export type SidebarHomeItem = {
  title: string;
  icon: string;
};

const DEFAULT_HOME: SidebarHomeItem = { title: "Home", icon: "i-lucide-house" };

/**
 * Split a flat list of top-level navigation items into the configured
 * sections. Items appear in the order their paths are listed; a path that
 * matches no item is skipped, and a section left with no items is dropped.
 * Items no section lists keep their original order and fall into a trailing
 * section without a label. With no sections configured, the result is a
 * single unlabeled section holding the input as given, so callers can render
 * the unconfigured case exactly as before.
 */
export function groupSidebarSections<T extends SidebarNavItem>(
  items: T[],
  sections: SidebarSectionConfig[] | undefined,
  home: SidebarHomeItem = DEFAULT_HOME,
): SidebarSection<T>[] {
  if (!sections?.length) return [{ items }];

  const byPath = new Map<string, T>();
  for (const item of items) {
    if (item.path && !byPath.has(item.path)) byPath.set(item.path, item);
  }

  const used = new Set<T>();
  const result: SidebarSection<T>[] = [];
  for (const section of sections) {
    const sectionItems: T[] = [];
    for (const path of section.paths ?? []) {
      if (path === "/" && !byPath.has("/")) {
        sectionItems.push({
          title: home.title,
          path: "/",
          icon: home.icon,
        } as T);
        continue;
      }
      const item = byPath.get(path);
      if (!item || used.has(item)) continue;
      used.add(item);
      sectionItems.push(item);
    }
    if (sectionItems.length)
      result.push({ label: section.label || undefined, items: sectionItems });
  }

  const rest = items.filter((item) => !used.has(item));
  if (rest.length) result.push({ items: rest });
  return result;
}

export type FlatNavLink = { title: string; path: string };

/**
 * Flatten navigation items into their visible, top-to-bottom reading order.
 * A directory node without its own page (page === false) is only a grouping
 * wrapper: it adds no stop of its own, since its first descendant (visited by
 * the recursion anyway) is the actual destination.
 */
export function flattenNavigation(
  items: (SidebarNavItem & { page?: unknown })[],
): FlatNavLink[] {
  const out: FlatNavLink[] = [];
  for (const item of items) {
    if (item.page !== false && item.path) {
      out.push({ title: item.title ?? "", path: item.path });
    }
    if (item.children?.length) out.push(...flattenNavigation(item.children));
  }
  return out;
}

/**
 * Flatten grouped sidebar sections into one reading order: each section's
 * items top to bottom, sections in display order. This is the order the
 * previous/next links follow.
 */
export function flattenSidebarSections<T extends SidebarNavItem>(
  sections: SidebarSection<T>[],
): FlatNavLink[] {
  return flattenNavigation(sections.flatMap((section) => section.items));
}

/**
 * Whether `item` is the page at `routePath` or contains it: the route equals
 * the item's path, sits below it (`/blog` contains `/blog/post`), or matches
 * any descendant. The root path "/" contains only itself. An item whose path
 * names a place on a page (an API item without a page of its own, such as
 * `/api/pkg#m-a_2Eb`) is the route only at that place: `hash` is the
 * route's fragment, and trailing slashes of the paths are ignored.
 */
export function navItemContainsRoute(
  item: SidebarNavItem,
  routePath: string,
  hash = "",
): boolean {
  if (item.path?.includes("#")) {
    if (placeKey(item.path) === normalizeRoutePath(routePath) + hash)
      return true;
  } else if (item.path) {
    if (item.path === routePath) return true;
    if (item.path !== "/" && routePath.startsWith(`${item.path}/`)) return true;
  }
  return (item.children ?? []).some((child) =>
    navItemContainsRoute(child, routePath, hash),
  );
}

/**
 * Copy the tree with `defaultOpen` set on every group (an item with
 * children): true when the group contains the current route, false
 * otherwise. Leaves are returned unchanged.
 */
export function markOpenGroups<T extends SidebarNavItem>(
  items: T[],
  routePath: string,
  hash = "",
): T[] {
  return items.map((item) => {
    if (!item.children?.length) return item;
    return {
      ...item,
      defaultOpen: navItemContainsRoute(item, routePath, hash),
      children: markOpenGroups(item.children, routePath, hash),
    };
  });
}

/**
 * Paths of the groups at any depth that contain the route, joined into one
 * string. It changes only when the set of open groups changes, so it can key
 * a navigation list that must reopen when the reader moves to another group.
 */
export function openGroupSignature(
  items: SidebarNavItem[],
  routePath: string,
  hash = "",
): string {
  const open: string[] = [];
  const walk = (nodes: SidebarNavItem[]) => {
    for (const node of nodes) {
      if (!node.children?.length) continue;
      if (navItemContainsRoute(node, routePath, hash)) {
        open.push(node.path ?? "");
      }
      walk(node.children);
    }
  };
  walk(items);
  return open.join("|");
}

/**
 * Navigation tree for the search palette's default listing, mirroring the
 * sidebar. The palette shows one group per top-level node with children, so
 * each labeled section becomes a node holding its top-level pages (and the
 * Home entry), with a synthetic `section:` path as the group id. Groups
 * nested in a section (a blog, a set of papers) follow as their own nodes,
 * in sidebar order. An unlabeled section (such as the one holding Home)
 * gets an empty title, which the palette renders without a group heading.
 */
export function buildSearchNavigation<T extends SidebarNavItem>(
  sections: SidebarSection<T>[],
): SidebarNavItem[] {
  const groups: SidebarNavItem[] = [];
  const nested: SidebarNavItem[] = [];
  sections.forEach((section, index) => {
    const pages: SidebarNavItem[] = [];
    for (const item of section.items) {
      if (item.children?.length) nested.push(item);
      else pages.push(item);
    }
    if (pages.length) {
      groups.push({
        title: section.label ?? "",
        path: `section:${section.label ?? index}`,
        children: pages,
      });
    }
  });
  return [...groups, ...nested];
}

type SearchSection = { id: string; title: string; level: number };

/**
 * Move a page's top-level heading section down to level 2 when it repeats
 * the page's own title section. A page whose body opens with an h1 equal to
 * its title (a converted notebook, for instance) otherwise yields two
 * level-1 sections with the same title, and the palette's default listing,
 * which shows only level 1, lists that page twice. The demoted section stays
 * searchable by its text.
 */
export function demoteRepeatedTitleSections<T extends SearchSection>(
  files: T[],
): T[] {
  const titles = new Map<string, string>();
  for (const file of files) {
    if (file.level === 1 && !file.id.includes("#"))
      titles.set(file.id, file.title);
  }
  return files.map((file) => {
    if (file.level !== 1 || !file.id.includes("#")) return file;
    const base = file.id.split("#")[0]!;
    return titles.get(base) === file.title ? { ...file, level: 2 } : file;
  });
}

/**
 * A directory's own index page is listed as a same-path child of its
 * section, at every depth. Label that child "Overview" so the entry does
 * not repeat the section's name directly under it.
 */
export function relabelSelfChildren<T extends SidebarNavItem>(
  items: T[],
  parentPath?: string,
): T[] {
  return items.map((item) => ({
    ...item,
    title:
      parentPath !== undefined && item.path === parentPath
        ? "Overview"
        : item.title,
    children: item.children?.length
      ? relabelSelfChildren(item.children as T[], item.path)
      : item.children,
  }));
}

/**
 * What the sidebar lists under navigation "header", where the header holds
 * the top-level sections: the children of the section that holds the route,
 * second-level entries kept whole. Each entry with children then heads a
 * fixed sidebar section (see deriveSidebarSections), as a top-level entry
 * does where the sidebar lists the whole site. Empty when the route sits in
 * no section, or the section is a single page.
 */
export function activeSectionItems<T extends SidebarNavItem>(
  items: T[],
  routePath: string,
): T[] {
  const section = items.find((item) => navItemContainsRoute(item, routePath));
  if (!section?.children?.length) return [];
  return relabelSelfChildren(section.children as T[], section.path);
}

export type SidebarBlock<T extends SidebarNavItem> =
  | { kind: "pages"; items: T[] }
  | { kind: "section"; item: T; children: T[] };

/**
 * Split the top level of the navigation tree into the blocks the sidebar
 * renders: a top-level item with children becomes a fixed section (a
 * heading that cannot be collapsed, with its children listed below it),
 * and each run of consecutive childless items becomes one plain list of
 * page links. Deeper levels are left to the accordion, so nested groups
 * stay collapsible.
 */
export function sidebarSections<T extends SidebarNavItem>(
  items: T[],
): SidebarBlock<T>[] {
  const out: SidebarBlock<T>[] = [];
  for (const item of items) {
    if (item.children?.length) {
      out.push({
        kind: "section",
        item,
        children: relabelSelfChildren(item.children as T[], item.path),
      });
    } else {
      const last = out.at(-1);
      if (last?.kind === "pages") last.items.push(item);
      else out.push({ kind: "pages", items: [item] });
    }
  }
  return out;
}

/**
 * The sections the sidebar shows when none are configured: the blocks from
 * sidebarSections, with each fixed section labeled by its item's title and
 * each run of plain pages left unlabeled.
 */
export function deriveSidebarSections<T extends SidebarNavItem>(
  items: T[],
): SidebarSection<T>[] {
  return sidebarSections(items).map((block) =>
    block.kind === "section"
      ? {
          label: block.item.title || undefined,
          ...(block.item.code === true && {
            code: true,
            path: block.item.path,
          }),
          items: block.children,
        }
      : { items: block.items },
  );
}

/**
 * Turn the sections of code symbols (the modules of an API) into collapsible
 * groups, except the one that holds the route. An API can have dozens of
 * modules, and a section always lists its entries, so every page of the API
 * would carry the entries of all of them. Consecutive groups share one
 * unlabeled section; other sections are returned unchanged.
 */
export function foldCodeSections<T extends SidebarNavItem>(
  sections: SidebarSection<T>[],
  routePath: string,
  hash = "",
): SidebarSection<T>[] {
  const out: SidebarSection<T>[] = [];
  let folded: T[] | null = null;
  for (const section of sections) {
    if (
      !section.code ||
      section.items.some((item) => navItemContainsRoute(item, routePath, hash))
    ) {
      out.push(section);
      folded = null;
      continue;
    }
    const group = {
      title: section.label,
      path: section.path,
      code: true,
      page: false,
      children: section.items,
    } as unknown as T;
    if (folded) {
      folded.push(group);
    } else {
      folded = [group];
      out.push({ items: folded });
    }
  }
  return out;
}

/**
 * Copy the tree keeping only entries whose title contains `query`
 * (case-insensitive, surrounding whitespace ignored). An entry whose own
 * title matches keeps its whole subtree; a group whose title does not match
 * stays only as the ancestor of matching descendants, holding just those.
 * An empty query returns the input unchanged.
 */
export function filterNavigation<T extends SidebarNavItem>(
  items: T[],
  query: string,
): T[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return items;
  const out: T[] = [];
  for (const item of items) {
    if ((item.title ?? "").toLowerCase().includes(needle)) {
      out.push(item);
      continue;
    }
    if (!item.children?.length) continue;
    const children = filterNavigation(item.children as T[], query);
    if (children.length) out.push({ ...item, children });
  }
  return out;
}

/**
 * Copy the tree with every group (an item with children) marked
 * `defaultOpen`, so a filtered list shows all of its matches at once.
 */
export function openAllGroups<T extends SidebarNavItem>(items: T[]): T[] {
  return items.map((item) =>
    item.children?.length
      ? {
          ...item,
          defaultOpen: true,
          children: openAllGroups(item.children as T[]),
        }
      : item,
  );
}

function normalizeRoutePath(path: string): string {
  return path.length > 1 ? path.replace(/\/+$/, "") : path;
}

// A place on a page (`<path>#<fragment>`) as the route's path and fragment
// are compared with it: the path's trailing slashes ignored, so a place below
// a version's index (`/api/pkg/v2.0/#m-x`) is the route `/api/pkg/v2.0`
// with that fragment.
function placeKey(path: string): string {
  const hash = path.indexOf("#");
  return normalizeRoutePath(path.slice(0, hash)) + path.slice(hash);
}

/**
 * Copy the tree with `aria-current="page"` on every leaf whose path is the
 * current route (trailing slashes ignored). The navigation component passes
 * `aria-*` keys of an item through to its link element. Groups are left
 * unmarked: an ancestor group of the active page is the
 * `li[data-slot="itemWithChildren"]` that contains the marked link. A leaf
 * whose path names a place on a page is current only at that place (`hash`
 * the route's fragment), and then it is the only current leaf. The link
 * element also highlights a leaf the router matches, which ignores the
 * fragment, so the page's own leaves get `exactHash` then: the link compares
 * fragments and leaves them unlit. (A false `active` would not do: the
 * navigation component drops falsy keys of an item.)
 */
export function markActiveLink<T extends SidebarNavItem>(
  items: T[],
  routePath: string,
  hash = "",
): T[] {
  const current = normalizeRoutePath(routePath);
  const place = hash ? current + hash : null;
  const atPlace = (nodes: SidebarNavItem[]): boolean =>
    nodes.some((node) =>
      node.children?.length
        ? atPlace(node.children)
        : !!node.path?.includes("#") && placeKey(node.path) === place,
    );
  const placed = place !== null && atPlace(items);
  const mark = (nodes: T[]): T[] =>
    nodes.map((item) => {
      if (item.children?.length)
        return { ...item, children: mark(item.children as T[]) };
      if (item.path?.includes("#")) {
        return placeKey(item.path) === place
          ? { ...item, "aria-current": "page" }
          : item;
      }
      if (!item.path || normalizeRoutePath(item.path) !== current) return item;
      return placed
        ? { ...item, exactHash: true }
        : { ...item, "aria-current": "page" };
    });
  return mark(items);
}

/**
 * Title of the top-level section (an entry with children) that contains
 * the current route, for the heading above the sidebar. Undefined when the
 * route sits in no section: the landing page, a top-level page of its own,
 * or a destination outside the tree.
 */
export function activeTopLevelTitle(
  items: SidebarNavItem[],
  routePath: string,
): string | undefined {
  return items.find(
    (item) => !!item.children?.length && navItemContainsRoute(item, routePath),
  )?.title;
}

/**
 * Whether the tree holds a page link (an entry without children) for the
 * current route, trailing slashes ignored. That entry is where the sidebar
 * lists the page's own headings.
 */
export function navListsPage(
  items: SidebarNavItem[],
  routePath: string,
): boolean {
  const current = normalizeRoutePath(routePath);
  return items.some((item) =>
    item.children?.length
      ? navListsPage(item.children, routePath)
      : !!item.path && normalizeRoutePath(item.path) === current,
  );
}

export type SectionTab<T extends SidebarNavItem> = {
  label: string;
  // The tree entries the tab stands for: they decide where it links and
  // whether it is active.
  members: T[];
  // What the sidebar lists while the tab is active. Empty for a tab that is
  // one page, which needs no sidebar.
  items: T[];
};

/**
 * The header tabs for the sidebar's sections (header.sectionTabs). A labeled
 * section is one tab. An entry in no labeled section gets a tab of its own,
 * so every page stays reachable from the header, except the "/" Home entry,
 * which the logo already covers.
 */
export function sectionTabs<T extends SidebarNavItem>(
  sections: SidebarSection<T>[],
): SectionTab<T>[] {
  const tab = (label: string, members: T[], items: T[]): SectionTab<T> => {
    const pages = new Set(flattenNavigation(members).map((page) => page.path));
    return { label, members, items: pages.size > 1 ? items : [] };
  };
  return sections.flatMap((section) => {
    if (section.label) {
      const items = relabelSelfChildren(section.items);
      return [tab(section.label, section.items, items)];
    }
    return section.items
      .filter((item) => item.path !== "/")
      .map((item) => {
        const items = item.children?.length
          ? relabelSelfChildren(item.children as T[], item.path)
          : [item];
        return tab(item.title ?? "", [item], items);
      });
  });
}

/**
 * The tab holding the current page, if any. Where one tab's path also
 * prefixes another's (an archived version's index page holds every path
 * under it), the longest matching path wins.
 */
export function activeSectionTab<T extends SidebarNavItem>(
  tabs: SectionTab<T>[],
  routePath: string,
): SectionTab<T> | undefined {
  const matchLength = (items: SidebarNavItem[]): number =>
    Math.max(
      0,
      ...items.map((item) =>
        Math.max(
          item.path && navItemContainsRoute({ path: item.path }, routePath)
            ? item.path.length
            : 0,
          matchLength(item.children ?? []),
        ),
      ),
    );
  let best: SectionTab<T> | undefined;
  let bestLength = 0;
  for (const tab of tabs) {
    const length = matchLength(tab.members);
    if (length > bestLength) [best, bestLength] = [tab, length];
  }
  return best;
}
