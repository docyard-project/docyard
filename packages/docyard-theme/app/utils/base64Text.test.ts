import { describe, expect, it } from "vitest";
import { decodeBase64Utf8 } from "./base64Text";

describe("decodeBase64Utf8", () => {
  it("decodes UTF-8 text with quotes and line breaks", () => {
    const text = 'Copyright © 2026\n"Licensor" shall mean…';
    const base64 = btoa(String.fromCharCode(...new TextEncoder().encode(text)));
    expect(decodeBase64Utf8(base64)).toBe(text);
  });
  it("gives an empty text for input that is not base64", () => {
    expect(decodeBase64Utf8("not base64!")).toBe("");
  });
  it("gives an empty text for an empty input", () => {
    expect(decodeBase64Utf8("")).toBe("");
  });
});
