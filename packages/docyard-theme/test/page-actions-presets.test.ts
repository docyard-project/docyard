import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// The page actions are quiet text links. A preset that dresses the buttons
// in page content as keys or framed controls must leave them out, as it
// leaves out the code block's copy button.
const designsDir = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "designs",
);
const presets = readdirSync(designsDir, { withFileTypes: true })
  .filter((entry) => entry.isDirectory())
  .map((entry) => entry.name);
const css = (preset: string) => {
  try {
    return readFileSync(join(designsDir, preset, "extra.css"), "utf8");
  } catch {
    return "";
  }
};

interface Rule {
  selectors: string[];
  body: string;
}

// The style rules of a stylesheet, those inside at-rules included.
function rules(text: string): Rule[] {
  const source = text.replace(/\/\*[\s\S]*?\*\//g, "");
  const out: Rule[] = [];
  const walk = (start: number, end: number) => {
    let i = start;
    while (i < end) {
      const open = source.indexOf("{", i);
      if (open === -1 || open >= end) return;
      const prelude = source.slice(i, open).trim();
      let depth = 1;
      let close = open + 1;
      for (; close < end && depth > 0; close++) {
        if (source[close] === "{") depth++;
        else if (source[close] === "}") depth--;
      }
      close--;
      if (prelude.startsWith("@")) walk(open + 1, close);
      else
        out.push({
          selectors: splitTop(prelude, ","),
          body: source.slice(open + 1, close),
        });
      i = close + 1;
    }
  };
  walk(0, source.length);
  return out;
}

// Splits at a separator outside parentheses and brackets.
function splitTop(text: string, separator: string): string[] {
  const parts: string[] = [];
  let depth = 0;
  let current = "";
  for (const char of text) {
    if (char === "(" || char === "[") depth++;
    else if (char === ")" || char === "]") depth--;
    if (char === separator && depth === 0) {
      parts.push(current.trim());
      current = "";
    } else current += char;
  }
  if (current.trim()) parts.push(current.trim());
  return parts;
}

type Specificity = [number, number, number];
const add = (a: Specificity, b: Specificity): Specificity => [
  a[0] + b[0],
  a[1] + b[1],
  a[2] + b[2],
];
const compare = (a: Specificity, b: Specificity) =>
  a[0] - b[0] || a[1] - b[1] || a[2] - b[2];

// The specificity of one complex selector: :where() counts nothing, and
// :is(), :not() and :has() count their most specific argument.
function specificity(selector: string): Specificity {
  let total: Specificity = [0, 0, 0];
  let i = 0;
  const argument = (from: number) => {
    let depth = 1;
    let j = from;
    for (; depth > 0; j++) {
      if (selector[j] === "(") depth++;
      else if (selector[j] === ")") depth--;
    }
    return { text: selector.slice(from, j - 1), end: j };
  };
  while (i < selector.length) {
    const rest = selector.slice(i);
    let match: RegExpMatchArray | null;
    if ((match = rest.match(/^::[\w-]+/))) {
      total = add(total, [0, 0, 1]);
    } else if ((match = rest.match(/^:(where|is|not|has)\(/))) {
      const arg = argument(i + match[0].length);
      if (match[1] !== "where") {
        const most = splitTop(arg.text, ",")
          .map(specificity)
          .sort(compare)
          .at(-1);
        if (most) total = add(total, most);
      }
      i = arg.end;
      continue;
    } else if ((match = rest.match(/^:[\w-]+(\([^)]*\))?/))) {
      total = add(total, [0, 1, 0]);
    } else if ((match = rest.match(/^#[\w-]+/))) {
      total = add(total, [1, 0, 0]);
    } else if ((match = rest.match(/^(\.[\w-]+|\[[^\]]*\])/))) {
      total = add(total, [0, 1, 0]);
    } else if ((match = rest.match(/^[a-zA-Z][\w-]*/))) {
      total = add(total, [0, 0, 1]);
    } else {
      match = [rest[0]!];
    }
    i += match[0].length;
  }
  return total;
}

// The :not() argument lists of a selector.
const notLists = (selector: string) =>
  [...selector.matchAll(/:not\(((?:[^()]|\([^()]*\))*)\)/g)].map((m) => m[1]!);

describe("page actions under the presets", () => {
  it("computes specificity as the cascade does", () => {
    expect(specificity(".a .b::before")).toEqual([0, 2, 1]);
    expect(
      specificity(
        ':where(.a, .b, header[data-slot="root"]) button:hover::before',
      ),
    ).toEqual([0, 1, 2]);
    expect(specificity(":is(.a, #b) p:not(.c, .d)")).toEqual([1, 1, 1]);
  });

  it("leaves the actions out wherever the copy button is left out", () => {
    for (const preset of presets) {
      for (const rule of rules(css(preset))) {
        for (const selector of rule.selectors) {
          for (const list of notLists(selector)) {
            if (!list.includes(".docyard-code-block__copy")) continue;
            expect(list, `${preset}: ${selector}`).toContain(".dy-page-action");
          }
        }
      }
    }
  });

  it("keeps the marks a preset draws around buttons off the actions", () => {
    // A bare button in page content, in any state, with a mark before or
    // after it.
    const marks = /(^|[\s>+~])button(:[\w-]+(\([^)]*\))?)*::(before|after)$/;
    for (const preset of presets) {
      const all = rules(css(preset));
      for (const rule of all) {
        if (!/\bcontent\s*:/.test(rule.body)) continue;
        for (const selector of rule.selectors) {
          if (!marks.test(selector)) continue;
          if (!/\.(docs-prose|dy-paper)\b/.test(selector)) continue;
          if (notLists(selector).some((l) => l.includes(".dy-page-action")))
            continue;
          const pseudo = selector.endsWith("::before") ? "before" : "after";
          const exemption = all.some(
            (other) =>
              /\bcontent\s*:\s*none\b/.test(other.body) &&
              other.selectors.some(
                (s) =>
                  s.endsWith(`.dy-page-action::${pseudo}`) &&
                  compare(specificity(s), specificity(selector)) > 0,
              ),
          );
          expect(exemption, `${preset}: ${selector}`).toBe(true);
        }
      }
    }
  });
});
