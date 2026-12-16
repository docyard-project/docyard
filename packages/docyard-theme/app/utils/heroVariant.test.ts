import { describe, expect, it } from "vitest";
import { resolveHeroVariant } from "./heroVariant";

describe("resolveHeroVariant", () => {
  it("defaults to the standard layout", () => {
    expect(resolveHeroVariant(undefined)).toBe("standard");
  });

  it("accepts each layout", () => {
    for (const variant of [
      "standard",
      "featured",
      "minimal",
      "search",
      "none",
    ]) {
      expect(resolveHeroVariant(variant)).toBe(variant);
    }
  });

  it("rejects the removed centered layout and names its replacement", () => {
    expect(() => resolveHeroVariant("centered")).toThrow(
      /hero\.variant "centered" was removed.*"standard"/,
    );
  });

  it("rejects an unknown layout and lists the accepted ones", () => {
    expect(() => resolveHeroVariant("wide")).toThrow(
      /hero\.variant "wide".*standard, featured, minimal, search, none/,
    );
  });
});
