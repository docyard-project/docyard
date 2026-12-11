// packages/docyard-theme/remark/markdoc/schema.test.ts
import { describe, it, expect } from "vitest";
import { DOCYARD_TAGS } from "./schema";

describe("DOCYARD_TAGS", () => {
  it("exports callout with a render field", () => {
    expect(DOCYARD_TAGS.callout?.render).toBe("DocyardCallout");
  });
  it("callout has type attribute with allowed values", () => {
    const type = DOCYARD_TAGS.callout?.attributes?.type;
    expect(type?.default).toBe("note");
    expect(type?.matches).toContain("warning");
  });
  it("exports figure as self-closing", () => {
    expect(DOCYARD_TAGS.figure?.selfClosing).toBe(true);
    expect(DOCYARD_TAGS.figure?.render).toBe("DocyardFigure");
  });
  it("figure has required src attribute", () => {
    expect(DOCYARD_TAGS.figure?.attributes?.src?.required).toBe(true);
  });
  it("exports table with render DocyardTable", () => {
    expect(DOCYARD_TAGS.table?.render).toBe("DocyardTable");
  });
  it("exports steps and step", () => {
    expect(DOCYARD_TAGS.steps?.render).toBe("DocyardSteps");
    expect(DOCYARD_TAGS.step?.render).toBe("DocyardStep");
  });
  it("exports equation as self-closing", () => {
    expect(DOCYARD_TAGS.equation?.selfClosing).toBe(true);
    expect(DOCYARD_TAGS.equation?.render).toBe("DocyardEquation");
  });
  it("every tag has a render field", () => {
    for (const [name, schema] of Object.entries(DOCYARD_TAGS)) {
      expect(schema.render, `${name}.render`).toBeTruthy();
    }
  });
});
