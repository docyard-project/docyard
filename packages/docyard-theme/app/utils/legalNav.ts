/**
 * The legal pages (license, cookie policy, privacy, terms) are reached from
 * the footer, not from the site's navigation. This drops their section from
 * the top level of a nav tree: `/legal`, or `/<version>/legal` in an archived
 * version's tree. The footer reads the unfiltered tree to find them.
 */
export function withoutLegalSection<T extends { path?: string }>(
  items: T[],
): T[] {
  return items.filter(
    (item) => !/(^|\/)legal$/.test((item.path ?? "").replace(/\/+$/, "")),
  );
}
