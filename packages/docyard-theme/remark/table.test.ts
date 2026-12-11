import { describe, it, expect } from "vitest";
import { transformTables } from "./table";

describe("transformTables", () => {
  it("leaves a table without a labeled caption unchanged", () => {
    const md = "| a | b |\n|---|---|\n| 1 | 2 |\n";
    expect(transformTables(md)).toBe(md);
  });

  it("wraps a labeled table in an MDC block", () => {
    const md = "| a | b |\n|---|---|\n| 1 | 2 |\n\n: My caption {#tbl-data}\n";
    expect(transformTables(md)).toBe(
      '::docyard-table{id="tbl-data" caption="My caption"}\n\n' +
        "| a | b |\n|---|---|\n| 1 | 2 |\n\n::\n",
    );
  });

  it("leaves prose with pipes alone", () => {
    const md = "a | b is not a table line on its own paragraph here\n";
    expect(transformTables(md)).toBe(md);
  });
});

describe("transformTables inside code fences", () => {
  it("leaves a labeled table in a fenced block verbatim", () => {
    const md =
      "```markdown\n| a | b |\n|---|---|\n| 1 | 2 |\n\n: Cap {#tbl-x}\n```\n";
    expect(transformTables(md)).toBe(md);
  });
});
