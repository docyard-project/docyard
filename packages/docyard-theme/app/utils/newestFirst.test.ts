import { describe, expect, it } from "vitest";
import { newestFirst } from "./newestFirst";

describe("newestFirst", () => {
  it("orders by date, newest first, with undated entries last", () => {
    const items = [
      { id: "a", date: "2025-01-01" },
      { id: "b" },
      { id: "c", date: "2026-01-01" },
      { id: "d", date: "2025-06-30" },
    ];
    expect(newestFirst(items, (i) => i.date).map((i) => i.id)).toEqual([
      "c",
      "d",
      "a",
      "b",
    ]);
    // The input keeps its order.
    expect(items.map((i) => i.id)).toEqual(["a", "b", "c", "d"]);
  });

  it("keeps the input order of equal dates", () => {
    const items = [
      { id: "a", date: "2025" },
      { id: "b" },
      { id: "c", date: "2025" },
      { id: "d" },
    ];
    expect(newestFirst(items, (i) => i.date).map((i) => i.id)).toEqual([
      "a",
      "c",
      "b",
      "d",
    ]);
  });
});
