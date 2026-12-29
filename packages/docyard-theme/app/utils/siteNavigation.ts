// The navigation of the site version being read, and the page the landing
// page's "Get started" link leads to. The app (useSiteNavigation, index.vue)
// and the Markdown of the landing page share these.

import { withoutLegalSection } from "./legalNav";

interface NavigationEntry {
  path?: string;
  page?: unknown;
  children?: readonly NavigationEntry[];
}

/**
 * The top level of the navigation without the landing page and without the
 * past site versions, whose pages sit below `/<slug>`.
 */
export function currentSiteNavigation<T extends NavigationEntry>(
  items: readonly T[],
  versionSlugs: readonly string[],
): T[] {
  return items.filter(
    (item) =>
      item.path !== "/" &&
      !versionSlugs.some(
        (slug) =>
          item.path &&
          (item.path === `/${slug}` || item.path.startsWith(`/${slug}/`)),
      ),
  );
}

/**
 * The page of the first navigation entry. A group without a page of its own
 * (`page: false`) leads to its first child, so the link lands on a page. The
 * legal pages are skipped: the footer links them (see withoutLegalSection).
 */
export function firstNavigationPath(
  items: readonly NavigationEntry[],
): string | null {
  const first = withoutLegalSection([...items])[0];
  if (!first) return null;
  const path =
    first.page === false
      ? (first.children?.[0]?.path ?? first.path)
      : first.path;
  return path ?? null;
}
