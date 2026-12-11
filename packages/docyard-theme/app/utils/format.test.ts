import { describe, it, expect } from "vitest";
import {
  formatSeconds,
  parseRunTimestamp,
  median,
  mean,
  aggregate,
} from "./format";

describe("formatSeconds", () => {
  it("returns an empty string for null/undefined/NaN", () => {
    expect(formatSeconds(null)).toBe("");
    expect(formatSeconds(undefined)).toBe("");
    expect(formatSeconds(Number.NaN)).toBe("");
  });
  it("formats nanoseconds below 1µs", () => {
    expect(formatSeconds(5e-9)).toBe("5 ns");
    expect(formatSeconds(0)).toBe("0 ns");
  });
  it("formats microseconds below 1ms", () => {
    expect(formatSeconds(1e-6)).toBe("1.0 µs");
    expect(formatSeconds(1.5e-6)).toBe("1.5 µs");
  });
  it("formats milliseconds below 1s", () => {
    expect(formatSeconds(1e-3)).toBe("1.00 ms");
    expect(formatSeconds(0.25)).toBe("250.00 ms");
  });
  it("formats seconds at and above 1s", () => {
    expect(formatSeconds(1)).toBe("1.00 s");
    expect(formatSeconds(12.5)).toBe("12.50 s");
  });
});

describe("parseRunTimestamp", () => {
  it("parses a valid compact UTC timestamp", () => {
    const d = parseRunTimestamp("20260615T061513Z");
    expect(d).not.toBeNull();
    expect(d!.toISOString()).toBe("2026-06-15T06:15:13.000Z");
  });
  it("returns null for malformed input", () => {
    expect(parseRunTimestamp("")).toBeNull();
    expect(parseRunTimestamp("2026-06-15T06:15:13Z")).toBeNull();
    expect(parseRunTimestamp("20260615T061513")).toBeNull();
    expect(parseRunTimestamp("nonsense")).toBeNull();
  });
});

describe("median", () => {
  it("returns null for an empty set (after NaN filtering)", () => {
    expect(median([])).toBeNull();
    expect(median([Number.NaN])).toBeNull();
  });
  it("returns the middle value for odd-length input", () => {
    expect(median([3, 1, 2])).toBe(2);
  });
  it("averages the two middle values for even-length input", () => {
    expect(median([1, 2, 3, 4])).toBe(2.5);
  });
  it("ignores NaN entries", () => {
    expect(median([1, Number.NaN, 3])).toBe(2);
  });
  it("does not mutate the input array", () => {
    const input = [3, 1, 2];
    median(input);
    expect(input).toEqual([3, 1, 2]);
  });
});

describe("mean", () => {
  it("returns null for an empty set", () => {
    expect(mean([])).toBeNull();
  });
  it("averages the values, ignoring NaN", () => {
    expect(mean([2, 4, 6])).toBe(4);
    expect(mean([2, Number.NaN, 6])).toBe(4);
  });
});

describe("aggregate", () => {
  it("returns null for an empty set", () => {
    expect(aggregate([], "median")).toBeNull();
  });
  it("dispatches to each aggregator", () => {
    const xs = [1, 2, 3, 4];
    expect(aggregate(xs, "median")).toBe(2.5);
    expect(aggregate(xs, "mean")).toBe(2.5);
    expect(aggregate(xs, "min")).toBe(1);
    expect(aggregate(xs, "max")).toBe(4);
  });
  it("filters NaN before min/max", () => {
    expect(aggregate([Number.NaN, 5, 9], "min")).toBe(5);
    expect(aggregate([Number.NaN, 5, 9], "max")).toBe(9);
  });
});
