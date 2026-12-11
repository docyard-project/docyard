import { mapProse } from "./fences";

// Display math `$$ … $$` optionally followed by a Quarto label `{#eq-id}`.
const EQ_RE = /\$\$([\s\S]*?)\$\$[ \t]*\n?[ \t]*\{#(eq-[A-Za-z0-9][\w-]*)\}/g;

/**
 * Wrap labeled display equations — `$$ … $$ {#eq-id}` — into an MDC
 * `::docyard-equation{id}` block (the `$$…$$` renders inside via remark-math /
 * rehype-katex). Quarto's `{#eq-id}` label is otherwise emitted as trailing
 * literal text and lost. Unlabeled `$$…$$` is left untouched.
 *
 * The delimiters are emitted on their own lines because remark-math reads
 * `$$…$$` within a single line as inline math, which KaTeX typesets in text
 * style instead of display style.
 */
export function transformEquations(markdown: string): string {
  // Skip fenced code blocks so documented equation syntax stays verbatim.
  return mapProse(markdown, transformEquationsProse);
}

function transformEquationsProse(markdown: string): string {
  return markdown.replace(
    EQ_RE,
    (_match, body: string, id: string) =>
      `::docyard-equation{id="${id}"}\n\n$$\n${body.trim()}\n$$\n\n::`,
  );
}
