import type { ContentNavigationItem } from "@nuxt/content";
import {
  deriveSidebarSections,
  groupSidebarSections,
  type SidebarSection,
  type SidebarSectionConfig,
} from "../utils/sidebarSections";

/**
 * Splits top-level navigation into sidebar sections. Sections only apply in
 * the sidebar modes (header.navigation "sidebar" or "tabs"), where the sidebar lists the
 * whole site; in header mode the sidebar shows one section's subtree, so the
 * result is one unlabeled section holding the navigation unchanged.
 *
 * With `header.sidebarSections` set, the configured labeled groups are used
 * (see groupSidebarSections for ordering, the trailing unlabeled section,
 * and the "/" Home entry). Archived-version views skip the configured
 * groups, since their tree sits under the version prefix and a Home entry
 * would lead back to the latest landing page.
 *
 * Otherwise the sections come from the tree itself: every top-level item
 * with children becomes a fixed section headed by its title, and runs of
 * childless pages stay plain lists (see deriveSidebarSections).
 */
export function useSidebarSections(navigation: Ref<ContentNavigationItem[]>) {
  const appConfig = useAppConfig();
  const { sidebarMode } = useNavigation();
  const { isLatest } = useVersion();
  return computed<SidebarSection<ContentNavigationItem>[]>(() => {
    const header = appConfig.header;
    if (!sidebarMode.value)
      return groupSidebarSections(navigation.value, undefined);
    const configured = (
      header as { sidebarSections?: SidebarSectionConfig[] } | undefined
    )?.sidebarSections;
    if (configured?.length && isLatest.value)
      return groupSidebarSections(navigation.value, configured);
    return deriveSidebarSections(navigation.value);
  });
}
