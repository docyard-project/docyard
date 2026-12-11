import type { TocLink } from "@nuxt/content";

/** Heading ids of a toc link tree, in document order. */
export function flattenTocIds(links: TocLink[]): string[] {
  return links.flatMap((link) => [
    link.id,
    ...flattenTocIds(link.children ?? []),
  ]);
}

/**
 * The single heading a table of contents marks as current: the topmost
 * heading in view, or, when none is in view, the last heading above the
 * viewport. Null before the first heading has been reached.
 *
 * `ids` is in document order; `topOf` returns a heading's top edge relative
 * to the viewport (negative when above it), or undefined when the heading
 * is not on the page.
 */
export function pickCurrentHeading(
  ids: string[],
  visible: string[],
  topOf: (id: string) => number | undefined,
): string | null {
  const inView = new Set(visible);
  const first = ids.find((id) => inView.has(id));
  if (first) return first;
  let current: string | null = null;
  for (const id of ids) {
    const top = topOf(id);
    if (top === undefined) continue;
    if (top < 0) current = id;
    else break;
  }
  return current;
}
