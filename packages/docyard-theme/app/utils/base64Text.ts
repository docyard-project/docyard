/**
 * Decodes base64-encoded UTF-8 text, as license cards and notebook outputs
 * carry it through Markdown attributes. Input that is not base64 or not UTF-8
 * gives "", so a broken attribute shows no text rather than breaking the page.
 * atob and TextDecoder exist in browsers, Node, and edge runtimes alike.
 */
export function decodeBase64Utf8(base64: string): string {
  try {
    const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return "";
  }
}
