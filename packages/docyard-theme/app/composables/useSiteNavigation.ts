import type { ContentNavigationItem } from "@nuxt/content";

/**
 * The site navigation tree the header, sidebar, and footer read through
 * `inject("navigation")`: the content tree merged with generated API nodes
 * and filtered to the current version.
 *
 * With `tolerateErrors`, a failing content query yields an empty tree
 * instead of throwing, so the error page can still render its shell when the
 * content layer is what failed.
 */
export async function useSiteNavigation(
  options: { tolerateErrors?: boolean } = {},
) {
  // Composables read Nuxt's context, which a Cloudflare Worker loses after the
  // first await of a function, so every one is called before it: the API
  // navigation (which starts its own work and is awaited below) and the
  // version state.
  const apiNavReady = useDocyardApiNav();
  const { isMultiVersion, currentSlug, isLatest, versions } = useVersion();
  const guard = async <T>(load: () => Promise<T>, fallback: T) => {
    if (!options.tolerateErrors) return load();
    try {
      return await load();
    } catch {
      return fallback;
    }
  };

  const { data: allNavigation } = await useAsyncData("navigation", () =>
    guard(
      () => queryCollectionNavigation("content"),
      [] as ContentNavigationItem[],
    ),
  );
  const { apiNodes, mergeApiNav } = await apiNavReady;

  // Filter navigation to the content relevant for the current route:
  //   - Single-version mode: exclude only the landing page.
  //   - Multi-version, latest view: also exclude version-prefixed nav items so
  //     archived versions don't appear in the sidebar.
  //   - Multi-version, archived view: show only the nav tree under the current
  //     version prefix.
  //
  // The API nodes belong to the version being viewed (see useDocyardApiNav),
  // so an archived view merges them into its own tree.
  return computed<ContentNavigationItem[]>(() => {
    const content = allNavigation.value ?? [];
    if (!isMultiVersion.value) {
      return mergeApiNav(content, apiNodes.value).filter(
        (item) => item.path !== "/",
      );
    }
    if (isLatest.value) {
      return mergeApiNav(content, apiNodes.value).filter(
        (item) =>
          item.path !== "/" &&
          !versions.value.some(
            (v) =>
              item.path &&
              (item.path === `/${v.slug}` ||
                item.path.startsWith(`/${v.slug}/`)),
          ),
      );
    }
    const slug = currentSlug.value;
    const versionRoot = content.find((item) => item.path === `/${slug}`);
    return mergeApiNav(versionRoot?.children ?? [], apiNodes.value);
  });
}
