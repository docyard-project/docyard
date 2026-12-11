import { describe, expect, it } from "vitest";
import { fitMenuSlots } from "./menuFit";

// Entries 100px wide with a 6px gap; the "More" entry is 80px wide.
const widths = [100, 100, 100, 100, 100];
const fit = (available: number, w = widths) =>
  fitMenuSlots(w, available, { gap: 6, moreWidth: 80 });

describe("fitMenuSlots", () => {
  it("keeps every entry when they all fit", () => {
    // 5 * 100 + 4 * 6 = 524
    expect(fit(524)).toBe(5);
    expect(fit(900)).toBe(5);
  });

  it("folds the last entries into More when they do not fit", () => {
    // Three entries and More: 3 * 100 + 80 + 3 * 6 = 398 fits in 400.
    expect(fit(400)).toBe(4);
    // One pixel short of that leaves two entries and More.
    expect(fit(397)).toBe(3);
  });

  it("shows one entry beside More while that fits", () => {
    // One entry and More: 100 + 80 + 6 = 186.
    expect(fit(186)).toBe(2);
  });

  it("falls back to More alone, holding every entry", () => {
    expect(fit(185)).toBe(1);
    expect(fit(0)).toBe(1);
  });

  it("returns the entry count for one or two entries that fit", () => {
    expect(fit(500, [100])).toBe(1);
    expect(fit(500, [100, 100])).toBe(2);
  });

  it("folds when only the last of several entries is too wide", () => {
    expect(fit(300, [100, 100, 300])).toBe(2);
  });

  it("handles an empty menu", () => {
    expect(fit(400, [])).toBe(0);
  });
});
