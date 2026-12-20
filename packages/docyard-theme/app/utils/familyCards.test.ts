import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { familyCards } from "./familyCards";

describe("familyCards", () => {
  it("keeps the sites in order, each field on one line", () => {
    expect(
      familyCards([
        {
          label: " Laco\n tools ",
          to: "https://docs.khws.io/laco/",
          description: "Flexible\n\tconfiguration.",
          icon: "i-lucide-braces",
        },
        { label: "Expath", to: "https://docs.khws.io/expath" },
      ]),
    ).toEqual([
      {
        label: "Laco tools",
        to: "https://docs.khws.io/laco/",
        description: "Flexible configuration.",
        icon: "i-lucide-braces",
      },
      { label: "Expath", to: "https://docs.khws.io/expath" },
    ]);
  });

  it("drops a site without a label or an address", () => {
    expect(
      familyCards([
        { label: " ", to: "https://docs.khws.io/a/" },
        { label: "B", to: "\n" },
        { label: "C", to: "https://docs.khws.io/c/", description: " " },
      ]),
    ).toEqual([{ label: "C", to: "https://docs.khws.io/c/" }]);
  });

  it("is empty without sites", () => {
    expect(familyCards(undefined)).toEqual([]);
    expect(familyCards([])).toEqual([]);
  });
});

describe("the cards and their Markdown list the same sites", () => {
  const source = (path: string) =>
    readFileSync(new URL(path, import.meta.url), "utf8");

  it("the component takes its cards from familyCards", () => {
    const vue = source("../components/DocyardFamilySites.global.vue");
    expect(vue).toMatch(
      /import \{ familyCards \} from "\.\.\/utils\/familyCards"/,
    );
    expect(vue).toMatch(/familyCards\(appConfig\.docyard\?\.family\?\.sites\)/);
  });

  it("the Markdown handler takes its lines from familyCards", () => {
    const handlers = source("../../nitro/markdown/handlers.ts");
    expect(handlers).toMatch(
      /import \{ familyCards[^}]*\} from "\.\.\/\.\.\/app\/utils\/familyCards"/,
    );
    expect(handlers).toMatch(/familyCards\(sites\)/);
  });
});
