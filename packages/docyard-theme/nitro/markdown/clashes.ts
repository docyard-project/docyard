// Public files at the Markdown address of a page.
// The build modules read this file, so it imports only ./address.
import { markdownAddress } from "./address";

export interface MarkdownClash {
  file: string;
  page: string;
}

// The path a server looks up for a request address: percent escapes decoded
// (an escaped slash stays escaped), as Nitro's static handler does before it
// compares the path with the file names of the public folder.
function decodedAddress(address: string): string {
  try {
    return decodeURIComponent(address.replace(/%2f/gi, "%252F"));
  } catch {
    return address;
  }
}

// Each public file, relative to the public folder ("guide/elements.md"),
// that sits at the Markdown address of one of `pages` (the pages that would
// have Markdown), in the order of `files`. A page path keeps its percent
// escapes, so it is compared decoded: the file "a#b.md" is at the address of
// the page "/a%23b". A file name is compared as it is: the Go command
// rejects a "%" in the names of site.assets.
export function markdownClashes(
  files: readonly string[],
  pages: readonly string[],
): MarkdownClash[] {
  const pageOf = new Map<string, string>();
  for (const page of pages) {
    const address = decodedAddress(markdownAddress(page));
    if (!pageOf.has(address)) pageOf.set(address, page);
  }
  const clashes: MarkdownClash[] = [];
  for (const file of files) {
    const page = pageOf.get(`/${file}`);
    if (page !== undefined) clashes.push({ file, page });
  }
  return clashes;
}
