/**
 * Returns the URL when it is a web link, and undefined otherwise. A license
 * card's attributes come from Markdown, where an author could otherwise write
 * a javascript: URL into them.
 */
export function webLink(url: string | undefined): string | undefined {
  return url && /^https?:\/\//i.test(url) ? url : undefined;
}
