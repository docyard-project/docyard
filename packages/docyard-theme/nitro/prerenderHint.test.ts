import { describe, it, expect } from "vitest";
import { carriesLinks, prerenderHint } from "./prerenderHint";

// What Nitro's prerenderer does with the header: it splits it at commas,
// decodes each part with decodeURIComponent, and prerenders the route
// decodeURI gives of that.
function routesOf(header: string): string[] {
  return header
    .split(",")
    .map((part) => decodeURIComponent(part.trim()))
    .filter(Boolean)
    .map((link) => decodeURI(link));
}

describe("prerenderHint", () => {
  it("names each path", () => {
    expect(
      routesOf(prerenderHint(["/", "/guide", "/guide/configuration"])),
    ).toEqual(["/", "/guide", "/guide/configuration"]);
  });

  it("keeps a comma inside a path", () => {
    const header = prerenderHint(["/a,b", "/c"]);
    expect(header.split(",")).toHaveLength(2);
    expect(routesOf(header)).toEqual(["/a,b", "/c"]);
  });

  it("spells a path as a link does, escapes and all", () => {
    // The crawler finds a page through its link, which escapes what encodeURI
    // escapes; the hint gives Nitro the same spelling.
    const header = prerenderHint(["/café", "/two words"]);
    expect(
      header.split(",").map((part) => decodeURIComponent(part.trim())),
    ).toEqual(["/caf%C3%A9", "/two%20words"]);
    expect(routesOf(header)).toEqual(["/café", "/two words"]);
  });

  it("is empty without paths", () => {
    expect(prerenderHint([])).toBe("");
  });
});

describe("carriesLinks", () => {
  it("holds for a page Nitro reads links from", () => {
    expect(
      carriesLinks({
        statusCode: 200,
        headers: { "content-type": "text/html;charset=utf-8" },
      }),
    ).toBe(true);
  });

  it("does not hold for a page's payload", () => {
    expect(
      carriesLinks({
        statusCode: 200,
        headers: { "content-type": "application/json;charset=utf-8" },
      }),
    ).toBe(false);
  });

  it("does not hold for an error page, whose links Nitro ignores", () => {
    expect(
      carriesLinks({
        statusCode: 404,
        headers: { "content-type": "text/html;charset=utf-8" },
      }),
    ).toBe(false);
  });

  it("does not hold without a type", () => {
    expect(carriesLinks({ statusCode: 200 })).toBe(false);
  });
});
