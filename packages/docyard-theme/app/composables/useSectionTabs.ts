import type { ContentNavigationItem } from "@nuxt/content";
import { activeSectionTab, sectionTabs } from "../utils/sidebarSections";

/**
 * The header tabs of navigation "tabs" and the one holding the current page. While tabs are
 * on, the desktop sidebar lists only the active tab's pages; the mobile
 * drawer, where the tabs are hidden, keeps the whole tree.
 */
export function useSectionTabs(navigation: Ref<ContentNavigationItem[]>) {
  const route = useRoute();
  const sections = useSidebarSections(navigation);
  const { tabbed: enabled } = useNavigation();
  const tabs = computed(() =>
    enabled.value ? sectionTabs(sections.value) : [],
  );
  const active = computed(() => activeSectionTab(tabs.value, route.path));
  return { enabled, tabs, active };
}
