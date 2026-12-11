import { describe, it, expect, vi, beforeEach } from "vitest";

// Mock the native FFI layer so these tests never load the shared library.
// `vi.mock` is hoisted above the imports, so the mock fn is created via
// `vi.hoisted` (and `mock`-prefixed) to be safely referenced in the factory.
const { mockExtractRaw } = vi.hoisted(() => ({
  mockExtractRaw: vi.fn<(configPath: string) => string>(),
}));
vi.mock("./ffi.js", () => ({ extractRaw: mockExtractRaw }));

import { extract } from "./api.js";

beforeEach(() => {
  mockExtractRaw.mockReset();
});

describe("extract", () => {
  it("parses and returns the array of docs files", () => {
    const files = [
      {
        docyard: "1",
        language: "python",
        name: "pkg",
        version: "1.0",
        items: [],
      },
    ];
    mockExtractRaw.mockReturnValue(JSON.stringify(files));
    expect(extract("docyard.toml")).toEqual(files);
    expect(mockExtractRaw).toHaveBeenCalledWith("docyard.toml");
  });

  it("throws when the extractor reports an error object", () => {
    mockExtractRaw.mockReturnValue(JSON.stringify({ error: "boom" }));
    expect(() => extract("c.toml")).toThrow(/extraction failed: boom/);
  });

  it("stringifies a structured error object instead of [object Object]", () => {
    mockExtractRaw.mockReturnValue(
      JSON.stringify({ error: { code: 123, message: "nope" } }),
    );
    expect(() => extract("c.toml")).toThrow(
      /extraction failed: \{"code":123,"message":"nope"\}/,
    );
  });

  it("returns an empty array unchanged", () => {
    mockExtractRaw.mockReturnValue("[]");
    expect(extract("c.toml")).toEqual([]);
  });

  it("throws a descriptive error (with the raw output) for non-JSON", () => {
    mockExtractRaw.mockReturnValue("panic: boom\nnot json");
    expect(() => extract("c.toml")).toThrow(
      /failed to parse extractor response: panic: boom/,
    );
  });

  it("truncates an oversized raw response in the error message", () => {
    const huge = "x".repeat(5000); // not valid JSON
    mockExtractRaw.mockReturnValue(huge);
    let caught: unknown;
    try {
      extract("c.toml");
    } catch (e) {
      caught = e;
    }
    const message = (caught as Error).message;
    expect(message).toContain("… (truncated)");
    // Prefix + 1000-char preview + marker, nowhere near the 5000-char input.
    expect(message.length).toBeLessThan(1100);
  });

  it("throws a clear error for a null FFI response", () => {
    mockExtractRaw.mockReturnValue("null");
    expect(() => extract("c.toml")).toThrow(/unexpected extractor response/);
  });

  it("throws a clear error for a non-object FFI response", () => {
    mockExtractRaw.mockReturnValue("42");
    expect(() => extract("c.toml")).toThrow(/unexpected extractor response/);
  });

  it("throws a clear error for an object without an error field", () => {
    mockExtractRaw.mockReturnValue(JSON.stringify({ unexpected: true }));
    expect(() => extract("c.toml")).toThrow(/unexpected extractor response/);
  });
});
