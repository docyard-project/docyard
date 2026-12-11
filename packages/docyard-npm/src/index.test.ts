import { describe, expect, it } from "vitest";
import manifest from "../package.json" with { type: "json" };
import docyardDefault, { core, extract } from "./index.js";

describe("docyard package", () => {
  it("exports core namespace and re-exports", () => {
    expect(core).toBeDefined();
    expect(extract).toBeDefined();
    expect(core.extract).toBe(extract);
    expect(docyardDefault.extract).toBe(extract);
  });

  // The command carries the theme, so installing it must not pull in the
  // theme package and its dependency tree.
  it("does not depend on the theme", () => {
    expect(Object.keys(manifest.dependencies)).toEqual(["@docyard/core"]);
  });
});
