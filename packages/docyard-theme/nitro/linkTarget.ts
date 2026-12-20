// An address as the target of a Markdown link or the <loc> of a sitemap:
// every character that a URL is not written with (KEEP) is percent-encoded,
// among them the space, the parentheses and angle brackets that would end a
// link early, the backslash and the backtick, and anything beyond ASCII.
// A "%" stays as written, so an escape that is already there is not encoded
// twice. The brackets stay for the address of a host written as an IPv6
// address. nuxt.config.ts reaches this file through sitemap.ts, so it
// imports nothing.
const KEEP = /[A-Za-z0-9\-._~:/?#@!$&*+,;=%'[\]]/;

export function linkTarget(address: string): string {
  let out = "";
  for (const char of address) {
    out += KEEP.test(char) ? char : encodeChar(char);
  }
  return out;
}

// One character as UTF-8 escapes; a lone surrogate, which has no UTF-8
// form, as the replacement character.
function encodeChar(char: string): string {
  try {
    return encodeURIComponent(char).replace(/[()]/g, (c) =>
      c === "(" ? "%28" : "%29",
    );
  } catch {
    return "%EF%BF%BD";
  }
}
