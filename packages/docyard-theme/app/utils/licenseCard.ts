/**
 * Decodes the base64 UTF-8 license text a license card carries. Text that is
 * not base64 gives "", so the card shows no text rather than breaking the page.
 */
export function decodeLicenseText(base64: string): string {
  try {
    const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return "";
  }
}

/**
 * Returns the URL when it is a web link, and undefined otherwise. A license
 * card's attributes come from Markdown, where an author could otherwise write
 * a javascript: URL into them.
 */
export function webLink(url: string | undefined): string | undefined {
  return url && /^https?:\/\//i.test(url) ? url : undefined;
}
