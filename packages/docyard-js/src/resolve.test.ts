import { describe, it, expect, afterEach } from "vitest";
import { fileURLToPath } from "node:url";
import { resolveLibPath } from "./resolve.js";

const original = process.env.DOCYARD_LIB;

afterEach(() => {
  if (original === undefined) delete process.env.DOCYARD_LIB;
  else process.env.DOCYARD_LIB = original;
});

describe("resolveLibPath", () => {
  it("returns DOCYARD_LIB when it points at an existing file", () => {
    // This test file itself is guaranteed to exist.
    const self = fileURLToPath(import.meta.url);
    process.env.DOCYARD_LIB = self;
    expect(resolveLibPath()).toBe(self);
  });

  it("throws when DOCYARD_LIB points at a missing file", () => {
    process.env.DOCYARD_LIB = "/nope/libdocyard.so";
    expect(() => resolveLibPath()).toThrow(/DOCYARD_LIB=.*not found/);
  });

  it("throws a helpful error (naming the platform library) when unset", () => {
    delete process.env.DOCYARD_LIB;
    const libnames = {
      linux: "libdocyard.so",
      darwin: "libdocyard.dylib",
      win32: "docyard.dll",
    } as const;
    const expected = libnames[process.platform as keyof typeof libnames];
    if (expected) {
      // Supported platform: the "not found" message embeds the library name.
      expect(() => resolveLibPath()).toThrow(/shared library not found/);
      expect(() => resolveLibPath()).toThrow(expected);
    } else {
      // Unsupported platform: libname() rejects before the "not found" path.
      expect(() => resolveLibPath()).toThrow(/unsupported platform/);
    }
  });
});
