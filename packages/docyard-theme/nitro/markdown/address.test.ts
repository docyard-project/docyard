import { describe, expect, it } from "vitest";
import {
  headerPath,
  markdownAddress,
  pagePathOf,
  siteAddress,
} from "./address";

describe("markdownAddress", () => {
  it("adds .md to a page path", () => {
    expect(markdownAddress("/")).toBe("/index.md");
    expect(markdownAddress("/docs")).toBe("/docs.md");
    expect(markdownAddress("/docs/")).toBe("/docs.md");
    expect(markdownAddress("/api/pkg/v2.0/")).toBe("/api/pkg/v2.0.md");
    expect(markdownAddress("/api/pkg/f%3Ag")).toBe("/api/pkg/f%3Ag.md");
    expect(markdownAddress("/v1")).toBe("/v1.md");
  });

  it("treats a dotted last segment as a page name", () => {
    expect(markdownAddress("/releases/v1.2")).toBe("/releases/v1.2.md");
  });
});

describe("pagePathOf", () => {
  it("maps a Markdown address back", () => {
    expect(pagePathOf("/index.md")).toBe("/");
    expect(pagePathOf("/docs.md")).toBe("/docs");
    expect(pagePathOf("/api/pkg/v2.0.md")).toBe("/api/pkg/v2.0");
    expect(pagePathOf("/docs")).toBeNull();
    expect(pagePathOf("/.md")).toBeNull();
  });

  it("maps a dotted page name back", () => {
    expect(pagePathOf("/releases/v1.2.md")).toBe("/releases/v1.2");
  });

  it("finds no page for a file named only .md below the root", () => {
    expect(pagePathOf("/docs/.md")).toBeNull();
  });
});

describe("siteAddress", () => {
  it("builds links below the base path", () => {
    expect(siteAddress("/docs.md", "/", "")).toBe("/docs.md");
    expect(siteAddress("/docs.md", "/repo/", "")).toBe("/repo/docs.md");
    expect(siteAddress("/docs.md", "/repo/", "https://example.org")).toBe(
      "https://example.org/repo/docs.md",
    );
    expect(siteAddress("/", "/repo/", "https://example.org")).toBe(
      "https://example.org/repo/",
    );
  });

  it("accepts a base path without its trailing slash", () => {
    expect(siteAddress("/docs.md", "/repo", "")).toBe("/repo/docs.md");
  });
});

describe("headerPath", () => {
  it("escapes what a header cannot carry and keeps existing escapes", () => {
    expect(headerPath("/guide")).toBe("/guide");
    expect(headerPath("/über")).toBe("/%C3%BCber");
    expect(headerPath("/api/pkg/f%3Ag")).toBe("/api/pkg/f%3Ag");
    expect(headerPath("/a%20b c/ü%C3%BC")).toBe("/a%20b%20c/%C3%BC%C3%BC");
  });
});
