/**
 * API item ids and the URLs they map to.
 *
 * An id is the item's ancestors' names and its own, escaped and joined by ".",
 * root first: `pkg.Class.method` in every language. The Go package
 * internal/schema defines the grammar (id.go) and has the same functions; the
 * two must agree.
 *
 *  - A name keeps letters, digits, "_", "$", and "-"; any other character
 *    (including ".") becomes the percent-encoding of its UTF-8 bytes in
 *    upper-case hex. Escaped segments are URL-safe as they are.
 *  - A segment may end in "~tag" (tag in [a-z0-9]+) that separates items of
 *    one parent with the same name ("point~macro", "from~2").
 *  - The URL of an item is /api/<file name>/<slug>, the slug being the id's
 *    segments after the root, each spelled as `addressSegment` spells it,
 *    joined by "/". The root is the API's index (see apiRoute.ts).
 */

const SAFE = /[\p{L}\p{N}_$-]/u;
const SEGMENT = /^(?:[\p{L}\p{N}_$-]|%[0-9A-F]{2})+(?:~[a-z0-9]+)?$/u;

/** Escape one name for use as an id segment. */
export function escapeIdSegment(name: string): string {
  let out = "";
  for (const ch of name) {
    if (SAFE.test(ch)) {
      out += ch;
      continue;
    }
    for (const byte of new TextEncoder().encode(ch)) {
      out += "%" + byte.toString(16).toUpperCase().padStart(2, "0");
    }
  }
  return out;
}

/** Reverse of `escapeIdSegment` for a segment without a "~tag" suffix. */
export function unescapeIdSegment(segment: string): string {
  return decodeURIComponent(segment);
}

/** True when `id` is a well-formed id. */
export function isValidId(id: string): boolean {
  return id !== "" && id.split(".").every((s) => SEGMENT.test(s));
}

/** Build an id from names, escaping each. */
export function joinId(names: string[]): string {
  return names.map(escapeIdSegment).join(".");
}

/** Id of the child called `name` under `parent` ("" for a root). */
export function childId(parent: string, name: string): string {
  return parent ? `${parent}.${escapeIdSegment(name)}` : escapeIdSegment(name);
}

/** Id of the parent, "" for a one-segment id. */
export function parentId(id: string): string {
  const i = id.lastIndexOf(".");
  return i < 0 ? "" : id.slice(0, i);
}

/** Unescaped names of the id's segments, disambiguating suffixes removed. */
export function idNames(id: string): string[] {
  return id.split(".").map((s) => unescapeIdSegment(s.split("~")[0] ?? s));
}

/** URL path segments of an item: the id's segments after the root. */
export function idSlug(id: string): string[] {
  return id.split(".").slice(1);
}

/** Inverse of `idSlug` for a file whose root item has id `root`. */
export function slugToId(root: string, slug: string[]): string {
  return slug.length === 0 ? root : `${root}.${slug.join(".")}`;
}

/**
 * A request segment in the escaped form ids use: escapes are decoded and every
 * character an id does not keep is written as an upper-case `%XX`, however a
 * browser or router left it (the same address can reach the page with ":" or
 * with "%3A"). A `~tag` suffix, which separates same-named items, stays.
 */
export function normalizeSegment(segment: string): string {
  const [, name = segment, tag = ""] =
    /^(.*?)(~[a-z0-9]+)?$/.exec(segment) ?? [];
  try {
    return escapeIdSegment(decodeURIComponent(name)) + tag;
  } catch {
    return segment;
  }
}

/**
 * Canonical form of a request path's slug, taken from the still-encoded path
 * (not from decoded route params, which cannot tell "%2E" from a separator).
 * Empty segments (a trailing slash) are dropped, a segment containing "." is
 * split on it (a dotted form such as `Widget.name`), and every segment is put
 * in the escaped form of `normalizeSegment`. `canonical` is false only when the
 * structure differs, so the page can redirect to `slug`; how a reserved
 * character is spelled is not worth a redirect, since a router may spell it
 * differently again.
 */
export function canonicalSlug(raw: string[]): {
  slug: string[];
  canonical: boolean;
} {
  const slug = raw
    .filter((s) => s !== "")
    .flatMap((s) => s.split("."))
    .filter((s) => s !== "")
    .map(normalizeSegment);
  return { slug, canonical: slug.length === raw.length };
}

/**
 * An id segment as a page's address spells it: each name as
 * encodeURIComponent spells it, which is the one spelling Cloudflare's static
 * assets serve a file at without a redirect (GitHub Pages, Cloudflare Pages,
 * and Node decode the path first, so they serve any spelling). It differs
 * from the id only in "! ' ( ) *", which encodeURIComponent keeps, and "$",
 * which it escapes. A "." or "~" of a name stays escaped, since unescaped it
 * would read as a separator or a tag; no file answers such a page (see
 * PRERENDER_UNSAFE), so its spelling costs no redirect.
 */
export function addressSegment(segment: string): string {
  return segment
    .replace(/%(?:21|27|28|29|2A)/g, (escape) =>
      String.fromCharCode(parseInt(escape.slice(1), 16)),
    )
    .replace(/\$/g, "%24");
}

/** Id of the heading or row that shows a member on its parent's page. */
export function anchorId(id: string): string {
  const last = id.split(".").pop() ?? id;
  return "m-" + last.replace(/%/g, "_");
}

/** Qualified name for display: "::" for Rust, "." otherwise. */
export function displayPath(language: string, names: string[]): string {
  return names.join(language === "rust" ? "::" : ".");
}

/** The link target of a reference to an item in prose. */
export function docyardHref(id: string): string {
  return `docyard:${id}`;
}

/** The id a `docyard:<id>` link names, or null for any other URL. */
export function docyardLinkId(href: string): string | null {
  if (!href.startsWith("docyard:")) return null;
  const id = href.slice("docyard:".length).split("#")[0] ?? "";
  return id === "" ? null : id;
}
