/** One site of the family's menu, as `header.sites` in app.config.ts holds it. */
export type SwitcherSite = {
  label: string;
  to: string;
  description?: string;
  icon?: string;
};

/** One entry of the site menu, as UDropdownMenu takes it. */
export type SwitcherItem = SwitcherSite & {
  current: boolean;
  "aria-current"?: "true";
};

function withTrailingSlash(path: string): string {
  return path.endsWith("/") ? path : `${path}/`;
}

function pathOf(to: string): string {
  try {
    return withTrailingSlash(new URL(to, "https://site.invalid").pathname);
  } catch {
    return withTrailingSlash(to);
  }
}

/**
 * The entries of the site menu.
 * The entry whose path is baseURL, this site's base path, is the current one;
 * when no entry is, home (this site's title and home page) is added first
 * as the current one.
 */
export function switcherItems(
  sites: readonly SwitcherSite[],
  baseURL: string,
  home: { label: string; to: string },
): SwitcherItem[] {
  const here = withTrailingSlash(baseURL || "/");
  const marked = sites.map((site) => ({
    ...site,
    current: pathOf(site.to) === here,
  }));
  if (!marked.some((site) => site.current)) {
    marked.unshift({ ...home, current: true });
  }
  return marked.map((site) => ({
    label: site.label,
    description: site.description,
    icon: site.icon,
    to: site.to,
    current: site.current,
    "aria-current": site.current ? ("true" as const) : undefined,
  }));
}
