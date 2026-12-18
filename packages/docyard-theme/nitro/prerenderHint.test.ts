import { describe, it, expect } from "vitest";
import {
  CONTENT_UNREADABLE,
  carriesLinks,
  contentHint,
  contentUnreadable,
  prerenderHint,
} from "./prerenderHint";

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

describe("contentHint", () => {
  const page = {
    statusCode: 200,
    headers: { "content-type": "text/html;charset=utf-8" },
  };
  interface Event {
    headers: Record<string, string>;
    sent: string[];
  }
  const event = (prerender?: string, more: Record<string, string> = {}) => ({
    headers: {
      ...(prerender ? { "x-nitro-prerender": prerender } : {}),
      ...more,
    },
    sent: [] as string[],
  });
  const hook = (read: () => Promise<string[]>) =>
    contentHint<Event>({
      read,
      header: (e, name) => e.headers[name],
      send: (e, value) => e.sent.push(value),
    });

  it("names the pages to the prerenderer's own request only", async () => {
    const run = hook(async () => ["/direct"]);
    // A request the server makes itself without Nitro's header never
    // reaches the prerenderer.
    const inner = event();
    await run(page, { event: inner });
    expect(inner.sent).toEqual([]);
    const outer = event("/guide");
    await run(page, { event: outer });
    expect(outer.sent).toEqual([prerenderHint(["/direct"])]);
    // Once is enough.
    const next = event("/other");
    await run(page, { event: next });
    expect(next.sent).toEqual([]);
  });

  // Nuxt's error handler renders the error page with a request of its own
  // that carries every header of the failed request, Nitro's included, and
  // that page answers 200. Its response never reaches the prerenderer, which
  // gets the failed page's 404 or 500 and reads no links from it.
  it("skips the error page Nuxt renders for a failed request", async () => {
    const run = hook(async () => ["/direct"]);
    const error = event("/missing", { "x-nuxt-error": "true" });
    await run(page, { event: error });
    expect(error.sent).toEqual([]);
    const later = event("/guide");
    await run(page, { event: later });
    expect(later.sent).toEqual([prerenderHint(["/direct"])]);
  });

  it("skips a response whose links the prerenderer ignores", async () => {
    const run = hook(async () => ["/direct"]);
    const payload = event("/guide/_payload.json");
    await run(
      { statusCode: 200, headers: { "content-type": "application/json" } },
      { event: payload },
    );
    expect(payload.sent).toEqual([]);
    const later = event("/guide");
    await run(page, { event: later });
    expect(later.sent).toEqual([prerenderHint(["/direct"])]);
  });

  it("fails the page, marked, when the content pages cannot be read", async () => {
    const run = hook(async () => {
      throw new Error("no database");
    });
    const failed = run(page, { event: event("/") });
    await expect(failed).rejects.toMatchObject({
      statusCode: 500,
      statusMessage: CONTENT_UNREADABLE,
    });
  });
});

describe("contentUnreadable", () => {
  it("finds the page the content query failed on", () => {
    const route = (statusMessage?: string) => ({
      route: "/",
      error: Object.assign(new Error("[500]"), { statusMessage }),
    });
    expect(
      contentUnreadable([route("Not Found"), route(CONTENT_UNREADABLE)]),
    ).toBe(true);
    expect(contentUnreadable([route("Server Error"), { route: "/x" }])).toBe(
      false,
    );
    expect(contentUnreadable([])).toBe(false);
  });
});
