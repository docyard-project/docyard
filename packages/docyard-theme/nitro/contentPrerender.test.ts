import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import {
  resolveContentPrerender,
  type RenderMode,
  type RenderTarget,
} from "./resolve";

// The command decides from the same cases which route rules to check
// (Render.PrerendersEveryContentPage in internal/config), so the two agree
// on which sites prerender every content page.
const here = dirname(fileURLToPath(import.meta.url));
const fixture = JSON.parse(
  readFileSync(
    join(here, "../../docyard/internal/config/testdata/content-prerender.json"),
    "utf8",
  ),
) as {
  cases: {
    mode: RenderMode;
    target: RenderTarget;
    contentRuntime: string;
    every: boolean;
  }[];
};

describe("resolveContentPrerender", () => {
  it("agrees with the command on every case", () => {
    expect(fixture.cases.length).toBeGreaterThan(0);
    for (const c of fixture.cases) {
      expect(
        resolveContentPrerender(c.mode, c.target, c.contentRuntime),
        `${c.mode} on ${c.target} with ${c.contentRuntime} content`,
      ).toBe(c.every);
    }
  });
});
