import { describe, expect, it } from "vitest";
import { resolveBottomPlacement } from "./tocPlacement";

describe("resolveBottomPlacement", () => {
  it("keeps the rail by default", () => {
    expect(resolveBottomPlacement({})).toBe("rail");
    expect(
      resolveBottomPlacement({ bottomPlacement: "rail", tocPlacement: "rail" }),
    ).toBe("rail");
  });

  it("moves rail links to the article when the rail is hidden", () => {
    expect(
      resolveBottomPlacement({
        bottomPlacement: "rail",
        tocPlacement: "sidebar",
      }),
    ).toBe("article");
  });

  it("keeps the article placement", () => {
    expect(resolveBottomPlacement({ bottomPlacement: "article" })).toBe(
      "article",
    );
  });

  it("uses the breadcrumb row only when breadcrumbs show", () => {
    expect(
      resolveBottomPlacement({ bottomPlacement: "header", breadcrumbs: "bar" }),
    ).toBe("header");
    expect(
      resolveBottomPlacement({
        bottomPlacement: "header",
        breadcrumbs: "none",
      }),
    ).toBe("article");
    expect(
      resolveBottomPlacement({
        bottomPlacement: "header",
        breadcrumbs: "inline",
        pageHasBreadcrumbs: false,
      }),
    ).toBe("article");
  });
});
