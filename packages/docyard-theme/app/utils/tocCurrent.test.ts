import { describe, expect, it } from "vitest";
import { flattenTocIds, pickCurrentHeading } from "./tocCurrent";

const ids = ["intro", "setup", "setup-linux", "usage"];
const tops: Record<string, number> = {
  intro: -900,
  setup: -400,
  "setup-linux": -100,
  usage: 1200,
};
const topOf = (id: string) => tops[id];

describe("flattenTocIds", () => {
  it("lists nested headings in document order", () => {
    expect(
      flattenTocIds([
        {
          id: "a",
          text: "A",
          depth: 2,
          children: [{ id: "a1", text: "A1", depth: 3 }],
        },
        { id: "b", text: "B", depth: 2 },
      ]),
    ).toEqual(["a", "a1", "b"]);
  });
});

describe("pickCurrentHeading", () => {
  it("picks the topmost heading in view, in document order", () => {
    expect(pickCurrentHeading(ids, ["usage", "setup"], topOf)).toBe("setup");
  });

  it("falls back to the last heading above the viewport", () => {
    expect(pickCurrentHeading(ids, [], topOf)).toBe("setup-linux");
  });

  it("is null before the first heading is reached", () => {
    expect(pickCurrentHeading(ids, [], () => 300)).toBeNull();
  });

  it("skips headings missing from the page", () => {
    expect(
      pickCurrentHeading(ids, [], (id) => (id === "setup" ? -50 : undefined)),
    ).toBe("setup");
  });
});
