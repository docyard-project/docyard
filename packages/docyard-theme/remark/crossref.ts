/** A prose segment: literal text or a cross-reference to a labeled float. */
export type CrossrefSegment =
  | { kind: "text"; value: string }
  | { kind: "ref"; target: string };

// `@fig-x`/`@tbl-x`/`@eq-x`/`@sec-x`/`@lst-x`, not preceded by a word char or `@`.
const REF_RE = /(?<![\w@])@((?:fig|tbl|eq|sec|lst)-[A-Za-z0-9][\w-]*)/g;

export function tokenizeCrossrefs(text: string): CrossrefSegment[] {
  const segments: CrossrefSegment[] = [];
  let last = 0;
  const pushText = (value: string) => {
    if (!value) return;
    const prev = segments[segments.length - 1];
    if (prev?.kind === "text") prev.value += value;
    else segments.push({ kind: "text", value });
  };
  for (const m of text.matchAll(REF_RE)) {
    pushText(text.slice(last, m.index));
    segments.push({ kind: "ref", target: m[1] ?? "" });
    last = m.index + m[0].length;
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

function refNode(target: string): MdastNode {
  return {
    // `docyard-cross-ref` (with the hyphen) is the kebab form MDC resolves to the
    // `DocyardCrossRef` component; `docyard-crossref` would not match.
    type: "docyard-cross-ref",
    data: { hName: "docyard-cross-ref", hProperties: { target } },
    children: [],
  };
}

/** Remark plugin: `@fig-x` etc. in prose -> `<DocyardCrossRef target="fig-x">` nodes. */
export default function remarkCrossref() {
  return (tree: MdastNode): void => visit(tree);
}

function visit(node: MdastNode): void {
  if (!node.children) return;
  const out: MdastNode[] = [];
  for (const child of node.children) {
    if (child.type === "text" && typeof child.value === "string") {
      const segs = tokenizeCrossrefs(child.value);
      if (segs.length === 1 && segs[0]?.kind === "text") {
        out.push(child);
        continue;
      }
      for (const s of segs)
        out.push(
          s.kind === "text"
            ? { type: "text", value: s.value }
            : refNode(s.target),
        );
    } else {
      visit(child);
      out.push(child);
    }
  }
  node.children = out;
}
