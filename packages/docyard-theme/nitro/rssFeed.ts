export interface RssItem {
  title: string;
  path: string;
  description?: string;
  date?: string;
}
export interface RssFeedInput {
  title: string;
  description: string;
  siteUrl: string;
  items: RssItem[];
}

function escapeXml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&apos;");
}

/**
 * Hand-rolled RSS 2.0 XML — avoids pulling in the `feed`/`rss` npm package
 * (and the site-package.json wiring a real dependency would need) for
 * something this small, not a hard technical constraint.
 */
export function buildRssFeed(input: RssFeedInput): string {
  const items = input.items
    .map((item) => {
      const link = `${input.siteUrl}${item.path}`;
      // A malformed frontmatter `date:` must not produce an invalid RSS
      // document (`<pubDate>Invalid Date</pubDate>`) — omit the tag instead.
      const parsedDate = item.date ? new Date(item.date) : undefined;
      const pubDate =
        parsedDate && !isNaN(parsedDate.getTime())
          ? `<pubDate>${parsedDate.toUTCString()}</pubDate>`
          : "";
      return `    <item>
      <title>${escapeXml(item.title)}</title>
      <link>${escapeXml(link)}</link>
      <guid>${escapeXml(link)}</guid>
      ${pubDate}
      <description>${escapeXml(item.description ?? "")}</description>
    </item>`;
    })
    .join("\n");

  return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>${escapeXml(input.title)}</title>
    <link>${escapeXml(input.siteUrl)}</link>
    <description>${escapeXml(input.description)}</description>
${items}
  </channel>
</rss>`;
}
