import type { ItemSummary } from "../types/docyard-api";
import { apiSlugLinkHref, type ApiMount } from "./apiRoute";

/** A neighbor link in the shape of the site's previous/next component. */
export interface SurroundEntry {
  title: string;
  path: string;
}

/**
 * The previous and next item among an item's siblings, in source order and
 * inside one API and version: the ends of the list have no neighbor, so a page never
 * links to another API or to a content page.
 */
export function siblingSurround(
  mount: ApiMount,
  siblings: readonly ItemSummary[],
  currentId: string,
): [SurroundEntry | null, SurroundEntry | null] {
  const at = siblings.findIndex((s) => s.id === currentId);
  if (at < 0) return [null, null];
  const entry = (s: ItemSummary | undefined): SurroundEntry | null =>
    s ? { title: s.name, path: apiSlugLinkHref(mount, s.slug) } : null;
  return [entry(siblings[at - 1]), entry(siblings[at + 1])];
}
