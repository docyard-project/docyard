import { existsSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { compileScript, parse } from "vue/compiler-sfc";
import {
  basePathOnTargetLinks,
  isLinkComponent,
} from "../../modules/lib/linkComponent";

// The package exports neither its files nor its package.json, so the file is
// looked up in the node_modules directories above this one.
const file = createRequire(import.meta.url)
  .resolve.paths("@nuxt/ui")!
  .map((dir) => join(dir, "@nuxt/ui/dist/runtime/components/Link.vue"))
  .find((path) => existsSync(path))!;

describe("the base path of links with a target", () => {
  it("is added to the installed version of Nuxt UI's link", () => {
    const code = basePathOnTargetLinks(readFileSync(file, "utf8"));
    expect(code).not.toContain("href: String(to)");
    expect(code.split("href: siteHref(String(to))")).toHaveLength(3);
    const { descriptor, errors } = parse(code);
    expect(errors).toEqual([]);
    expect(() => compileScript(descriptor, { id: "link" })).not.toThrow();
  });

  it("fails when the component no longer has the expected code", () => {
    expect(() => basePathOnTargetLinks("<template />")).toThrow(
      "Link.vue of @nuxt/ui has changed",
    );
  });

  it("changes the component only, not its blocks or other components", () => {
    const base = "/x/node_modules/@nuxt/ui/dist/runtime/components/";
    expect(isLinkComponent(`${base}Link.vue`)).toBe(true);
    expect(isLinkComponent(`${base}Link.vue?vue&type=script`)).toBe(false);
    expect(isLinkComponent(`${base}LinkBase.vue`)).toBe(false);
    expect(isLinkComponent(`${base}prose/Link.vue`)).toBe(false);
  });
});
