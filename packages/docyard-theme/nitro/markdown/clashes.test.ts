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

  it("compares decoded names, whatever the case of the escapes", () => {
    expect(
      markdownClashes(
        ["a#b.md", "\u00e9.md", "k[x: y].md"],
        ["/a%23b", "/%c3%a9", "/k%5Bx%3A%20y%5D"],
      ),
    ).toEqual([
      { file: "a#b.md", page: "/a%23b" },
      { file: "\u00e9.md", page: "/%c3%a9" },
      { file: "k[x: y].md", page: "/k%5Bx%3A%20y%5D" },
    ]);
  });

  it("does not match a file whose name holds a literal escape", () => {
    expect(markdownClashes(["a%20b.md"], ["/a%20b"])).toEqual([]);
    expect(markdownClashes(["a b.md"], ["/a%20b"])).toEqual([
      { file: "a b.md", page: "/a%20b" },
    ]);
  });

  it("keeps an escaped slash out of the folder structure", () => {
    expect(markdownClashes(["a/b.md"], ["/a%2Fb"])).toEqual([]);
  });

  it("reads a page path that is not valid escapes as it is", () => {
    expect(markdownClashes(["100%.md"], ["/100%"])).toEqual([
      { file: "100%.md", page: "/100%" },
    ]);
  });
});
