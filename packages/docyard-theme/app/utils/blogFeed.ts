/** The blog feed's address under the path the site is served under. */
export function blogFeedHref(baseURL: string): string {
  return `${baseURL.replace(/\/+$/, "")}/blog/rss.xml`;
}
