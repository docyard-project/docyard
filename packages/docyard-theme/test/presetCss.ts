// Reading the presets' extra.css in tests: their style rules, with the
// at-rules around them, and the specificity of their selectors.
import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

export const designsDir = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "designs",
);
export const presets = readdirSync(designsDir, { withFileTypes: true })
  .filter((entry) => entry.isDirectory())
  .map((entry) => entry.name);
export const css = (preset: string) => {
  try {
    return readFileSync(join(designsDir, preset, "extra.css"), "utf8");
  } catch {
    return "";
  }
};

export interface Rule {
  selectors: string[];
  body: string;
  /** The preludes of the at-rules around the rule, outermost first. */
  within: string[];
}

// The style rules of a stylesheet, those inside at-rules included.
export function rules(text: string): Rule[] {
  const source = text.replace(/\/\*[\s\S]*?\*\//g, "");
  const out: Rule[] = [];
  const walk = (start: number, end: number, within: string[]) => {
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
      if (prelude.startsWith("@")) walk(open + 1, close, [...within, prelude]);
      else
        out.push({
          selectors: splitTop(prelude, ","),
          body: source.slice(open + 1, close),
          within,
        });
      i = close + 1;
    }
  };
  walk(0, source.length, []);
  return out;
}

// Splits at a separator outside parentheses and brackets.
export function splitTop(text: string, separator: string): string[] {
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

export type Specificity = [number, number, number];
const add = (a: Specificity, b: Specificity): Specificity => [
  a[0] + b[0],
  a[1] + b[1],
  a[2] + b[2],
];
export const compare = (a: Specificity, b: Specificity) =>
  a[0] - b[0] || a[1] - b[1] || a[2] - b[2];

// The specificity of one complex selector: :where() counts nothing, and
// :is(), :not() and :has() count their most specific argument.
export function specificity(selector: string): Specificity {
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
export const notLists = (selector: string) =>
  [...selector.matchAll(/:not\(((?:[^()]|\([^()]*\))*)\)/g)].map((m) => m[1]!);
