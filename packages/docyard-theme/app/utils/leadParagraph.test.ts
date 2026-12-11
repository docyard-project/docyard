import { describe, expect, it } from "vitest";
import { isAutoDerivedDescription, type MinimarkNode } from "./leadParagraph";

describe("isAutoDerivedDescription", () => {
  it("matches when description is exactly the first paragraph's text", () => {
    const body = {
      value: [
        ["h1", {}, "Concepts"],
        ["p", {}, "These pages explain the ", ["em", {}, "why"], " and how."],
      ] as MinimarkNode[],
    };
    expect(
      isAutoDerivedDescription(body, "These pages explain the why and how."),
    ).toBe(true);
  });

  it("does not match a distinct, hand-authored description", () => {
    const body = {
      value: [
        ["h1", {}, "Concepts"],
        ["p", {}, "These pages explain the why and how."],
      ] as MinimarkNode[],
    };
    expect(
      isAutoDerivedDescription(body, "A completely different summary."),
    ).toBe(false);
  });

  it("does not match when the first block is not a paragraph (e.g. a blockquote)", () => {
    const body = {
      value: [
        ["h1", {}, "Config as Python"],
        ["blockquote", {}, ["p", {}, "Tutorial: Why Mylib?"]],
      ] as MinimarkNode[],
    };
    // @nuxt/content's auto-fill only fires off a top-level `p` node, so this
    // page's description would be empty -- nothing to compare against.
    expect(isAutoDerivedDescription(body, "")).toBe(false);
    expect(isAutoDerivedDescription(body, undefined)).toBe(false);
  });

  it("handles missing body or description gracefully", () => {
    expect(isAutoDerivedDescription(undefined, "text")).toBe(false);
    expect(isAutoDerivedDescription({ value: [] }, "text")).toBe(false);
    expect(
      isAutoDerivedDescription(
        { value: [["p", {}, "text"]] as MinimarkNode[] },
        undefined,
      ),
    ).toBe(false);
  });
});
