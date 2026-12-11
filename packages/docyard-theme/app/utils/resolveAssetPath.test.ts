import { describe, it, expect, vi, afterEach } from "vitest";
import { resolveAssetPath } from "./resolveAssetPath";

/** Stub the Nuxt `useRuntimeConfig` auto-import to report a given baseURL. */
function withBaseURL(baseURL: string) {
  vi.stubGlobal("useRuntimeConfig", () => ({ app: { baseURL } }));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("resolveAssetPath", () => {
  it("passes through undefined/empty input", () => {
    withBaseURL("/docyard/");
    expect(resolveAssetPath(undefined)).toBeUndefined();
    expect(resolveAssetPath("")).toBe("");
  });
  it("leaves external and relative URLs untouched", () => {
    withBaseURL("/docyard/");
    expect(resolveAssetPath("https://x.dev/a.svg")).toBe("https://x.dev/a.svg");
    expect(resolveAssetPath("//cdn/a.svg")).toBe("//cdn/a.svg");
    expect(resolveAssetPath("img/a.svg")).toBe("img/a.svg");
  });
  it("returns root-relative paths unchanged when base is '/'", () => {
    withBaseURL("/");
    expect(resolveAssetPath("/diagram.svg")).toBe("/diagram.svg");
  });
  it("prefixes root-relative paths with a non-root base", () => {
    withBaseURL("/docyard/");
    expect(resolveAssetPath("/diagram.svg")).toBe("/docyard/diagram.svg");
  });
  it("normalizes a base without a trailing slash", () => {
    withBaseURL("/docyard");
    expect(resolveAssetPath("/diagram.svg")).toBe("/docyard/diagram.svg");
  });
  it("does not double-prefix a path already under the base", () => {
    withBaseURL("/docyard/");
    expect(resolveAssetPath("/docyard/diagram.svg")).toBe(
      "/docyard/diagram.svg",
    );
  });
  it("does not treat a partial base-segment match as already prefixed", () => {
    // "/docyard/…" shares a prefix with base "/doc" but is not under it; the
    // trailing-slash normalization keeps these distinct.
    withBaseURL("/doc");
    expect(resolveAssetPath("/docyard/diagram.svg")).toBe(
      "/doc/docyard/diagram.svg",
    );
  });
  it("falls back to '/' when baseURL is empty", () => {
    withBaseURL("");
    expect(resolveAssetPath("/diagram.svg")).toBe("/diagram.svg");
  });
});
