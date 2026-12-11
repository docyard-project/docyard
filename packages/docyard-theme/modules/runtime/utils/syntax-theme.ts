/**
 * Shiki theme whose token colors are CSS custom properties instead of fixed
 * hex values, so a design preset can recolor code by token kind at runtime.
 *
 * The scope rules follow the GitHub light/dark themes one to one; each GitHub
 * color is replaced by the variable of the token kind it paints. The defaults
 * for every variable live in app/assets/css/main.css (light under :root, dark
 * under .dark) and reproduce the GitHub palettes.
 *
 * Selected at build time with DOCYARD_SYNTAX=variables (see nuxt.config.ts).
 */

/** Name of the Shiki theme; also appears as a class on every highlighted pre. */
export const SYNTAX_VARIABLES_THEME_NAME = "docyard-syntax-variables";

/** Token kinds, each exposed as `--shiki-token-<kind>`. */
export const SYNTAX_TOKEN_KINDS = [
  "comment",
  "constant",
  "function",
  "tag",
  "keyword",
  "string",
  "string-expression",
  "variable",
  "invalid",
  "link",
  "punctuation",
  "inserted",
  "deleted",
  "changed",
] as const;

export type SyntaxTokenKind = (typeof SYNTAX_TOKEN_KINDS)[number];

const v = (kind: SyntaxTokenKind) => `var(--shiki-token-${kind})`;
const FG = "var(--shiki-foreground)";
const BG = "var(--shiki-background)";

interface TokenColor {
  scope: string | string[];
  settings: { foreground?: string; background?: string; fontStyle?: string };
}

const tokenColors: TokenColor[] = [
  {
    scope: ["comment", "punctuation.definition.comment", "string.comment"],
    settings: { foreground: v("comment") },
  },
  {
    scope: [
      "constant",
      "entity.name.constant",
      "variable.other.constant",
      "variable.other.enummember",
      "variable.language",
    ],
    settings: { foreground: v("constant") },
  },
  { scope: ["entity", "entity.name"], settings: { foreground: v("function") } },
  { scope: "variable.parameter.function", settings: { foreground: FG } },
  { scope: "entity.name.tag", settings: { foreground: v("tag") } },
  { scope: "keyword", settings: { foreground: v("keyword") } },
  {
    scope: ["storage", "storage.type"],
    settings: { foreground: v("keyword") },
  },
  {
    scope: [
      "storage.modifier.package",
      "storage.modifier.import",
      "storage.type.java",
    ],
    settings: { foreground: FG },
  },
  {
    scope: [
      "string",
      "punctuation.definition.string",
      "string punctuation.section.embedded source",
    ],
    settings: { foreground: v("string") },
  },
  { scope: "support", settings: { foreground: v("constant") } },
  { scope: "meta.property-name", settings: { foreground: v("constant") } },
  { scope: "variable", settings: { foreground: v("variable") } },
  { scope: "variable.other", settings: { foreground: FG } },
  {
    scope: [
      "invalid.broken",
      "invalid.deprecated",
      "invalid.illegal",
      "invalid.unimplemented",
    ],
    settings: { fontStyle: "italic", foreground: v("invalid") },
  },
  { scope: "message.error", settings: { foreground: v("invalid") } },
  { scope: "string variable", settings: { foreground: v("constant") } },
  {
    scope: [
      "source.regexp",
      "string.regexp",
      "string.regexp.character-class",
      "string.regexp constant.character.escape",
      "string.regexp source.ruby.embedded",
      "string.regexp string.regexp.arbitrary-repitition",
    ],
    settings: { foreground: v("string-expression") },
  },
  {
    scope: "string.regexp constant.character.escape",
    settings: { fontStyle: "bold", foreground: v("tag") },
  },
  {
    scope: ["support.constant", "support.variable", "meta.module-reference"],
    settings: { foreground: v("constant") },
  },
  {
    scope: "punctuation.definition.list.begin.markdown",
    settings: { foreground: v("variable") },
  },
  {
    scope: ["markup.heading", "markup.heading entity.name"],
    settings: { fontStyle: "bold", foreground: v("constant") },
  },
  { scope: "markup.quote", settings: { foreground: v("tag") } },
  { scope: "markup.italic", settings: { fontStyle: "italic", foreground: FG } },
  { scope: "markup.bold", settings: { fontStyle: "bold", foreground: FG } },
  { scope: "markup.underline", settings: { fontStyle: "underline" } },
  { scope: "markup.strikethrough", settings: { fontStyle: "strikethrough" } },
  { scope: "markup.inline.raw", settings: { foreground: v("constant") } },
  {
    scope: [
      "markup.deleted",
      "meta.diff.header.from-file",
      "punctuation.definition.deleted",
    ],
    settings: { foreground: v("deleted") },
  },
  {
    scope: [
      "markup.inserted",
      "meta.diff.header.to-file",
      "punctuation.definition.inserted",
    ],
    settings: { foreground: v("inserted") },
  },
  {
    scope: ["markup.changed", "punctuation.definition.changed"],
    settings: { foreground: v("changed") },
  },
  {
    scope: ["markup.ignored", "markup.untracked"],
    settings: { foreground: v("constant") },
  },
  {
    scope: "meta.diff.range",
    settings: { fontStyle: "bold", foreground: v("function") },
  },
  { scope: "meta.diff.header", settings: { foreground: v("constant") } },
  {
    scope: "meta.separator",
    settings: { fontStyle: "bold", foreground: v("constant") },
  },
  { scope: "meta.output", settings: { foreground: v("constant") } },
  {
    scope: [
      "brackethighlighter.tag",
      "brackethighlighter.curly",
      "brackethighlighter.round",
      "brackethighlighter.square",
      "brackethighlighter.angle",
      "brackethighlighter.quote",
    ],
    settings: { foreground: v("punctuation") },
  },
  {
    scope: "brackethighlighter.unmatched",
    settings: { foreground: v("invalid") },
  },
  {
    scope: ["constant.other.reference.link", "string.other.link"],
    settings: { fontStyle: "underline", foreground: v("link") },
  },
];

/**
 * The theme registration. A plain object (no Shiki import) so the theme's
 * nuxt.config.ts can use it without the package resolving `shiki` itself.
 */
export const syntaxVariablesTheme = {
  name: SYNTAX_VARIABLES_THEME_NAME,
  type: "light" as const,
  fg: FG,
  bg: BG,
  colors: {
    "editor.foreground": FG,
    "editor.background": BG,
  },
  settings: tokenColors,
};

/**
 * Value for content.build.markdown.highlight.theme in variables mode. Every
 * mode key a lower layer could merge in (Nuxt UI adds `light`) gets the same
 * theme, so no fixed-color theme remains in the output.
 */
export const variablesHighlightTheme = {
  default: syntaxVariablesTheme,
  light: syntaxVariablesTheme,
  dark: syntaxVariablesTheme,
};
