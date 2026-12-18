import { describe, expect, it } from "vitest";
import { unlistedHead } from "./unlisted";

describe("unlistedHead", () => {
  it("asks search engines not to list a page with unlisted: true", () => {
    expect(unlistedHead({ unlisted: true })).toEqual({
      meta: [{ name: "robots", content: "noindex" }],
    });
  });

  it("leaves every other page listed", () => {
    for (const unlisted of [undefined, false, "true", "yes", 1, null]) {
      expect(unlistedHead({ unlisted })).toEqual({ meta: [] });
    }
    expect(unlistedHead({})).toEqual({ meta: [] });
  });
});
