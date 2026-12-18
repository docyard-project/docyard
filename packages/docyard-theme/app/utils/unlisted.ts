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
