import { createMarkdownParser } from "@nuxtjs/mdc/runtime";
import rehypeKatex from "rehype-katex";
import remarkMath from "remark-math";
import { describe, it, expect } from "vitest";
import { transformEquations } from "./equation";

describe("transformEquations", () => {
  it("leaves unlabeled display math unchanged", () => {
    const md = "$$ E = mc^2 $$\n";
    expect(transformEquations(md)).toBe(md);
  });

  it("wraps a labeled equation in an MDC block", () => {
    expect(transformEquations("$$ a^2 + b^2 = c^2 $$ {#eq-pyth}")).toBe(
      '::docyard-equation{id="eq-pyth"}\n\n$$\na^2 + b^2 = c^2\n$$\n\n::',
    );
  });

  it("wraps a multi-line labeled equation the same way", () => {
    expect(transformEquations("$$\na^2 + b^2 = c^2\n$$ {#eq-pyth}")).toBe(
      '::docyard-equation{id="eq-pyth"}\n\n$$\na^2 + b^2 = c^2\n$$\n\n::',
    );
  });

  it("leaves inline math and prose alone", () => {
    const md = "the value $x$ is fine";
    expect(transformEquations(md)).toBe(md);
  });
});

describe("transformEquations inside code fences", () => {
  it("leaves a labeled equation in a fenced block verbatim", () => {
    const md = "```markdown\n$$ E = mc^2 $$ {#eq-emc}\n```\n";
    expect(transformEquations(md)).toBe(md);
  });
});

describe("transformEquations label on the next line", () => {
  it("attaches a label on the immediately following line", () => {
    expect(transformEquations("$$ a = b $$\n{#eq-ab}")).toBe(
      '::docyard-equation{id="eq-ab"}\n\n$$\na = b\n$$\n\n::',
    );
  });

  it("does not attach a label across a blank line", () => {
    const md = "$$ a = b $$\n\n{#eq-ab}";
    expect(transformEquations(md)).toBe(md);
  });
});

describe("transformEquations through remark-math and rehype-katex", () => {
  it("typesets a single-line labeled equation in display mode", async () => {
    // remark-math reads `$$...$$` within one line as inline math, so a
    // labeled equation written on one line lost display style (limits beside
    // the integral, a text-size fraction) before the transform split it.
    const parse = await createMarkdownParser({
      remark: { plugins: { "remark-math": { instance: remarkMath } } },
      rehype: { plugins: { "rehype-katex": { instance: rehypeKatex } } },
    });
    const md = transformEquations(
      String.raw`$$ \int_{0}^{\infty} e^{-x^2} dx $$ {#eq-g}`,
    );
    const tree = JSON.stringify((await parse(md)).body);
    expect(tree).toContain('"katex-display"');
  });
});
