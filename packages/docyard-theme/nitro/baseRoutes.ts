// The build hands Nitro's prerenderer the pages of a site by their routes,
// which leave out the base path. The links its crawler reads on those pages
// carry the base path, so below one it takes each link for a page of its own
// and renders the page a second time, over the file of the first.

/**
 * A pattern for Nitro's `prerender.ignore`: true for a route with the base
 * path before it whose page the prerenderer also has without it, so rendering
 * it would repeat that page. A page only links lead to is known with the base
 * path alone, and is still rendered.
 *
 * `routes` is the prerenderer's own set of the routes it has yet to render,
 * read at every call. A route leaves the set when its turn comes, and the
 * prerenderer then asks about it, so the pattern remembers what it was asked.
 */
export function repeatedRoutes(
  baseURL: string,
  routes: () => ReadonlySet<string>,
): (route: string) => boolean {
  const base = baseURL.replace(/\/+$/, "");
  if (!base) return () => false;
  const below = (route: string) =>
    route === base || route.startsWith(`${base}/`);
  const asked = new Set<string>();
  return (route) => {
    if (!below(route)) {
      asked.add(route);
      return false;
    }
    const rest = route.slice(base.length) || "/";
    // Nitro puts the base path before a route that does not start with it. A
    // rest that starts with it (the page /docs/x of a site at /docs) would be
    // requested as it is, which is another page.
    if (below(rest)) return false;
    // The prerenderer asks about a link as the page spells it, and about a
    // route once it has decoded it; the set has either spelling.
    const waiting = routes();
    return [rest, decoded(rest), encodeURI(rest)].some(
      (spelling) => asked.has(spelling) || waiting.has(spelling),
    );
  };
}

function decoded(route: string): string {
  try {
    return decodeURI(route);
  } catch {
    return route;
  }
}
