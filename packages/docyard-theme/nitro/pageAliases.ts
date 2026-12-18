// The addresses at which a prerendered page is found, for Nitro's public asset
// manifest: each maps to the manifest key of the page's file. `keys` are the
// manifest's keys: decoded paths below the base path, with a leading "/".
//
// A page is at its path with and without a trailing slash: `<path>.html` is
// at "/<path>" and "/<path>/", a directory index `<dir>/index.html` at
// "/<dir>/" and "/<dir>". Where both files exist, `<path>.html` has the
// address, as a static host looks it up first. An address that is already a
// key keeps its own file. With `encoded`, each address is also registered as
// a request spells it (encodeURI), since the prerenderer decodes a route
// before it names the file.
export function pageAliases(
  keys: readonly string[],
  encoded: boolean,
): Record<string, string> {
  const existing = new Set(keys);
  const aliases: Record<string, string> = {};
  const add = (address: string, key: string) => {
    for (const form of encoded ? [address, encodeURI(address)] : [address]) {
      if (!existing.has(form) && !(form in aliases)) aliases[form] = key;
    }
  };
  const pages = keys.filter(
    (key) => key.endsWith(".html") && !key.endsWith("/index.html"),
  );
  const indexes = keys.filter((key) => key.endsWith("/index.html"));
  for (const key of pages) {
    const path = key.slice(0, -".html".length);
    add(path, key);
    add(`${path}/`, key);
  }
  for (const key of indexes) {
    const dir = key.slice(0, -"index.html".length);
    add(dir, key);
    if (dir !== "/") add(dir.slice(0, -1), key);
  }
  return aliases;
}
