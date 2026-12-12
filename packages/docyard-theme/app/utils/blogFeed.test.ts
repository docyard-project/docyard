import { describe, expect, it } from "vitest";
import { blogFeedHref } from "./blogFeed";

describe("blogFeedHref", () => {
  it("puts the feed under the base path", () => {
    expect(blogFeedHref("/pets/")).toBe("/pets/blog/rss.xml");
    expect(blogFeedHref("/")).toBe("/blog/rss.xml");
  });
});
