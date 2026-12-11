interface HastNode {
  type: string;
  tagName?: string;
  properties?: Record<string, unknown>;
  children?: HastNode[];
  value?: string;
}

/**
 * Rehype plugin: rewrite labeled figure images (`<img id="fig-…">`, produced by
 * `![cap](src){#fig-id}`) into `<docyard-figure>` elements so they render as the
 * numbered `DocyardFigure` component. Tables/equations are handled separately.
 *
 * A standalone image is wrapped by Markdown in a paragraph (`<p><img></p>`).
 * Since `DocyardFigure` renders a block `<figure>`, replacing the image in place
 * would nest a `<figure>` inside a `<p>` — invalid HTML that the browser's
 * parser "corrects" by closing the `<p>` early, so the hydrated DOM no longer
 * matches Vue's vdom (a hydration mismatch). We therefore hoist the figure out:
 * a paragraph whose only meaningful child is a labeled figure image is replaced
 * by the `<docyard-figure>` itself.
 */
export default function rehypeCrossrefFloats() {
  return (tree: HastNode): void => visit(tree);
}

function isLabeledFigure(node: HastNode | undefined): boolean {
  const id = node?.properties?.id;
  return (
    node?.tagName === "img" && typeof id === "string" && id.startsWith("fig-")
  );
}

function isBlank(node: HastNode): boolean {
  return node.type === "text" && /^\s*$/.test(node.value ?? "");
}

function toFigure(img: HastNode): HastNode {
  return {
    type: "element",
    tagName: "docyard-figure",
    properties: {
      id: img.properties?.id,
      src: img.properties?.src,
      alt: img.properties?.alt,
    },
    children: [],
  };
}

function visit(node: HastNode): void {
  if (!node.children) return;
  const out: HastNode[] = [];
  for (const child of node.children) {
    // Standalone labeled figure wrapped in a paragraph → hoist it out.
    if (child.tagName === "p" && child.children) {
      const img = child.children.find(isLabeledFigure);
      const onlyFloat =
        img !== undefined &&
        child.children.every((c) => c === img || isBlank(c));
      if (onlyFloat) {
        out.push(toFigure(img));
        continue;
      }
    }
    // A bare labeled figure image (not wrapped in a paragraph).
    if (isLabeledFigure(child)) {
      out.push(toFigure(child));
      continue;
    }
    visit(child);
    out.push(child);
  }
  node.children = out;
}
