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

/**
 * A path in the form the command compares site addresses in: decoded, with
 * repeated slashes joined, "." and ".." segments resolved, and a trailing
 * slash. A path that does not decode is compared as written.
 */
function normalPath(path: string): string {
  let decoded = path;
  try {
    decoded = decodeURIComponent(path);
  } catch {
    // Kept as written.
  }
  const segments: string[] = [];
  for (const segment of decoded.split("/")) {
    if (segment === "" || segment === ".") continue;
    if (segment === "..") segments.pop();
    else segments.push(segment);
  }
  return segments.length > 0 ? `/${segments.join("/")}/` : "/";
}

function pathOf(to: string): string {
  try {
    return normalPath(new URL(to, "https://site.invalid").pathname);
  } catch {
    return normalPath(to);
  }
}

/**
 * The entries of the site menu.
 * The entry whose path is baseURL, this site's base path, is the current one,
 * both compared in normalPath's form;
 * when no entry is, home (this site's title and home page) is added first
 * as the current one.
 */
export function switcherItems(
  sites: readonly SwitcherSite[],
  baseURL: string,
  home: { label: string; to: string },
): SwitcherItem[] {
  const here = normalPath(baseURL || "/");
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
