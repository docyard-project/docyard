import type { DocyardLanguage, DocyardRef } from "../types/docyard-api";
import { linkifyTypeText } from "./apiRefs";

/** A signature wider than this many characters is broken one parameter per line. */
export const SIGNATURE_WIDTH = 72;

/** A signature cut at its top-level parameter list. */
export interface SignatureLayout {
  /** Everything through the opening parenthesis. */
  head: string;
  /** The parameters, each without its separating comma. */
  params: string[];
  /** The closing parenthesis and what follows it. */
  tail: string;
}

const OPEN = new Set(["(", "[", "{", "<"]);
const CLOSE = new Set([")", "]", "}", ">"]);

/**
 * Cuts a one-line signature at its first top-level parenthesis and the
 * commas inside it. Returns null when the signature fits on a line or has no
 * list to break. The width is a character count, never a viewport width, so
 * the server and the client lay a signature out alike. Joining head,
 * parameters (with ", "), and tail gives the signature back.
 */
export function layoutSignature(
  signature: string,
  language: DocyardLanguage,
  width: number = SIGNATURE_WIDTH,
): SignatureLayout | null {
  if (signature.length <= width) return null;

  // Rust uses "'" for lifetimes, so only double quotes start a string there.
  const quotes = language === "rust" ? ['"'] : ['"', "'", "`"];
  let depth = 0;
  let open = -1;
  let close = -1;
  const commas: number[] = [];
  let quote = "";
  for (let i = 0; i < signature.length; i++) {
    const ch = signature[i]!;
    if (quote) {
      if (ch === "\\") i += 1;
      else if (ch === quote) quote = "";
      continue;
    }
    if (quotes.includes(ch)) {
      quote = ch;
      continue;
    }
    // "->" and "=>" are arrows, not brackets.
    if (ch === ">" && (signature[i - 1] === "-" || signature[i - 1] === "="))
      continue;
    if (open < 0) {
      if (ch === "(" && depth === 0) {
        open = i;
        depth = 1;
      } else if (OPEN.has(ch)) depth += 1;
      else if (CLOSE.has(ch)) depth = Math.max(0, depth - 1);
      continue;
    }
    if (OPEN.has(ch)) depth += 1;
    else if (CLOSE.has(ch)) {
      depth -= 1;
      if (depth === 0) {
        close = i;
        break;
      }
    } else if (ch === "," && depth === 1) commas.push(i);
  }
  if (open < 0 || close < 0) return null;

  const params: string[] = [];
  let from = open + 1;
  for (const at of [...commas, close]) {
    const text = signature.slice(from, at).trim();
    if (text !== "") params.push(text);
    from = at + 1;
  }
  if (params.length < 2) return null;
  return {
    head: signature.slice(0, open + 1),
    params,
    tail: signature.slice(close),
  };
}

/** How a piece of a signature is colored. */
export type TokenClass = "kw" | "decl" | "str" | "num" | "punct" | "plain";

export interface SigToken {
  text: string;
  cls: TokenClass;
  /** Item id the token links to. */
  id?: string;
  /** External documentation URL the token links to. */
  url?: string;
}

const KEYWORDS: Record<DocyardLanguage, ReadonlySet<string>> = {
  python: new Set([
    "def",
    "class",
    "async",
    "await",
    "lambda",
    "return",
    "None",
    "True",
    "False",
    "self",
    "cls",
    "yield",
    "from",
    "import",
    "in",
    "not",
    "and",
    "or",
  ]),
  rust: new Set([
    "pub",
    "fn",
    "struct",
    "enum",
    "trait",
    "impl",
    "where",
    "unsafe",
    "const",
    "static",
    "mut",
    "ref",
    "dyn",
    "extern",
    "async",
    "crate",
    "self",
    "Self",
    "mod",
    "type",
    "use",
    "as",
    "for",
    "macro_rules",
    "move",
    "super",
  ]),
  typescript: new Set([
    "export",
    "default",
    "function",
    "class",
    "interface",
    "type",
    "const",
    "let",
    "var",
    "readonly",
    "static",
    "async",
    "public",
    "private",
    "protected",
    "abstract",
    "extends",
    "implements",
    "new",
    "enum",
    "namespace",
    "declare",
    "get",
    "set",
    "keyof",
    "typeof",
    "void",
    "this",
    "infer",
    "is",
    "in",
    "of",
    "null",
    "undefined",
    "true",
    "false",
  ]),
  openapi: new Set([
    "GET",
    "PUT",
    "POST",
    "DELETE",
    "OPTIONS",
    "HEAD",
    "PATCH",
    "TRACE",
  ]),
};

// The name after one of these is the declared name.
const DECLARES = new Set([
  "def",
  "class",
  "fn",
  "struct",
  "enum",
  "trait",
  "type",
  "interface",
  "function",
  "const",
  "static",
  "mod",
  "namespace",
  "macro_rules",
  "let",
  "var",
]);

const TOKEN =
  /("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`[^`]*`)|(\d[\d_]*(?:\.\d+)?)|([\p{L}_$][\p{L}\p{N}_$]*)|(\s+)|(.)/gu;

/**
 * Splits text that no reference links into colored pieces. Keywords, the
 * declared name, strings, and numbers get a class; everything else is plain.
 */
function tokenizePlain(
  text: string,
  language: DocyardLanguage,
  state: { declare: boolean },
): SigToken[] {
  const out: SigToken[] = [];
  const keywords = KEYWORDS[language];
  for (const m of text.matchAll(TOKEN)) {
    const [raw, str, num, word, space] = m;
    if (str) out.push({ text: raw, cls: "str" });
    else if (num) out.push({ text: raw, cls: "num" });
    else if (word) {
      if (state.declare) {
        out.push({ text: raw, cls: "decl" });
        state.declare = false;
      } else if (keywords.has(raw)) {
        out.push({ text: raw, cls: "kw" });
        state.declare = DECLARES.has(raw);
      } else out.push({ text: raw, cls: "plain" });
    } else if (space) {
      out.push({ text: raw, cls: "plain" });
    } else {
      state.declare = false;
      out.push({
        text: raw,
        cls: /[\p{P}\p{S}]/u.test(raw) ? "punct" : "plain",
      });
    }
  }
  return out;
}

/**
 * Tokens of a signature piece: names that resolve through `refs` become
 * linked tokens, the rest is colored by `tokenizePlain`. Adjacent tokens of
 * one class are merged, and the text of all tokens joined is the input.
 */
export function tokenizeSignature(
  text: string,
  language: DocyardLanguage,
  refs: readonly DocyardRef[] | undefined,
  state: { declare: boolean } = { declare: false },
): SigToken[] {
  const out: SigToken[] = [];
  for (const part of linkifyTypeText(text, refs)) {
    if (part.id || part.url) {
      out.push({ text: part.text, cls: "plain", id: part.id, url: part.url });
      state.declare = false;
    } else {
      out.push(...tokenizePlain(part.text, language, state));
    }
  }
  const merged: SigToken[] = [];
  for (const t of out) {
    const last = merged[merged.length - 1];
    if (
      last &&
      !t.id &&
      !t.url &&
      !last.id &&
      !last.url &&
      last.cls === t.cls
    ) {
      last.text += t.text;
    } else merged.push({ ...t });
  }
  return merged;
}
