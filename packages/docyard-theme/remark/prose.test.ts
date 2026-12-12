import { describe, it, expect } from "vitest";
import { transformProse } from "./prose";
import { notebookToMarkdown } from "./ipynb";

describe("transformProse", () => {
  it("turns an alert and a fenced callout into callouts", () => {
    expect(
      transformProse("> [!WARNING]\n> W.\n\n::: {.callout-tip}\nT.\n:::\n"),
    ).toBe(
      '::docyard-callout{type="warning"}\nW.\n::\n\n::docyard-callout{type="tip"}\nT.\n::\n',
    );
  });
  it("turns an alert in a notebook's markdown cell into a callout", () => {
    const md = notebookToMarkdown(
      { cells: [{ cell_type: "markdown", source: ["> [!NOTE]\n", "> N.\n"] }] },
      { emitAsset: () => "" },
    );
    expect(transformProse(md)).toContain('::docyard-callout{type="note"}');
  });
});
