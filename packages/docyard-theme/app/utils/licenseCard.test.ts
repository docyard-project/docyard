import { describe, expect, it } from "vitest";
import { decodeLicenseText, webLink } from "./licenseCard";

describe("decodeLicenseText", () => {
  it("decodes UTF-8 text with quotes and line breaks", () => {
    const text = 'Copyright © 2026\n"Licensor" shall mean…';
    const base64 = btoa(String.fromCharCode(...new TextEncoder().encode(text)));
    expect(decodeLicenseText(base64)).toBe(text);
  });
  it("gives an empty text for input that is not base64", () => {
    expect(decodeLicenseText("not base64!")).toBe("");
  });
});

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
