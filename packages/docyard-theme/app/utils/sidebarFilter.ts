/**
 * Whether the sidebar's filter input shows. It is configured by
 * `header.sidebarFilter` and appears only where the sidebar lists one section
 * of the site ("tabs" and "header" navigation). In "sidebar" navigation the
 * sidebar already lists the whole site, and a filter over it would repeat the
 * search, so it never shows there.
 */
export function sidebarFilterShown(
  header: { navigation?: string; sidebarFilter?: boolean } | undefined,
): boolean {
  return (
    !!header?.sidebarFilter && (header.navigation ?? "sidebar") !== "sidebar"
  );
}
