import { describe, expect, it } from "vitest";
import { pagefindAddress } from "./pagefind";

// Pagefind names a result by its file: "<path>.html", a directory index as
// "<dir>/", and the characters of a name as the file name has them.
describe("pagefindAddress", () => {
  it("drops the file extension the site's addresses leave out", () => {
    expect(pagefindAddress("/guide.html")).toBe("/guide");
    expect(pagefindAddress("/guide/authoring/callouts.html")).toBe(
      "/guide/authoring/callouts",
    );
    expect(pagefindAddress("/api/pkg/v1.0/Queue/put.html")).toBe(
      "/api/pkg/v1.0/Queue/put",
    );
  });

  it("keeps a directory index at its slash", () => {
    expect(pagefindAddress("/")).toBe("/");
    expect(pagefindAddress("/api/pkg/v1.0/")).toBe("/api/pkg/v1.0/");
    expect(pagefindAddress("/api/pkg/v1.0/index/")).toBe(
      "/api/pkg/v1.0/index/",
    );
    expect(pagefindAddress("/blog/index.html")).toBe("/blog/");
  });

  it("spells a name as the site's links do", () => {
    expect(pagefindAddress("/api/pkg/total$.html")).toBe("/api/pkg/total%24");
    expect(pagefindAddress("/api/pkg/count(pets).html")).toBe(
      "/api/pkg/count(pets)",
    );
    expect(pagefindAddress("/api/pkg/a%7Cb.html")).toBe("/api/pkg/a%7Cb");
    expect(pagefindAddress("/api/pkg/find%20pets%3Call%3E.html")).toBe(
      "/api/pkg/find%20pets%3Call%3E",
    );
    expect(pagefindAddress("/caf%C3%A9.html")).toBe("/caf%C3%A9");
  });

  it("keeps the anchor of a sub-result and the origin", () => {
    expect(pagefindAddress("/guide.html#setup")).toBe("/guide#setup");
    expect(pagefindAddress("https://example.org/docs/api/x/$.html#m-a")).toBe(
      "https://example.org/docs/api/x/%24#m-a",
    );
  });
});
