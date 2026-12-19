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
 * A path in the form the command compares site addresses in: split at its
 * slashes first, then each segment decoded, so an escaped slash ("%2F")
 * stays part of its segment (and is written as "%2F" again, so it differs
 * from a separator); repeated slashes joined, "." and ".." segments
 * resolved, and a trailing slash. A segment that does not decode is compared
 * as written.
 */
function normalPath(path: string): string {
  const segments: string[] = [];
  for (const raw of path.split("/")) {
    if (raw === "" || raw === ".") continue;
    if (raw === "..") {
      segments.pop();
      continue;
    }
    let segment = raw;
    try {
      segment = decodeURIComponent(raw);
    } catch {
      // Kept as written.
    }
    segments.push(segment.replace(/\//g, "%2F"));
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
