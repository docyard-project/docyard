// The Markdown address of a page and the links to it.
// The build modules read this file, so it imports nothing.

// The address of a page's Markdown: the page path without its trailing slash
// and with `.md` appended, and `/index.md` for the root. Percent escapes and
// dots in the last segment are kept as they are.
export function markdownAddress(pagePath: string): string {
  const path = pagePath.replace(/\/+$/, "");
  return path === "" ? "/index.md" : `${path}.md`;
}

// The page path of a Markdown address, the inverse of markdownAddress, or
// null for a path that does not end in `.md` or has nothing before it.
export function pagePathOf(path: string): string | null {
  if (path === "/index.md") return "/";
  if (!path.endsWith(".md")) return null;
  const page = path.slice(0, -".md".length);
  if (page === "" || page.endsWith("/")) return null;
  return page;
}

// A site path as a link: the base path joined in front, and the origin in
// front of that when it is set.
export function siteAddress(
  path: string,
  base: string,
  origin: string,
): string {
  return `${origin.replace(/\/+$/, "")}${base.replace(/\/+$/, "")}${path}`;
}

// A path as a header such as Link carries it: each run of characters
// outside printable ASCII escaped, as a browser sends it, and the escapes
// already in the path kept as they are.
export function headerPath(path: string): string {
  return path.replace(/[^\x21-\x7e]+/gu, (run) => encodeURIComponent(run));
}
