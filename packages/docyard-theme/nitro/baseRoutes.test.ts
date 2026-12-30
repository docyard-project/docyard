import { describe, expect, it } from "vitest";
import { repeatedRoutes } from "./baseRoutes";

const waiting = new Set(["/", "/guide", "/docs/x", "/caf%C3%A9", "/a b"]);
const repeated = (route: string, base = "/docs/") =>
  repeatedRoutes(base, () => waiting)(route);

describe("repeatedRoutes", () => {
  it("finds a waiting route below the base path", () => {
    expect(repeated("/docs/guide")).toBe(true);
    expect(repeated("/docs/guide", "/docs")).toBe(true);
  });

  it("finds the home page with and without its slash", () => {
    expect(repeated("/docs/")).toBe(true);
    expect(repeated("/docs")).toBe(true);
  });

  it("finds a route in either spelling", () => {
    expect(repeated("/docs/caf%C3%A9")).toBe(true);
    expect(repeated("/docs/café")).toBe(true);
    expect(repeated("/docs/a b")).toBe(true);
    expect(repeated("/docs/a%20b")).toBe(true);
  });

  it("keeps the routes themselves and the pages only a link leads to", () => {
    expect(repeated("/guide")).toBe(false);
    expect(repeated("/docs/missing")).toBe(false);
    expect(repeated("/docsify/guide")).toBe(false);
    expect(repeated("/docs/100%")).toBe(false);
  });

  it("keeps a page whose own path starts with the base path", () => {
    expect(repeated("/docs/docs/x")).toBe(false);
  });

  it("finds nothing on a site at the root", () => {
    expect(repeated("/guide", "/")).toBe(false);
  });

  // Nitro takes a route out of the set, decodes it, and asks about it; then
  // it asks about each link of the page, spelled as the page spells it.
  it("finds a route that has left the set", () => {
    const routes = new Set(["/caf%C3%A9"]);
    const ignore = repeatedRoutes("/docs/", () => routes);
    routes.delete("/caf%C3%A9");
    expect(ignore("/café")).toBe(false);
    expect(ignore("/docs/caf%C3%A9")).toBe(true);
    expect(ignore("/docs/café")).toBe(true);
  });
});
