import { docyardLinkId } from "./apiId";
import { apiLinkHref, type ApiMount } from "./apiRoute";

/**
 * The one path generated API prose takes to the screen.
 *
 * Every prose field of an API file is Markdown (see types/docyard-api.ts). It
 * is parsed by the site's Markdown parser with all raw HTML and component
 * syntax switched off, and the parsed tree is then reduced to a fixed set of
 * tags and attributes before anything renders it. Text from an extractor is
 * never inserted as HTML.
 */

/** A node of the parsed tree (the shape `parseMarkdown` returns). */
export interface MdcNode {
  type: "root" | "element" | "text" | "comment";
  tag?: string;
  props?: Record<string, unknown>;
  children?: MdcNode[];
  value?: string;
}

/** A parsed prose string, ready for the renderer. */
export type MdcRoot = MdcNode & { type: "root"; children: MdcNode[] };

/**
 * Parser plugins of the site that must not touch API prose: they turn `$x`,
 * `@name`, and `:name:` in docstrings into math, citations, or emoji. The
 * code highlighter is the only plugin that stays.
 */
export const API_PROSE_DISABLED = {
  remark: [
    "remark-mdc",
    "remark-emoji",
    "docyard-cite",
    "docyard-crossref",
    "remark-math",
  ],
  rehype: ["rehype-raw", "docyard-crossref-floats", "rehype-katex"],
} as const;

/**
 * Colors one code block: the highlighter of the site's Markdown parser, which
 * the page supplies. It resolves to the highlighted tree and the style rules
 * that go with it.
 */
export type ProseHighlighter = (
  code: string,
  lang: string,
  theme: unknown,
  options: unknown,
) => Promise<unknown>;

/**
 * Options for `parseMarkdown` that make it render Markdown and only that.
 * The parser's own highlighter asks a server route that a static site does
 * not have, so the page passes one that runs in the same process.
 */
export function apiParserOptions(highlighter?: ProseHighlighter) {
  const off = (names: readonly string[]) =>
    Object.fromEntries(names.map((name) => [name, false]));
  return {
    ...(highlighter ? { highlight: { highlighter } } : {}),
    remark: { plugins: off(API_PROSE_DISABLED.remark) },
    rehype: {
      options: { allowDangerousHtml: false },
      plugins: off(API_PROSE_DISABLED.rehype),
    },
    toc: false,
    contentHeading: false,
  };
}

/**
 * Text that cannot be read as front matter: a leading `---` line is escaped,
 * so it shows as the dashes it is.
 */
export function guardMarkdown(text: string): string {
  return text.replace(/^\s*---/, "\\---");
}

const SAFE_SCHEMES = new Set(["http", "https", "mailto"]);

/**
 * The URL a link in API prose points to, or null when it must not be a link.
 * `docyard:<id>` becomes the item's page in the API at `mount` (apiLinkHref;
 * a fragment of the link is kept unless it leads to the item's card on
 * another page instead); web and mail URLs and in-page fragments stay;
 * anything else (including `javascript:`, `data:`, and relative paths) is
 * dropped.
 */
export function resolveProseHref(href: string, mount: ApiMount): string | null {
  const compact = href.replace(/[\p{Cc}\s]/gu, "");
  if (compact === "") return null;
  if (compact.startsWith("#")) return compact;
  const scheme = /^([a-z][a-z0-9+.-]*):/i.exec(compact)?.[1]?.toLowerCase();
  if (scheme === "docyard") {
    const id = docyardLinkId(compact);
    if (id === null) return null;
    const hash = compact.includes("#")
      ? compact.slice(compact.indexOf("#"))
      : "";
    const target = apiLinkHref(mount, id);
    return target.includes("#") ? target : target + hash;
  }
  if (scheme !== undefined)
    return SAFE_SCHEMES.has(scheme) ? href.trim() : null;
  return null;
}

