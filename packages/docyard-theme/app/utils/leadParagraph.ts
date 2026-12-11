export type MinimarkChild = MinimarkNode | string;
export type MinimarkNode = [
  string,
  Record<string, unknown>,
  ...MinimarkChild[],
];

function isMinimarkNode(node: MinimarkChild): node is MinimarkNode {
  return Array.isArray(node);
}

function extractText(node: MinimarkChild): string {
  if (!isMinimarkNode(node)) return node;
  return node
    .slice(2)
    .map((child) => extractText(child as MinimarkChild))
    .join("");
}

/**
 * @nuxt/content auto-fills a page's `description` from its first top-level
 * paragraph when frontmatter omits one (a blockquote, list, or other
 * non-paragraph block right after the heading does not trigger this — only a
 * literal `p` node does). The page body then renders that same paragraph
 * again, so a page without an explicit `description:` shows its opening line
 * twice: once as the header subtitle, once as the first line of prose.
 *
 * Returns true when `description` is exactly the plain-text content of the
 * body's first paragraph, so callers can skip re-showing it as a subtitle.
 */
export function isAutoDerivedDescription(
  body: { value?: MinimarkChild[] } | null | undefined,
  description: string | null | undefined,
): boolean {
  if (!description || !body?.value) return false;
  const firstParagraph = body.value.find(
    (node): node is MinimarkNode => isMinimarkNode(node) && node[0] === "p",
  );
  if (!firstParagraph) return false;
  return extractText(firstParagraph).trim() === description.trim();
}
