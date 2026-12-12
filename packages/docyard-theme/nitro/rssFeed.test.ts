import { describe, expect, it } from "vitest";
import { buildRssFeed, feedSiteUrl } from "./rssFeed";

describe("buildRssFeed", () => {
  it("builds a valid-shaped RSS 2.0 document", () => {
    const xml = buildRssFeed({
      title: "My Blog",
      description: "Updates",
      siteUrl: "https://example.com",
      items: [
        {
          title: "Hello world",
          path: "/blog/hello-world",
          description: "First post",
          date: "2026-01-01",
        },
      ],
    });
    expect(xml).toContain('<?xml version="1.0" encoding="UTF-8"?>');
    expect(xml).toContain("<title>My Blog</title>");
    expect(xml).toContain("<link>https://example.com</link>");
    expect(xml).toContain("<item>");
    expect(xml).toContain("<title>Hello world</title>");
    expect(xml).toContain("<link>https://example.com/blog/hello-world</link>");
    expect(xml).toContain("<description>First post</description>");
    expect(xml).toContain("<pubDate>Thu, 01 Jan 2026 00:00:00 GMT</pubDate>");
  });

  it("escapes XML-significant characters in titles", () => {
    const xml = buildRssFeed({
      title: "A & B",
      description: "",
      siteUrl: "https://example.com",
      items: [{ title: '<Tags> & "quotes"', path: "/blog/x" }],
    });
    expect(xml).toContain("A &amp; B");
    expect(xml).toContain("&lt;Tags&gt; &amp; &quot;quotes&quot;");
  });

  it("renders multiple items in order", () => {
    const xml = buildRssFeed({
      title: "My Blog",
      description: "Updates",
      siteUrl: "https://example.com",
      items: [
        { title: "First", path: "/blog/first" },
        { title: "Second", path: "/blog/second" },
      ],
    });
    expect(xml.indexOf("First")).toBeLessThan(xml.indexOf("Second"));
    expect(xml.match(/<item>/g)).toHaveLength(2);
  });

  it("omits pubDate for a missing or invalid date instead of emitting garbage", () => {
    const xml = buildRssFeed({
      title: "My Blog",
      description: "",
      siteUrl: "https://example.com",
      items: [
        { title: "No date", path: "/blog/no-date" },
        { title: "Bad date", path: "/blog/bad-date", date: "not a date" },
      ],
    });
    expect(xml).not.toContain("<pubDate>");
    expect(xml).not.toContain("Invalid Date");
  });
});

describe("feedSiteUrl", () => {
  it("joins the site origin and the base path", () => {
    expect(
      feedSiteUrl("https://docs.example.org", "/pets/", "http://localhost"),
    ).toBe("https://docs.example.org/pets");
    expect(feedSiteUrl("https://example.org/", "/", "http://localhost")).toBe(
      "https://example.org",
    );
  });
  it("falls back to the request origin without a site url", () => {
    expect(feedSiteUrl(undefined, "/pets/", "http://localhost:3000")).toBe(
      "http://localhost:3000/pets",
    );
  });
});