const ALLOWED_TAGS = new Set([
  "p",
  "a",
  "code",
  "pre",
  "em",
  "strong",
  "del",
  "ul",
  "ol",
  "li",
  "br",
  "hr",
  "blockquote",
  "table",
  "thead",
  "tbody",
  "tr",
  "th",
  "td",
  "h4",
  "h5",
  "h6",
  "span",
  "sup",
  "sub",
]);
// Elements whose content must not survive as text either.
const DROPPED_TAGS = new Set([
  "script",
  "style",
  "iframe",
  "object",
  "embed",
  "template",
  "noscript",
  "textarea",
  "select",
  "img",
  "input",
  "svg",
  "math",
  "binding",
]);
const SHALLOW_HEADINGS = new Set(["h1", "h2", "h3"]);

/**
 * Lines of a `>>>` transcript that a reader would type: the prompts removed,
 * continuation prompts removed, outputs dropped. Text without a prompt line
 * comes back unchanged.
 */
export function stripPrompts(code: string): string {
  const lines = code.split("\n");
  if (!lines.some((l) => /^>>>( |$)/.test(l))) return code;
  const out: string[] = [];
  let inStatement = false;
  for (const line of lines) {
    if (/^>>>( |$)/.test(line)) {
      out.push(line.slice(4));
      inStatement = true;
    } else if (inStatement && /^\.\.\.( |$)/.test(line)) {
      out.push(line.slice(4));
    } else {
      inStatement = false;
    }
  }
  return out.join("\n") + "\n";
}

function classNames(value: unknown): string | undefined {
  if (typeof value === "string") return value.trim() || undefined;
  if (Array.isArray(value)) {
    const names = value.filter((v): v is string => typeof v === "string");
    return names.join(" ").trim() || undefined;
  }
  return undefined;
}

function cleanProps(node: MdcNode, tag: string, mount: ApiMount) {
  const src = node.props ?? {};
  const props: Record<string, unknown> = {};
  const cls = classNames(src.className ?? src.class);
  if (cls) props.class = cls;
  if (typeof src.style === "string" && ["pre", "code", "span"].includes(tag)) {
    props.style = src.style;
  }
  if (tag === "a") {
    const href =
      typeof src.href === "string" ? resolveProseHref(src.href, mount) : null;
    if (href !== null) {
      props.href = href;
      if (/^https?:/i.test(href)) {
        props.target = "_blank";
        props.rel = "noopener noreferrer";
      }
    }
  } else if (tag === "pre") {
    const code = typeof src.code === "string" ? src.code : "";
    props.code = stripPrompts(code);
    if (typeof src.language === "string") props.language = src.language;
  } else if (tag === "code") {
    if ("__ignoreMap" in src) props.__ignoreMap = "";
  } else if ((tag === "td" || tag === "th") && typeof src.align === "string") {
    props.align = src.align;
  } else if (tag === "ol" && typeof src.start === "number") {
    props.start = src.start;
  }
  return props;
}

function reduceNodes(
  nodes: readonly MdcNode[],
  mount: ApiMount,
  atRoot: boolean,
): MdcNode[] {
  const out: MdcNode[] = [];
  for (const node of nodes) {
    if (node.type === "text") {
      out.push({ type: "text", value: node.value ?? "" });
      continue;
    }
    if (node.type !== "element" || !node.tag) continue;
    let tag = node.tag.toLowerCase();
    // The highlighter appends its theme rules as a root-level style element.
    if (tag === "style" && atRoot) {
      out.push(node);
      continue;
    }
    if (DROPPED_TAGS.has(tag)) continue;
    const children = reduceNodes(node.children ?? [], mount, false);
    if (!ALLOWED_TAGS.has(tag) && !SHALLOW_HEADINGS.has(tag)) {
      out.push(...children);
      continue;
    }
    if (SHALLOW_HEADINGS.has(tag)) tag = "h4";
    out.push({
      type: "element",
      tag,
      props: cleanProps(node, tag, mount),
      children,
    });
  }
  return out;
}

