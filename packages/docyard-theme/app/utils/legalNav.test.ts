import { describe, expect, it } from "vitest";
import { withoutLegalSection } from "./legalNav";

describe("withoutLegalSection", () => {
  it("drops the /legal section and its pages", () => {
    const result = withoutLegalSection([
      { title: "Getting Started", path: "/getting-started" },
      {
        title: "Legal",
        path: "/legal",
        children: [{ title: "License", path: "/legal/license" }],
      },
      { title: "API", path: "/api" },
    ]);
    expect(result.map((item) => item.path)).toEqual([
      "/getting-started",
      "/api",
    ]);
  });

  it("drops the legal section of an archived version's tree", () => {
    const result = withoutLegalSection([
      { title: "Guide", path: "/v1.0/guide" },
      { title: "Legal", path: "/v1.0/legal" },
    ]);
    expect(result.map((item) => item.path)).toEqual(["/v1.0/guide"]);
  });

  it("keeps sections that only start with the word", () => {
    const result = withoutLegalSection([
      { title: "Legalese", path: "/legalese" },
      { title: "Docs", path: "/docs" },
    ]);
    expect(result.map((item) => item.path)).toEqual(["/legalese", "/docs"]);
  });
});
