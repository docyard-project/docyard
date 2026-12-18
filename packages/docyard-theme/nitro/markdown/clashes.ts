// Public files at the Markdown address of a page.
// The build modules read this file, so it imports only ./address.
import { markdownAddress } from "./address";

export interface MarkdownClash {
  file: string;
  page: string;
}

// Each public file, relative to the public folder ("guide/elements.md"),
// that sits at the Markdown address of one of `pages` (the pages that would
// have Markdown), in the order of `files`. A page path keeps its percent
// escapes, so a file name is compared as it is and as a browser escapes it.
export function markdownClashes(
  files: readonly string[],
  pages: readonly string[],
): MarkdownClash[] {
  const pageOf = new Map<string, string>();
  for (const page of pages) {
    const address = markdownAddress(page);
    if (!pageOf.has(address)) pageOf.set(address, page);
  }
  const clashes: MarkdownClash[] = [];
  for (const file of files) {
    const address = `/${file}`;
    const page = pageOf.get(address) ?? pageOf.get(encodeURI(address));
    if (page !== undefined) clashes.push({ file, page });
  }
  return clashes;
}
