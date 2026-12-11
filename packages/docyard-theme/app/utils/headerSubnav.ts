import {
  navItemContainsRoute,
  relabelSelfChildren,
  type SidebarNavItem,
} from "./sidebarSections";

/** One entry of the row under the header. */
export type SubnavEntry = {
  label: string;
  to: string;
  icon?: string;
  active: boolean;
};

export type HeaderLevels<T extends SidebarNavItem> = {
  /** The row under the header: the active section's children. Empty when
   * the section has no groups, so two levels are enough. */
  subnav: SubnavEntry[];
  /** What the sidebar lists. */
  sidebar: T[];
};

type Item = SidebarNavItem & { page?: unknown };

/** Where an entry leads: its own page, or its first page when it has none. */
function target(item: Item): string {
  if (item.page === false) {
    const first = (item.children ?? [])[0] as Item | undefined;
    if (first) return target(first);
  }
  return item.path ?? "";
}

/**
 * The three levels of navigation "header". The header lists the top-level
 * sections. When the active section holds groups, its children form a second
 * row under the header and the sidebar lists the active group; a page that
 * sits directly in the section lists its sibling pages there. A section of
 * plain pages needs no second row and goes to the sidebar whole, and a
 * section of one page has neither.
 */
export function headerLevels<T extends SidebarNavItem>(
  items: T[],
  routePath: string,
): HeaderLevels<T> {
  const section = items.find((item) => navItemContainsRoute(item, routePath));
  const raw = (section?.children ?? []) as T[];
  if (!section || !raw.length) return { subnav: [], sidebar: [] };
  const children = relabelSelfChildren(raw, section.path);
  if (!children.some((child) => child.children?.length))
    return { subnav: [], sidebar: children };

  // The section's own page shares the section's path, which prefixes every
  // page below it, so it is active only on that exact path.
  const holds = (child: T) =>
    child.path === section.path
      ? child.path === routePath
      : navItemContainsRoute(child, routePath);
  let active: T | undefined;
  for (const child of children) {
    if (!holds(child)) continue;
    if (!active || (child.path ?? "").length > (active.path ?? "").length)
      active = child;
  }

  const subnav = children.map((child) => ({
    label: child.title ?? "",
    to: target(child),
    icon: child.icon,
    active: child === active,
  }));
  if (active?.children?.length)
    return {
      subnav,
      sidebar: relabelSelfChildren(active.children as T[], active.path),
    };
  const pages = children.filter((child) => !child.children?.length);
  return { subnav, sidebar: pages.length > 1 ? pages : [] };
}
