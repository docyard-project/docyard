import { describe, it, expect } from "vitest";
import { transformCallouts } from "./callout";

describe("transformCallouts", () => {
  it("leaves text without callouts unchanged", () => {
    const md = "# Title\n\nA paragraph.\n";
    expect(transformCallouts(md)).toBe(md);
  });
  it("converts a basic callout to an MDC block component", () => {
    const md = "::: {.callout-note}\nBody here.\n:::\n";
    expect(transformCallouts(md)).toBe(
      '::docyard-callout{type="note"}\nBody here.\n::\n',
    );
  });
  it("tolerates no space after the colons", () => {
    const md = ":::{.callout-tip}\nTip.\n:::\n";
    expect(transformCallouts(md)).toBe(
      '::docyard-callout{type="tip"}\nTip.\n::\n',
    );
  });
  it("carries title and collapse attributes", () => {
    const md =
      '::: {.callout-warning title="Heads up" collapse="true"}\nW.\n:::\n';
    expect(transformCallouts(md)).toBe(
      '::docyard-callout{type="warning" title="Heads up" collapse="true"}\nW.\n::\n',
    );
  });
  it("converts each of the five callout types", () => {
    for (const t of ["note", "tip", "warning", "important", "caution"]) {
      expect(transformCallouts(`::: {.callout-${t}}\nx\n:::\n`)).toBe(
        `::docyard-callout{type="${t}"}\nx\n::\n`,
      );
    }
  });
  it("leaves a non-callout fenced div unchanged", () => {
    const md = "::: {.other}\nx\n:::\n";
    expect(transformCallouts(md)).toBe(md);
  });
  it("handles two sequential callouts", () => {
    const md = "::: {.callout-note}\nA\n:::\n\n::: {.callout-tip}\nB\n:::\n";
    expect(transformCallouts(md)).toBe(
      '::docyard-callout{type="note"}\nA\n::\n\n::docyard-callout{type="tip"}\nB\n::\n',
    );
  });
});

describe("transformCallouts inside code fences", () => {
  it("leaves callout syntax in a fenced block verbatim", () => {
    const md = "```markdown\n::: {.callout-note}\nBody here.\n:::\n```\n";
    expect(transformCallouts(md)).toBe(md);
  });
});

describe("transformCallouts with embedded code and attr styles", () => {
  it("pairs a callout that contains a fenced code block", () => {
    const md =
      "::: {.callout-tip}\nRun this:\n\n```bash\nnix run .#docs-serve\n```\n\nDone.\n:::\n";
    expect(transformCallouts(md)).toBe(
      '::docyard-callout{type="tip"}\nRun this:\n\n```bash\nnix run .#docs-serve\n```\n\nDone.\n::\n',
    );
  });

  it("accepts single-quoted and bare attribute values", () => {
    expect(
      transformCallouts(
        "::: {.callout-note title='Hi there' collapse=true}\nx\n:::\n",
      ),
    ).toBe(
      '::docyard-callout{type="note" title="Hi there" collapse="true"}\nx\n::\n',
    );
  });
});
