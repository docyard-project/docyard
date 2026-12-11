import type { DocyardExample } from "../types/docyard-api";

const FENCE_LANGUAGE = /^[A-Za-z0-9_+#-]{1,24}$/;

// Names the extractors use that the site's highlighter knows under another.
const HIGHLIGHT_ALIASES: Record<string, string> = {
  pycon: "python",
  python3: "python",
  py: "python",
  rs: "rust",
  typescript: "ts",
  sh: "bash",
  shellsession: "bash",
  console: "bash",
  yml: "yaml",
};

/** The highlighter's name for an example's language ("text" when unusable). */
export function highlightLanguage(language: string): string {
  const lower = language.trim().toLowerCase();
  if (!FENCE_LANGUAGE.test(lower)) return "text";
  return HIGHLIGHT_ALIASES[lower] ?? lower;
}

/**
 * A fenced code block for `code`. The fence is longer than any run of
 * backticks in the code, and the language is restricted to word characters
 * so that it cannot carry fence options.
 */
export function fenceCode(code: string, language: string): string {
  const body = code.replace(/\r\n/g, "\n").replace(/\n+$/, "");
  const longest = Math.max(
    0,
    ...(body.match(/`+/g) ?? []).map((run) => run.length),
  );
  const fence = "`".repeat(Math.max(3, longest + 1));
  return `${fence}${highlightLanguage(language)}\n${body}\n${fence}`;
}

const FLAG_LABELS: Record<string, string> = {
  "no-run": "not run",
  "should-panic": "should panic",
  "compile-fail": "fails to compile",
  ignore: "ignored",
};

/** Short badge text for a doctest flag. */
export function flagLabel(flag: string): string {
  return FLAG_LABELS[flag] ?? flag.replace(/-/g, " ");
}

/** The fenced code block of an example, as prose for the Markdown path. */
export function exampleFence(
  example: Pick<DocyardExample, "code" | "language">,
): string {
  return fenceCode(example.code, example.language);
}
