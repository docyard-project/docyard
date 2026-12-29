import type { ContentNavigationItem } from "@nuxt/content";
import type { ContentSurroundLink } from "@nuxt/ui";
import { apiMountOfPath } from "../utils/apiFile";
import { restrictToApi } from "../utils/apiNav";
import { withoutLegalSection } from "../utils/legalNav";
import {
  flattenSidebarSections,
  type FlatNavLink,
} from "../utils/sidebarSections";

// UContentSurround's own prop type doesn't admit a missing side (no null),
// even though its template handles one gracefully. DocsSurround accepts the
// same shape, so the result is asserted once at the point it leaves the
// composable rather than loosened everywhere.
export type SurroundLink = FlatNavLink | null;

/**
 * Previous/next links derived from the sidebar's own nav tree, not
 * `queryCollectionItemSurroundings`'s flat content-collection order. The
 * collection has no notion of the generated `/api/*` routes (they live
 * outside it), so collection-order surround silently skips the entire API
 * section. Walking the rendered tree instead keeps prev/next consistent
 * with what the sidebar visually shows, API pages included.
 *
 * In sidebar mode with `header.sidebarSections` configured, the tree is
 * first grouped into those sections (see useSidebarSections), so prev/next
 * follow the sidebar from top to bottom, Home entry included. Without
 * sections the grouping returns the tree unchanged.
 *
 * The legal pages are left out, as they are in the sidebar: the footer links
 * them (see withoutLegalSection).
 *
 * Inside a generated API the neighbors are limited to the pages of that API
 * and version, so a page never links into another API, another version, or
 * a hand-written page.
 */
export function useDocsSurround(
  navigation: Ref<ContentNavigationItem[]> | undefined,
  path: Ref<string> | ComputedRef<string>,
) {
  const tree = computed(() => withoutLegalSection(navigation?.value ?? []));
  const sections = useSidebarSections(tree);
  const { manifest } = useApiManifest();
  return computed<ContentSurroundLink[]>(() => {
    const flat = restrictToApi(
      flattenSidebarSections(sections.value),
      apiMountOfPath(path.value, manifest),
    );
    const index = flat.findIndex((entry) => entry.path === path.value);
    const surround: [SurroundLink, SurroundLink] =
      index === -1
        ? [null, null]
        : [flat[index - 1] ?? null, flat[index + 1] ?? null];
    return surround as ContentSurroundLink[];
  });
}
