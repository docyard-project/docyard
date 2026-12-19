export interface CrossrefEntry {
  kind: string;
  number: number;
  path: string;
}

// The id prefixes that make an element a numbered float or section.
export const CROSSREF_KIND_RE = /^(fig|tbl|eq|sec|lst)-/;

// The word a reference to each kind reads as, followed by its number.
export const CROSSREF_LABELS: Record<string, string> = {
  fig: "Figure",
  tbl: "Table",
  eq: "Equation",
  sec: "Section",
  lst: "Listing",
};

/**
 * Recursively walk a minimark body. A node is `[tag, props, ...children]`; a
 * node list (e.g. the top-level `body.value`) is an array whose first element
 * is itself a node array, not a string.
 */
export function collectCrossrefs(
  node: unknown,
  perDoc: Record<string, number>,
  path: string,
  map: Record<string, CrossrefEntry>,
): void {
  if (!Array.isArray(node)) return;
  if (typeof node[0] === "string") {
    const props = node[1] as Record<string, unknown> | undefined;
    const id = props?.id;
    if (typeof id === "string") {
      const kind = CROSSREF_KIND_RE.exec(id)?.[1];
      if (kind) {
        const n = (perDoc[kind] ?? 0) + 1;
        perDoc[kind] = n;
        map[id] = { kind, number: n, path };
      }
    }
    for (let i = 2; i < node.length; i++)
      collectCrossrefs(node[i], perDoc, path, map);
  } else {
    for (const child of node) collectCrossrefs(child, perDoc, path, map);
  }
}
