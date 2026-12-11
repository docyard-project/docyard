/** A segment of prose: either literal text or a citation referencing one or more keys. */
export type CiteSegment =
  | { kind: "text"; value: string }
  | { kind: "cite"; keys: string[] };

const KEY = "[A-Za-z0-9][\\w-]*";
// Either a bracketed group `[@a; @b]` OR a bare `@key` not preceded by a word char or `@`.
const CITE_RE = new RegExp(
  `\\[(@${KEY}(?:\\s*;\\s*@${KEY})*)\\]|(?<![\\w@])@(${KEY})`,
  "g",
);

// Quarto cross-reference prefixes (`@fig-`, `@tbl-`, `@eq-`, `@sec-`, `@lst-`)
// are NOT citations — they are handled by the cross-reference pipeline, so the
// citation tokenizer leaves them as literal text.
const CROSSREF_RE = /^(?:fig|tbl|eq|sec|lst)-/;

/** Split prose into ordered text/cite segments (adjacent text coalesced). */
export function tokenizeCitations(text: string): CiteSegment[] {
  const segments: CiteSegment[] = [];
  let last = 0;
  const pushText = (value: string) => {
    if (!value) return;
    const prev = segments[segments.length - 1];
    if (prev?.kind === "text") prev.value += value;
    else segments.push({ kind: "text", value });
  };

  for (const match of text.matchAll(CITE_RE)) {
    pushText(text.slice(last, match.index));
    const keys = (match[1] ?? match[2] ?? "")
      .split(";")
      .map((k) => k.trim().replace(/^@/, ""))
      .filter(Boolean);
    const firstKey = keys[0];
    if (firstKey !== undefined && !CROSSREF_RE.test(firstKey)) {
      segments.push({ kind: "cite", keys });
    } else {
      // A cross-reference (or an empty match) — leave the source text untouched.
      pushText(match[0]);
    }
    last = match.index + match[0].length;
  }
  pushText(text.slice(last));
  return segments;
}

interface MdastNode {
  type: string;
  value?: string;
  data?: { hName?: string; hProperties?: Record<string, unknown> };
  children?: MdastNode[];
}

/**
 * Build the hast-emitting node for a citation. `hName` is `docyard-cite` (not
 * `cite`) because `cite` is a native HTML element that MDC would render as-is
 * instead of resolving to the `DocyardCite` component.
 */
function citeNode(keys: string[]): MdastNode {
  return {
    type: "cite",
    data: { hName: "docyard-cite", hProperties: { bib: keys.join(" ") } },
    children: [],
  };
}

/**
 * Remark plugin: rewrite Pandoc/Quarto citations (`@key`, `[@a; @b]`) in prose
 * into `<DocyardCite>`-rendering nodes. Only `text` nodes are processed, so
 * citations inside inline code or code fences are left untouched.
 */
export default function remarkCite() {
  return (tree: MdastNode): void => visit(tree);
}

function visit(node: MdastNode): void {
  if (!node.children) return;
  const out: MdastNode[] = [];
  for (const child of node.children) {
    if (child.type === "text" && typeof child.value === "string") {
      const segments = tokenizeCitations(child.value);
      if (segments.length === 1 && segments[0]?.kind === "text") {
        out.push(child);
        continue;
      }
      for (const seg of segments) {
        out.push(
          seg.kind === "text"
            ? { type: "text", value: seg.value }
            : citeNode(seg.keys),
        );
      }
    } else {
      visit(child);
      out.push(child);
    }
  }
  node.children = out;
}
