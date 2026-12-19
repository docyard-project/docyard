export interface PageAliasOptions {
  /** Also register each address in the escaped forms a request carries. */
  encoded: boolean;
  /** The base path the request's path starts with; "/" when it has none. */
  base: string;
}

// The addresses at which a prerendered page is found, for Nitro's public asset
// manifest: each maps to the manifest key of the page's file. `keys` are the
// manifest's keys: decoded paths below the base path, with a leading "/".
//
// A static host serves `<path>.html` at "/<path>" (and "/<path>/"), and a
// directory index `<dir>/index.html` at "/<dir>/" and "/<dir>" as well.
// Where both files exist, `<path>.html` has the address, as a static host
// looks it up first. No page's address ends in "/index" (a page named index
// has "<parent>/index/", see apiSlugHref), so `<dir>/index.html` is not
// registered at "/<dir>/index": that address belongs to
// `<dir>/index/index.html`, as Nitro's static handler looks a request up
// without its trailing slash. An address that is already a key keeps its
// own file.
//
// With `encoded`, each address, and the address of each file that is no
// page, is also registered as a request spells it, since the prerenderer
// decodes a route before it names the file: as encodeURI writes it, and as
// encodeURIComponent writes each segment, which is how the theme's links
// spell an API page (see addressSegment) and how a browser sends a letter
// outside ASCII. With a base path other than "/", every key and address is
// registered below the base path instead.
export function pageAliases(
  keys: readonly string[],
  { encoded, base }: PageAliasOptions,
): Record<string, string> {
  const existing = new Set(keys);
  const prefix = base.replace(/\/+$/, "");
  const aliases: Record<string, string> = {};
  const put = (address: string, key: string) => {
    if (!existing.has(address) && !(address in aliases)) {
      aliases[address] = key;
    }
  };
  const add = (address: string, key: string) => {
    const forms = encoded
      ? [address, encodeURI(address), componentSpelling(address)]
      : [address];
    for (const form of forms) put(prefix + form, key);
  };
  if (prefix !== "") for (const key of keys) put(prefix + key, key);
  const pages = keys.filter((key) => key.endsWith(".html"));
  // Every other file at its own address as a request spells it, such as a
  // page's Markdown or a project file with a space in its name.
  if (encoded) {
    for (const key of keys.filter((k) => !k.endsWith(".html"))) add(key, key);
  }
  for (const key of pages.filter((k) => !k.endsWith("/index.html"))) {
    const path = key.slice(0, -".html".length);
    add(path, key);
    add(`${path}/`, key);
  }
  for (const key of pages.filter((k) => k.endsWith("/index.html"))) {
    const dir = key.slice(0, -"index.html".length);
    add(dir, key);
    if (dir !== "/") add(dir.slice(0, -1), key);
    else if (prefix !== "") put(prefix, key);
  }
  return aliases;
}

// A decoded path with each segment as encodeURIComponent spells it.
function componentSpelling(path: string): string {
  return path.split("/").map(encodeURIComponent).join("/");
}

// Whether the manifest has pages but none in the form this file reads: a key
// with a leading "/" whose entry names the file's type and size, which is
// what Nitro's static handler serves from.
export function unexpectedManifest(assets: Record<string, unknown>): boolean {
  const pages = Object.keys(assets).filter((key) => key.endsWith(".html"));
  if (pages.length === 0) return false;
  return !pages.some((key) => {
    const entry = assets[key] as { type?: unknown; size?: unknown } | null;
    return (
      key.startsWith("/") &&
      typeof entry === "object" &&
      entry !== null &&
      typeof entry.type === "string" &&
      typeof entry.size === "number"
    );
  });
}
