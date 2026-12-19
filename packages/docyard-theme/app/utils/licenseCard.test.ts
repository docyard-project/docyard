import { describe, expect, it } from "vitest";
import { webLink } from "./licenseCard";

describe("webLink", () => {
  it("keeps http and https links", () => {
    expect(webLink("https://example.org/LICENSE")).toBe(
      "https://example.org/LICENSE",
    );
    expect(webLink("http://example.org")).toBe("http://example.org");
  });
  it("drops script and other schemes", () => {
    expect(webLink("javascript:alert(1)")).toBeUndefined();
    expect(webLink("JaVaScRiPt:alert(1)")).toBeUndefined();
    expect(webLink("data:text/html,x")).toBeUndefined();
    expect(webLink(undefined)).toBeUndefined();
  });
});