/**
 * Reduces a parsed tree to what API prose may contain: a fixed set of tags
 * and attributes, links resolved by `resolveProseHref`, no ids (so two
 * descriptions on a page cannot collide), and copy text without `>>>`
 * prompts on code blocks. Unknown elements are replaced by their content.
 */
export function finalizeProse(root: MdcNode, mount: ApiMount): MdcRoot {
  return {
    type: "root",
    children: reduceNodes(root.children ?? [], mount, true),
  };
}

/** A tree that shows `text` as it is (the fallback when parsing fails). */
export function plainProse(text: string): MdcRoot {
  return {
    type: "root",
    children: [
      {
        type: "element",
        tag: "p",
        props: {},
        children: [{ type: "text", value: text }],
      },
    ],
  };
}

/** A short stable key for a prose string (53-bit hash plus length). */
export function proseKey(text: string): string {
  let h1 = 0xdeadbeef;
  let h2 = 0x41c6ce57;
  for (let i = 0; i < text.length; i++) {
    const ch = text.charCodeAt(i);
    h1 = Math.imul(h1 ^ ch, 2654435761);
    h2 = Math.imul(h2 ^ ch, 1597334677);
  }
  h1 =
    Math.imul(h1 ^ (h1 >>> 16), 2246822507) ^
    Math.imul(h2 ^ (h2 >>> 13), 3266489909);
  h2 =
    Math.imul(h2 ^ (h2 >>> 16), 2246822507) ^
    Math.imul(h1 ^ (h1 >>> 13), 3266489909);
  const n = 4294967296 * (2097151 & h2) + (h1 >>> 0);
  return `${n.toString(36)}-${text.length.toString(36)}`;
}

/** Parses every string once; a string that fails to parse shows as text. */
export async function parseProse(
  texts: readonly string[],
  mount: ApiMount,
  parse: (
    text: string,
    options: ReturnType<typeof apiParserOptions>,
  ) => Promise<{ body: MdcNode }>,
  highlighter?: ProseHighlighter,
): Promise<Record<string, MdcRoot>> {
  const unique = [...new Set(texts.filter((t) => t.trim() !== ""))];
  const options = apiParserOptions(highlighter);
  const entries = await Promise.all(
    unique.map(async (text): Promise<[string, MdcRoot]> => {
      try {
        const { body } = await parse(guardMarkdown(text), options);
        return [proseKey(text), finalizeProse(body, mount)];
      } catch {
        return [proseKey(text), plainProse(text)];
      }
    }),
  );
  return Object.fromEntries(entries);
}

const ENTITIES: Record<string, string> = {
  "&lt;": "<",
  "&gt;": ">",
  "&amp;": "&",
  "&quot;": '"',
  "&#39;": "'",
};

/**
 * Plain text of an inline Markdown string (for page titles, descriptions,
 * and meta tags): code spans, emphasis, and links lose their markup and
 * the entities the extractors write are decoded.
 */
export function inlineToPlain(markdown: string): string {
  return markdown
    .replace(/`+([^`]*)`+/g, "$1")
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/(\*\*|__|\*|_|~~)(?=\S)([^*_~]*?)\1/g, "$2")
    .replace(/\\([\\`*_{}[\]()#+\-.!<>|])/g, "$1")
    .replace(/&(?:lt|gt|amp|quot|#39);/g, (m) => ENTITIES[m] ?? m)
    .replace(/\s+/g, " ")
    .trim();
}

/** The first paragraph of block Markdown as plain text. */
export function firstParagraphPlain(markdown: string): string {
  const para = markdown
    .trim()
    .split(/\n\s*\n/)
    .find((p) => !/^(#|```|\||>|\s*[-*]\s)/.test(p.trim()));
  return para ? inlineToPlain(para) : "";
}
