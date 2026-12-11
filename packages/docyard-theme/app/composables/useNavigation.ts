import type { Navigation } from "../../modules/runtime/utils/design-layout";

/**
 * The site's navigation mode (header.navigation). "sidebar" and "tabs" are
 * the two sidebar modes, in which the docs layout's left sidebar is the
 * site's navigation and appears on every page; "tabs" adds the sections as a
 * row of tabs in the header and scopes the sidebar to the active tab.
 * "header" lists the top-level sections in the header and scopes the sidebar
 * to the active section.
 */
export function useNavigation() {
  const appConfig = useAppConfig();
  const mode = computed<Navigation>(
    () => (appConfig.header?.navigation as Navigation) ?? "sidebar",
  );
  const sidebarMode = computed(() => mode.value !== "header");
  const tabbed = computed(() => mode.value === "tabs");
  return { mode, sidebarMode, tabbed };
}
