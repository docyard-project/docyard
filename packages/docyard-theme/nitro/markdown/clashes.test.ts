import { describe, expect, it } from "vitest";
import { markdownClashes } from "./clashes";

describe("markdownClashes", () => {
  it("finds files at Markdown addresses", () => {
    expect(
      markdownClashes(
        [
          "guide/elements.md",
          "notes.md",
          "index.md",
          "api/pkg.md",
          "img/a.png",
        ],
        ["/guide/elements", "/", "/api/pkg", "/other"],
      ),
    ).toEqual([
      { file: "guide/elements.md", page: "/guide/elements" },
      { file: "index.md", page: "/" },
      { file: "api/pkg.md", page: "/api/pkg" },
    ]);
  });

  it("finds nothing for a page without Markdown", () => {
    expect(markdownClashes(["notes.md"], ["/guide"])).toEqual([]);
  });

  it("matches a file name to the escaped address of a page", () => {
    expect(markdownClashes(["my file.md"], ["/my%20file"])).toEqual([
      { file: "my file.md", page: "/my%20file" },
    ]);
  });
});
