import { describe, expect, it } from "vitest";
import { scrollFade } from "./scrollFade";

describe("scrollFade", () => {
  it("fades no side of a row that fits", () => {
    expect(
      scrollFade({ scrollLeft: 0, scrollWidth: 300, clientWidth: 300 }),
    ).toEqual({ left: false, right: false });
    // A fractional overflow of under a pixel fits.
    expect(
      scrollFade({ scrollLeft: 0, scrollWidth: 300.5, clientWidth: 300 }),
    ).toEqual({ left: false, right: false });
  });

  it("fades the side with more to scroll to", () => {
    const row = { scrollWidth: 500, clientWidth: 300 };
    expect(scrollFade({ ...row, scrollLeft: 0 })).toEqual({
      left: false,
      right: true,
    });
    expect(scrollFade({ ...row, scrollLeft: 100 })).toEqual({
      left: true,
      right: true,
    });
    expect(scrollFade({ ...row, scrollLeft: 200 })).toEqual({
      left: true,
      right: false,
    });
    // Within a pixel of an end counts as there.
    expect(scrollFade({ ...row, scrollLeft: 199.5 })).toEqual({
      left: true,
      right: false,
    });
  });

  it("reads a right-to-left row from its right edge", () => {
    const row = { scrollWidth: 500, clientWidth: 300, rtl: true };
    expect(scrollFade({ ...row, scrollLeft: 0 })).toEqual({
      left: true,
      right: false,
    });
    expect(scrollFade({ ...row, scrollLeft: -100 })).toEqual({
      left: true,
      right: true,
    });
    expect(scrollFade({ ...row, scrollLeft: -200 })).toEqual({
      left: false,
      right: true,
    });
  });
});
