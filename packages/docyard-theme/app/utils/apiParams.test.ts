import { describe, expect, it } from "vitest";
import { paramBadges, paramName } from "./apiParams";

describe("paramName", () => {
  it("marks variadic parameters", () => {
    expect(paramName({ name: "args", kind: "var-positional" })).toBe("*args");
    expect(paramName({ name: "options", kind: "var-keyword" })).toBe(
      "**options",
    );
    expect(paramName({ name: "x", kind: "positional" })).toBe("x");
  });
});

describe("paramBadges", () => {
  it("shows where an operation takes a parameter and whether it is required", () => {
    expect(
      paramBadges({ name: "id", kind: "keyword-only", in: "path" }).map(
        (b) => b.label,
      ),
    ).toEqual(["path", "required"]);
    expect(
      paramBadges({
        name: "limit",
        kind: "keyword-only",
        in: "query",
        optional: true,
        default: "20",
      }).map((b) => b.label),
    ).toEqual(["query"]);
  });

  it("marks positional-only and keyword-only parameters", () => {
    expect(
      paramBadges({ name: "job", kind: "positional-only" }).map((b) => b.label),
    ).toEqual(["positional-only"]);
    expect(
      paramBadges({
        name: "retries",
        kind: "keyword-only",
        optional: true,
        default: "3",
      }).map((b) => b.label),
    ).toEqual(["keyword-only"]);
  });

  it("says optional only when there is no default to show", () => {
    expect(
      paramBadges({ name: "label", kind: "prop", optional: true }).map(
        (b) => b.label,
      ),
    ).toEqual(["optional"]);
    expect(
      paramBadges({ name: "label", kind: "prop" }).map((b) => b.label),
    ).toEqual(["required"]);
  });

  it("never calls a variadic parameter required", () => {
    expect(paramBadges({ name: "options", kind: "var-keyword" })).toEqual([]);
  });

  it("is quiet about an ordinary parameter", () => {
    expect(paramBadges({ name: "a", kind: "positional" })).toEqual([]);
  });
});
