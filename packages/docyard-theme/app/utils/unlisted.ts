// The head of a content page whose front matter has `unlisted: true`: a robots
// tag that asks search engines not to list it. The sitemap leaves the page out
// for the same tag. Any other value, a string such as "true" included, leaves
// the page listed.
export function unlistedHead(frontmatter: { unlisted?: unknown }): {
  meta: { name: string; content: string }[];
} {
  return {
    meta:
      frontmatter.unlisted === true
        ? [{ name: "robots", content: "noindex" }]
        : [],
  };
}

// The head of the blog or papers listing. The app has both pages on every
// site, so one without entries gets a robots tag that asks search engines not
// to list it, and the sitemap leaves it out for the same tag. Entries that
// could not be loaded (null or undefined) are not taken for none.
export function emptyListingHead(
  entries: readonly unknown[] | null | undefined,
): {
  meta: { name: string; content: string }[];
} {
  return {
    meta: entries?.length === 0 ? [{ name: "robots", content: "noindex" }] : [],
  };
}
