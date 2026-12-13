import type { ContentNavigationItem } from "@nuxt/content";
import {
  activeSectionItems,
  navItemContainsRoute,
} from "../utils/sidebarSections";

// A directory's index page (e.g. docs/4.authoring/index.md) becomes both the
// section node itself (its title drives the collapsible group label) and,
// since @nuxt/content's queryCollectionNavigation lists every file in the
// directory as a child, a child of that same section with an identical
// title -- "Authoring" directly under "AUTHORING". UContentNavigation always
// renders a section with children as a toggle-only button (no navigation),
// so that child is also the only way to reach the index page; relabel it
// instead of dropping it. Rewrites the array top-down and recurses into
// every level, not just the section's own children, since a subsection could
// have the same shape.
function relabelSelfChild(
  items: ContentNavigationItem[],
): ContentNavigationItem[] {
  return items.map((item) => {
    if (!item.children?.length) return item;
    const children = item.children.map((child) =>
      child.path === item.path ? { ...child, title: "Overview" } : child,
    );
    return { ...item, children: relabelSelfChild(children) };
  });
}

/**
 * What the left sidebar lists. With header.navigation "header" the header
 * holds the top-level sections, and the sidebar lists the active section's
 * children, each group heading its own part of the list (see
 * activeSectionItems). A single-page section resolves to an empty list; the
 * docs layout then hides the sidebar rather than echoing the header's site
 * map next to a page that has no siblings. The full tree is the fallback
 * when the current route is not under any top-level section (e.g. a
 * header.extraLinks destination outside the content tree).
 *
 * Navigation "sidebar" lists the whole site. With "tabs" the list is the
 * active tab's pages, and empty on a page with no tab, such as the landing
 * page.
 */
export function useScopedSidebarNavigation(
  navigation: Ref<ContentNavigationItem[]>,
) {
  const route = useRoute();
  const { sidebarMode } = useNavigation();
  const { enabled: tabbed, active: activeTab } = useSectionTabs(navigation);
  return computed<ContentNavigationItem[]>(() => {
    if (tabbed.value) return activeTab.value?.items ?? [];
    if (sidebarMode.value) return relabelSelfChild(navigation.value);
    // Navigation "header": the active section's children.
    const inTree = navigation.value.some((item) =>
      navItemContainsRoute(item, route.path),
    );
    if (!inTree) return relabelSelfChild(navigation.value);
    return activeSectionItems(navigation.value, route.path);
  });
}
