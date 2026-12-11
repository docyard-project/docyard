// packages/docyard-theme/remark/markdoc/to-mdc-ast.ts
import type { MarkdocRenderableTreeNode, MarkdocTag } from "./types";

/** A generic element node in @nuxtjs/mdc's stringifier input AST. */
export interface MdcAstElement {
  type: "element";
  tag: string;
  props: Record<string, unknown>;
  children: MdcAstNode[];
}

/** A text node in @nuxtjs/mdc's stringifier input AST. */
export interface MdcAstText {
  type: "text";
  value: string;
}

export type MdcAstNode = MdcAstElement | MdcAstText;

/** The root of an @nuxtjs/mdc stringifier input tree. */
export interface MdcAstRoot {
  type: "root";
  children: MdcAstNode[];
}

function isTag(node: MarkdocRenderableTreeNode): node is MarkdocTag {
  return (
    typeof node === "object" &&
    node !== null &&
    (node as MarkdocTag).$$mdtype === "Tag"
  );
}

/** Convert PascalCase component name to kebab-case MDC component name. */
export function toMdcName(name: string): string {
  return name.replace(/([A-Z])/g, (char, _, offset) =>
    offset === 0 ? char.toLowerCase() : "-" + char.toLowerCase(),
  );
}

// Markdoc tag names that map directly onto standard HTML tags @nuxtjs/mdc's
// stringifier (via hast-util-to-mdast) already knows how to serialize —
// lists, tables, emphasis, etc. Everything else is a custom component (our 6
// Docyard tags, or a user's own from markdoc.config.ts) and gets passed
// through as a generic element; @nuxtjs/mdc decides its MDC syntax form.
const STANDARD_TAGS = new Set([
  "p",
  "h1",
  "h2",
  "h3",
  "h4",
  "h5",
  "h6",
  "hr",
  "br",
  "code",
  "blockquote",
  "strong",
  "em",
  "s",
  "ul",
  "li",
  "table",
  "thead",
  "tbody",
  "tr",
  "th",
  "td",
  "div",
  "span",
]);

function convertChildren(children: MarkdocRenderableTreeNode[]): MdcAstNode[] {
  return children.flatMap((c) => {
    const converted = convert(c);
    return converted === undefined ? [] : converted;
  });
}

function convert(
  node: MarkdocRenderableTreeNode,
): MdcAstNode | MdcAstNode[] | undefined {
  if (node === null || node === undefined || typeof node === "boolean") {
    // Mirrors Markdoc's official HTML renderer: booleans and nullish scalars
    // produce no output.
    return undefined;
  }
  if (Array.isArray(node)) {
    return node.flatMap((c) => {
      const converted = convert(c);
      return converted === undefined ? [] : converted;
    });
  }
  if (typeof node === "string") return { type: "text", value: node };
  if (typeof node === "number") return { type: "text", value: String(node) };
  if (!isTag(node)) return undefined;

  const { name, attributes, children } = node;

  // Root wrappers — Markdoc only ever emits these as the outermost node.
  if (name === "article" || name === "document" || name === "section") {
    return convertChildren(children);
  }

  if (name === "pre") {
    // Markdoc's fence node puts the language under `data-language` and moves
    // the code content into children as a plain string; @nuxtjs/mdc's `pre`
    // handler instead expects both under `props` (`language`/`code`) and
    // ignores children entirely.
    const language = (attributes["data-language"] as string | undefined) ?? "";
    const code = children
      .filter((c): c is string => typeof c === "string")
      .join("");
    return {
      type: "element",
      tag: "pre",
      props: { language, code },
      children: [],
    };
  }

  if (name === "ol") {
    const props =
      typeof attributes["start"] === "number"
        ? { start: attributes["start"] }
        : {};
    return {
      type: "element",
      tag: "ol",
      props,
      children: convertChildren(children),
    };
  }

  if (name === "a") {
    return {
      type: "element",
      tag: "a",
      props: { href: (attributes["href"] as string | undefined) ?? "" },
      children: convertChildren(children),
    };
  }

  if (name === "img") {
    return {
      type: "element",
      tag: "img",
      props: {
        src: (attributes["src"] as string | undefined) ?? "",
        alt: (attributes["alt"] as string | undefined) ?? "",
      },
      children: [],
    };
  }

  if (STANDARD_TAGS.has(name)) {
    return {
      type: "element",
      tag: name,
      props: attributes,
      children: convertChildren(children),
    };
  }

  if (name === "DocyardEquation") {
    // DocyardEquation.vue renders its LaTeX via <slot/> (child content), not
    // a prop — there is no `src` prop on the component. Wrap the schema's
    // `src` attribute as `$$...$$` display-math child content instead, the
    // same convention remark/equation.ts already uses for .md/.qmd (rendered
    // via remark-math/rehype-katex inside the component's slot). The
    // delimiters sit on their own lines: remark-math reads `$$...$$` on a
    // single line as inline math, which KaTeX then typesets in text style.
    const { src, ...rest } = attributes;
    return {
      type: "element",
      tag: toMdcName(name),
      props: rest,
      children: [{ type: "text", value: `$$\n${String(src ?? "")}\n$$` }],
    };
  }

  // Custom component — our 6 Docyard tags, or a user tag from
  // markdoc.config.ts. @nuxtjs/mdc's own heuristic decides whether this
  // renders as an inline `:name{}`, a block `::name{}\n...\n::`, or a
  // YAML-frontmatter-attributes block — round-trip fidelity (the final props
  // a page gets) is what matters, not the exact intermediate syntax.
  return {
    type: "element",
    tag: toMdcName(name),
    props: attributes,
    children: convertChildren(children),
  };
}

/**
 * Convert a Markdoc renderable tree (the result of Markdoc.transform) into an
 * @nuxtjs/mdc stringifier input tree.
 *
 * @param node - The node to convert (return value of Markdoc.transform).
 */
export function toMdcAst(node: MarkdocRenderableTreeNode): MdcAstRoot {
  const converted = convert(node);
  if (converted === undefined) return { type: "root", children: [] };
  return { type: "root", children: [converted].flat() as MdcAstNode[] };
}

const MATH_TOKEN_RE = /DOCYARDMATHTOKEN(\d+)X/g;

/**
 * Stringify a tree from {@link toMdcAst}, keeping equation TeX verbatim.
 *
 * The markdown stringifier escapes text it treats as markdown syntax, so
 * `\int_{0}` would come out as `\int\_{0}` and KaTeX would typeset a literal
 * underscore. Equation bodies are swapped for plain alphanumeric tokens
 * before stringifying and put back afterwards.
 *
 * @param root - The tree to stringify; it is not modified.
 * @param stringify - The @nuxtjs/mdc markdown stringifier.
 */
export async function stringifyMdcAst(
  root: MdcAstRoot,
  stringify: (tree: MdcAstRoot) => Promise<string> | string,
): Promise<string> {
  const sources: string[] = [];
  const protect = (node: MdcAstNode): MdcAstNode => {
    if (node.type !== "element") return node;
    if (node.tag === "docyard-equation") {
      return {
        ...node,
        children: node.children.map((child) => {
          if (child.type !== "text") return protect(child);
          const index = sources.push(child.value) - 1;
          return { type: "text", value: `DOCYARDMATHTOKEN${index}X` };
        }),
      };
    }
    return { ...node, children: node.children.map(protect) };
  };
  const out = await stringify({
    ...root,
    children: root.children.map(protect),
  });
  return out.replace(
    MATH_TOKEN_RE,
    (match, index: string) => sources[Number(index)] ?? match,
  );
}
