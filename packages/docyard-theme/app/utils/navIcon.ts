export type NavIconItem = {
  icon?: string;
  children?: NavIconItem[];
  [key: string]: unknown;
};

type PathedNavIconItem = NavIconItem & { path?: string };

/**
 * A directory's own index page becomes both the section node and (since
 * @nuxt/content lists every file in the directory as a child) a same-path
 * child of that section -- the same shape useScopedSidebarNavigation's
 * relabelSelfChild handles for titles. For a *nested* directory,
 * generateNavigationTree merges the index page's own navigation fields
 * (including icon) onto the section node automatically. For a *top-level*
 * one it doesn't -- Object.assign there only carries over `children`, not
 * the rest of the index page's own fields -- so a top-level section's own
 * icon has to be adopted from its self-child explicitly here, or it's stuck
 * on the generic default even when the index page set one.
 */
export function adoptSelfChildIcon<T extends PathedNavIconItem>(
  items: T[],
): T[] {
  return items.map((item) => {
    if (!item.children?.length) return item;
    const children = adoptSelfChildIcon(item.children);
    const selfChild = children.find((child) => child.path === item.path);
    return {
      ...item,
      icon: item.icon || selfChild?.icon,
      children,
    };
  });
}

/**
 * Fill in a fallback icon on every item (recursively, including children)
 * that doesn't already have one. Shared by the header menu, the mobile
 * drawer, and the docs sidebar so all three fall back the same way
 * regardless of where an item's icon actually came from -- a page's own
 * frontmatter (`navigation.icon`, surfaced automatically by
 * queryCollectionNavigation), an `extraLinks`/`links` entry, or nothing at
 * all.
 */
export function withDefaultNavIcon<T extends NavIconItem>(
  items: T[],
  defaultIcon: string,
): T[] {
  return items.map((item) => ({
    ...item,
    icon: item.icon || defaultIcon,
    ...(item.children
      ? { children: withDefaultNavIcon(item.children, defaultIcon) }
      : {}),
  }));
}

/**
 * A directory with no index page becomes a page-less group node
 * (`page: false`) that has no frontmatter of its own to carry an icon. When
 * every direct child sets the same icon (e.g. each legal page uses
 * `navigation: { icon: "i-lucide-scale" }`), the group adopts that icon, so
 * the icon chosen in the pages' frontmatter also marks their group. Groups
 * whose children disagree, or leave any icon unset, are left alone for
 * withDefaultNavIcon to fill in; run this before that fallback, or every
 * group would "share" the default.
 */
export function adoptSharedChildIcon<
  T extends PathedNavIconItem & { page?: unknown },
>(items: T[]): T[] {
  return items.map((item) => {
    if (!item.children?.length) return item;
    const children = adoptSharedChildIcon(item.children as T[]);
    if (item.icon || item.page !== false) return { ...item, children };
    const first = children[0]?.icon;
    const shared =
      first && children.every((child) => child.icon === first)
        ? first
        : undefined;
    return { ...item, icon: shared, children };
  });
}
