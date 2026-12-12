import { describe, it, expect } from "vitest";
import { transformAlerts, transformCallouts } from "./callout";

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

describe("transformAlerts", () => {
  it("converts each GitHub alert type", () => {
    for (const t of ["note", "tip", "important", "warning", "caution"]) {
      expect(transformAlerts(`> [!${t.toUpperCase()}]\n> Body.\n`)).toBe(
        `::docyard-callout{type="${t}"}\nBody.\n::\n`,
      );
    }
  });
  it("ends the callout where the blockquote ends", () => {
    expect(
      transformAlerts("Before.\n\n> [!TIP]\n> One.\n>\n> Two.\n\nAfter.\n"),
    ).toBe(
      'Before.\n\n::docyard-callout{type="tip"}\nOne.\n\nTwo.\n::\n\nAfter.\n',
    );
  });
  it("keeps a fenced code block inside the callout", () => {
    expect(
      transformAlerts("> [!NOTE]\n> Run:\n> ```bash\n> make\n> ```\n"),
    ).toBe('::docyard-callout{type="note"}\nRun:\n```bash\nmake\n```\n::\n');
  });
  it("takes a title and fold markers in the Obsidian style", () => {
    expect(transformAlerts('> [!warning]- Mind "this"\n> W.\n')).toBe(
      '::docyard-callout{type="warning" title="Mind &quot;this&quot;" collapse="true"}\nW.\n::\n',
    );
    expect(transformAlerts("> [!Tip]+\n> T.\n")).toBe(
      '::docyard-callout{type="tip" collapse="false"}\nT.\n::\n',
    );
  });
  it("styles other types like the nearest one and keeps their name", () => {
    expect(transformAlerts("> [!danger]\n> D.\n")).toBe(
      '::docyard-callout{type="caution" title="Danger"}\nD.\n::\n',
    );
    expect(transformAlerts("> [!info] Read me\n> I.\n")).toBe(
      '::docyard-callout{type="note" title="Read me"}\nI.\n::\n',
    );
    expect(transformAlerts("> [!custom]\n> C.\n")).toBe(
      '::docyard-callout{type="note" title="Custom"}\nC.\n::\n',
    );
  });
  it("leaves plain blockquotes and code alone", () => {
    const quote = "> A quote.\n> [!NOTE] is not first.\n";
    expect(transformAlerts(quote)).toBe(quote);
    const code = "```md\n> [!NOTE]\n> x\n```\n";
    expect(transformAlerts(code)).toBe(code);
  });
});
