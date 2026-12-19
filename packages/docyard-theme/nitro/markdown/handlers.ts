// The hast-util-to-mdast handlers of the Markdown converter, keyed by tag name:
// one per component, and the standard tags that Markdown writes differently
// from the library's defaults. Elements without a handler keep their children.
import type {
  Element,
  ElementContent,
  Root as HastRoot,
  RootContent as HastRootContent,
} from "hast";
import { defaultHandlers, type Handle, type State } from "hast-util-to-mdast";
import type {
  Blockquote,
  BlockContent,
  Code,
  Emphasis,
  FootnoteDefinition,
  FootnoteReference,
  Heading,
  Html,
  Link,
  List,
  ListItem,
  Paragraph,
  PhrasingContent,
  RootContent,
  Strong,
  Text,
} from "mdast";
import type { InlineMath, Math } from "mdast-util-math";
import { decodeBase64Utf8 } from "../../app/utils/base64Text";
import type { BibEntry } from "../../app/utils/bibtex";
import { toBibtex } from "../../app/utils/citationExport";
import { CROSSREF_LABELS } from "../../app/utils/crossrefIndex";
import {
  citationHref,
  DEFAULT_BIBLIOGRAPHY_PATH,
  formatBibEntry,
  formatInlineCite,
  isNumberedCslStyle,
} from "../../app/utils/csl";
import { webLink } from "../../app/utils/licenseCard";
import type { ConvertContext, FamilySite } from "./content";
import { linkTarget } from "./llms";

export type FlowContent = BlockContent | FootnoteDefinition;
export type LinkFn = (href: string) => string;

// --- Reading hast elements -------------------------------------------------

function isElement(node: HastRootContent | undefined): node is Element {
  return node?.type === "element";
}

function classList(node: Element): string[] {
  const value = node.properties.className;
  return Array.isArray(value) ? value.map(String) : [];
}

// An attribute stored without a value ("dataFootnotes": "") is still set.
function hasProp(node: Element, key: string): boolean {
  return Object.hasOwn(node.properties, key);
}

function stringProp(node: Element, key: string): string | undefined {
  const value = node.properties[key];
  if (typeof value === "string") return value;
  if (typeof value === "number") return String(value);
  return undefined;
}

// A prop stored as JSON (":name"), already parsed by minimarkToHast.
function objectProp<T>(node: Element, key: string): T | undefined {
  const value = node.properties[key] as unknown;
  return value !== null && typeof value === "object" ? (value as T) : undefined;
}

function textContent(node: Element | ElementContent): string {
  if (node.type === "text") return node.value;
  if (node.type !== "element") return "";
  return node.children.map(textContent).join("");
}

// The element's tag, also for an empty component renamed by prepareHast.
function tagOf(node: Element): string {
  return stringProp(node, TAG) ?? node.tagName;
}

function childElements(node: Element, tagName?: string): Element[] {
  return node.children.filter(
    (child): child is Element =>
      isElement(child) && (!tagName || tagOf(child) === tagName),
  );
}

// The named slots of a component: its template children with a v-slot prop.
function slotName(node: Element): string | undefined {
  if (node.tagName !== "template") return undefined;
  const key = Object.keys(node.properties).find((k) => k.startsWith("v-slot:"));
  return key?.slice("v-slot:".length);
}

function slot(node: Element, name: string): Element | undefined {
  return childElements(node, "template").find((t) => slotName(t) === name);
}

// --- Building mdast ----------------------------------------------------------

export function text(value: string): Text {
  return { type: "text", value };
}

export function strong(children: PhrasingContent[] | string): Strong {
  return {
    type: "strong",
    children: typeof children === "string" ? [text(children)] : children,
  };
}

export function paragraph(children: PhrasingContent[] | string): Paragraph {
  return {
    type: "paragraph",
    children: typeof children === "string" ? [text(children)] : children,
  };
}

function emphasis(value: string): Emphasis {
  return { type: "emphasis", children: [text(value)] };
}

export function link(url: string, children: PhrasingContent[] | string): Link {
  return {
    type: "link",
    url,
    children: typeof children === "string" ? [text(children)] : children,
  };
}

export function fence(value: string, lang: string | null): Code {
  return { type: "code", lang, meta: null, value: value.replace(/\n$/, "") };
}

function listItem(children: FlowContent[], spread = false): ListItem {
  return {
    type: "listItem",
    spread,
    children: children as ListItem["children"],
  };
}

function list(items: ListItem[], ordered = false): List {
  const spread = items.some((item) => item.spread);
  return {
    type: "list",
    ordered,
    start: ordered ? 1 : null,
    spread,
    children: items,
  };
}

// A list of one-paragraph items.
export function lineList(lines: PhrasingContent[][]): List[] {
  return lines.length > 0
    ? [list(lines.map((line) => listItem([paragraph(line)])))]
    : [];
}

function isPhrasing(node: RootContent): node is PhrasingContent {
  return [
    "break",
    "delete",
    "emphasis",
    "footnoteReference",
    "html",
    "image",
    "imageReference",
    "inlineCode",
    "inlineMath",
    "link",
    "linkReference",
    "strong",
    "text",
  ].includes(node.type);
}

function flow(state: State, node: Element): FlowContent[] {
  return state.toFlow(state.all(node)) as FlowContent[];
}

const ALERT_TYPES = ["note", "tip", "important", "warning", "caution"];

// A GitHub alert. The marker is HTML, so it is written without escapes;
// a title is the bold line right below it, in the same paragraph.
export function alert(
  type: string | undefined,
  title: string | undefined,
  body: FlowContent[],
): Blockquote {
  const name = (type ?? "").toLowerCase();
  const marker: Html = {
    type: "html",
    value: `[!${(ALERT_TYPES.includes(name) ? name : "note").toUpperCase()}]`,
  };
  const head: FlowContent[] = title
    ? [paragraph([marker, text("\n"), strong(title)])]
    : [marker];
  return {
    type: "blockquote",
    children: [...head, ...body] as Blockquote["children"],
  };
}

// --- Template data, shared with the page templates ---------------------------

// Template data is what a page wrote, in its front matter or in a block's
// props, so any part of it can have another shape than the template reads.
// The template then shows what it can; the Markdown keeps the parts of the
// expected shape and leaves out the rest.
export type Fields = Record<string, unknown>;

// `value` when it is an object (not an array).
export function record(value: unknown): Fields | undefined {
  return value !== null && typeof value === "object" && !Array.isArray(value)
    ? (value as Fields)
    : undefined;
}

// The objects among the items of `value`; none when it is not an array.
export function records(value: unknown): Fields[] {
  return Array.isArray(value)
    ? value.flatMap((item) => {
        const fields = record(item);
        return fields ? [fields] : [];
      })
    : [];
}

// `value` as text: a string, or a number as a template shows it.
export function textOf(value: unknown): string | undefined {
  if (typeof value === "string") return value;
  if (typeof value === "number") return String(value);
  return undefined;
}

// The text items of `value`; none when it is not an array.
function textItems(value: unknown): string[] {
  return Array.isArray(value)
    ? value.flatMap((item) => textOf(item) ?? [])
    : [];
}

// "- [label](address)" for each link with an address.
export function linkList(links: unknown, linkFn: LinkFn): List[] {
  return lineList(
    records(links).flatMap((item) => {
      const url = textOf(item.to) ?? textOf(item.href);
      if (!url) return [];
      return [[link(linkFn(url), textOf(item.label) ?? url)]];
    }),
  );
}

// A hero: its title as a heading (when given), eyebrow, badge, lead,
// links as a list, specs, the terminal text in a fence, and the image.
export function heroNodes(
  hero: Fields,
  linkFn: LinkFn,
  depth: Heading["depth"] = 2,
): FlowContent[] {
  const out: FlowContent[] = [];
  const title = textOf(hero.title);
  if (title) out.push({ type: "heading", depth, children: [text(title)] });
  const eyebrow = textOf(hero.eyebrow);
  if (eyebrow) out.push(paragraph(eyebrow));
  const badge =
    typeof hero.badge === "string" ? { label: hero.badge } : record(hero.badge);
  const label = textOf(badge?.label);
  if (label) {
    const to = textOf(badge?.to);
    out.push(paragraph(to ? [link(linkFn(to), label)] : label));
  }
  const lead = textOf(hero.lead);
  if (lead) out.push(paragraph(lead));
  out.push(...linkList(hero.links, linkFn));
  const specs = textItems(hero.specs);
  if (specs.length) out.push(paragraph(specs.join(" · ")));
  const terminal = textOf(hero.terminal);
  if (terminal?.trim()) out.push(fence(terminal, "text"));
  const image = record(hero.image);
  const src = textOf(image?.src);
  if (src) {
    out.push(
      paragraph([
        { type: "image", url: linkFn(src), alt: textOf(image?.alt) ?? "" },
      ]),
    );
  }
  return out;
}

// "- Name, Role (<link>, <link>)" for each member with a name.
export function teamList(members: unknown, linkFn: LinkFn): List[] {
  return lineList(
    records(members).flatMap((member) => {
      const name = textOf(member.name);
      if (!name) return [];
      const role = textOf(member.role);
      const line: PhrasingContent[] = [text(role ? `${name}, ${role}` : name)];
      const hrefs = records(member.links).flatMap((l) => textOf(l.href) || []);
      if (hrefs.length > 0) {
        line.push(text(" ("));
        hrefs.forEach((href, i) => {
          if (i > 0) line.push(text(", "));
          line.push(link(linkFn(href), href));
        });
        line.push(text(")"));
      }
      return [line];
    }),
  );
}

// One line of text: runs of white space, line breaks included, as one space.
function oneLine(value: string | undefined): string {
  return (value ?? "").replace(/\s+/g, " ").trim();
}

// "- [Label](address): Description" for each site of the family, in the
// order the root lists them. The address, as the root's docyard.toml writes
// it, is escaped as a link target of llms.txt is; the label and description
// are escaped when the list is written.
export function familySitesList(sites: readonly FamilySite[]): List[] {
  return lineList(
    sites.flatMap((site) => {
      const label = oneLine(site.label);
      const address = oneLine(site.to);
      if (!label || !address) return [];
      const description = oneLine(site.description);
      const line: PhrasingContent[] = [link(linkTarget(address), label)];
      if (description) line.push(text(`: ${description}`));
      return [line];
    }),
  );
}

// "- Date: Title. Description" for each milestone.
export function timelineList(milestones: unknown): List[] {
  return lineList(
    records(milestones).flatMap((m) => {
      const name = textOf(m.title);
      const title = name && !/[.!?]$/.test(name) ? `${name}.` : name;
      const head = [textOf(m.date), title].filter(Boolean).join(": ");
      const line = [head, textOf(m.description)].filter(Boolean).join(" ");
      return line ? [[text(line)]] : [];
    }),
  );
}

export interface BlogCardData {
  path?: string;
  title?: string;
  date?: string;
  description?: string;
}

// "[title](path): date. description", as a blog card shows a post.
export function blogCardLine(
  post: BlogCardData,
  linkFn: LinkFn,
): PhrasingContent[] {
  const title = post.title ?? post.path ?? "";
  const line: PhrasingContent[] = [
    post.path ? link(linkFn(post.path), title) : text(title),
  ];
  const rest = [post.date, post.description].filter(Boolean).join(". ");
  if (rest) line.push(text(`: ${rest}`));
  return line;
}

// The citation of a "Cite us" block in a `bibtex` fence: its BibTeX as
// written, or built from its `structured` fields.
export function citationFence(citation: unknown): Code | undefined {
  const fields = record(citation);
  if (typeof fields?.bibtex === "string" && fields.bibtex.trim()) {
    return fence(fields.bibtex.trim(), "bibtex");
  }
  const structured = record(fields?.structured);
  if (structured) {
    const entry = {
      ...structured,
      type: textOf(structured.type) ?? "misc",
    } as unknown as BibEntry;
    return fence(toBibtex(entry), "bibtex");
  }
  return undefined;
}

// "- Email: <address>", "- Address: …", "- Hours: …", then one item per link.
export function contactList(contact: unknown, linkFn: LinkFn): List[] {
  const fields = record(contact) ?? {};
  const lines: PhrasingContent[][] = [];
  const email = textOf(fields.email);
  if (email) lines.push([text("Email: "), link(`mailto:${email}`, email)]);
  const address = textOf(fields.address);
  if (address) lines.push([text(`Address: ${address}`)]);
  const hours = textOf(fields.hours);
  if (hours) lines.push([text(`Hours: ${hours}`)]);
  for (const item of records(fields.links)) {
    const url = textOf(item.to) ?? textOf(item.href);
    if (url) lines.push([link(linkFn(url), textOf(item.label) ?? url)]);
  }
  return lineList(lines);
}

// --- Raw HTML ----------------------------------------------------------------

// Standard tags that Markdown cannot express.
// Inline ones are written as HTML; block ones keep their tags as HTML lines
// with Markdown between them, as GitHub reads Markdown inside <details>.
const RAW_INLINE_TAGS = ["summary", "kbd", "sup", "sub"];
const RAW_BLOCK_TAGS = [
  "article",
  "aside",
  "details",
  "div",
  "figure",
  "footer",
  "header",
  "main",
  "nav",
  "section",
];
const VOID_TAGS = new Set(["area", "br", "col", "hr", "img", "input", "wbr"]);

function escapeHtml(value: string, attribute = false): string {
  const out = value.replace(/&/g, "&amp;");
  return attribute
    ? out.replace(/"/g, "&quot;")
    : out.replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

function attributeName(key: string): string {
  if (key === "className") return "class";
  if (key === "htmlFor") return "for";
  if (/^(data|aria)[A-Z]/.test(key)) {
    return key.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);
  }
  return key.toLowerCase();
}

function attributes(node: Element, linkFn: LinkFn): string {
  let out = "";
  for (const [key, value] of Object.entries(node.properties)) {
    if (value === null || value === undefined || value === false) continue;
    // The converter's own markers (see prepareHast).
    if (key.startsWith("dataDocyard")) continue;
    const name = attributeName(key);
    if (value === true) {
      out += ` ${name}`;
      continue;
    }
    let text = Array.isArray(value) ? value.join(" ") : String(value);
    if (name === "href" || name === "src") text = linkFn(text);
    out += ` ${name}="${escapeHtml(text, true)}"`;
  }
  return out;
}

// The source and language of a code block, from the props Nuxt Content
// stores on it, or from its text and class.
function codeBlock(node: Element): { code: string; language?: string } {
  const language =
    stringProp(node, "language") ??
    [node, ...childElements(node, "code")]
      .flatMap(classList)
      .find((c) => c.startsWith("language-"))
      ?.slice("language-".length);
  const code = stringProp(node, "code") ?? textContent(node);
  return { code: code.replace(/\n$/, ""), language: language || undefined };
}

// The element as HTML text. A formula gives its TeX between dollar signs.
// A code block gives a plain pre and code, without the stored props and
// highlighting spans; its line breaks are character references, so no blank
// line ends the HTML block it sits in.
// A component inside it gives only its children, or its label or value when
// it has none, since a Markdown reader has no use for its tag.
export function elementToHtml(node: ElementContent, linkFn: LinkFn): string {
  if (node.type === "text") return escapeHtml(node.value);
  if (node.type !== "element") return "";
  const tex = stringProp(node, TEX);
  if (tex !== undefined) {
    const delimiter = classList(node).includes("katex-display") ? "$$" : "$";
    return `${delimiter}${escapeHtml(tex.trim())}${delimiter}`;
  }
  if (node.tagName === "pre") {
    const { code, language } = codeBlock(node);
    const attr = language
      ? ` class="language-${escapeHtml(language, true)}"`
      : "";
    const body = escapeHtml(code).replace(/\n/g, "&#10;");
    return `<pre><code${attr}>${body}</code></pre>`;
  }
  const inner = node.children.map((c) => elementToHtml(c, linkFn)).join("");
  const component =
    stringProp(node, TAG) !== undefined ||
    node.tagName.includes("-") ||
    node.tagName === "template";
  if (component) {
    if (inner) return inner;
    return escapeHtml(
      stringProp(node, "label") ?? stringProp(node, "value") ?? "",
    );
  }
  const open = `<${node.tagName}${attributes(node, linkFn)}>`;
  return VOID_TAGS.has(node.tagName)
    ? open
    : `${open}${inner}</${node.tagName}>`;
}

// --- Preparing the tree ------------------------------------------------------

// The property in which prepareHast stores a formula's TeX source.
const TEX = "dataDocyardTex";
// The property in which prepareHast stores the tag of a renamed element.
const TAG = "dataDocyardTag";
// The tag an empty component gets while the converter collapses whitespace.
const CONTENT_TAG = "object";

function texOf(node: Element): string | undefined {
  if (
    node.tagName === "annotation" &&
    node.properties.encoding === "application/x-tex"
  ) {
    return textContent(node);
  }
  for (const child of childElements(node)) {
    const tex = texOf(child);
    if (tex !== undefined) return tex;
  }
  return undefined;
}

// Readies a tree for hast-util-to-mdast, which collapses whitespace first.
// The TeX of every KaTeX formula is stored on its outer span,
// since line breaks end TeX comments.
// An empty component that writes something (u-kbd, a badge with a label)
// is renamed to an embedded tag, so the spaces around it stay:
// the whitespace pass treats an empty unknown element as absent.
// The object handler gives it back its tag.
export function prepareHast(
  tree: HastRoot,
  handlers: Readonly<Record<string, Handle>>,
): void {
  const visit = (node: HastRoot | Element) => {
    for (const child of node.children) {
      if (!isElement(child)) continue;
      const classes = classList(child);
      if (classes.includes("katex-display") || classes.includes("katex")) {
        const tex = texOf(child);
        if (tex !== undefined) child.properties[TEX] = tex;
        continue;
      }
      if (
        child.children.length === 0 &&
        Object.hasOwn(handlers, child.tagName) &&
        !Object.hasOwn(defaultHandlers, child.tagName)
      ) {
        child.properties[TAG] = child.tagName;
        child.tagName = CONTENT_TAG;
      }
      visit(child);
    }
  };
  visit(tree);
}

// --- Footnotes ---------------------------------------------------------------

function footnoteLabel(
  value: string | undefined,
  prefix: RegExp,
): string | undefined {
  const match = value ? prefix.exec(value) : null;
  return match?.[1] ? decodeURIComponent(match[1]) : undefined;
}

function footnoteReference(node: Element): FootnoteReference | undefined {
  const label = footnoteLabel(
    stringProp(node, "href"),
    /^#(?:user-content-)?fn-(.+)$/,
  );
  return label
    ? { type: "footnoteReference", identifier: label.toLowerCase(), label }
    : undefined;
}

// --- Bibliographies ----------------------------------------------------------

// A formatted bibliography entry as Markdown. Its `*…*` stays emphasis, as
// CslEntry renders it; the characters that would start HTML, code, an
// entity, or a link are escaped, as CslEntry escapes HTML.
function bibEntryText(value: string): Html {
  return {
    type: "html",
    value: value
      .replace(/\s*\n\s*/g, " ")
      .replace(/[\\`<]/g, "\\$&")
      .replace(/&(?=#?\w+;)/g, "\\&")
      .replace(/\](?=\()/g, "\\]"),
  };
}

// An empty link target with the id of a float or bibliography entry, so the
// fragments of cross-references and citations find it in the Markdown.
function anchor(id: string): Html {
  return { type: "html", value: `<a id="${escapeHtml(id, true)}"></a>` };
}

// One list item per entry: an anchor citations link to, the label (the
// number in a numbered style, else the key), and the entry in the site's
// style, as Bibliography and FullBibliography show them.
function bibliographyList(
  ctx: ConvertContext,
  rows: readonly { entry: BibEntry; num: number }[],
): List[] {
  return lineList(
    rows.map(({ entry, num }) => {
      const label = isNumberedCslStyle(ctx.csl) ? `[${num}]` : `[${entry.key}]`;
      const { value } = anchor(`ref-${entry.key}`);
      return [
        { type: "html", value: `${value}${label} ` } satisfies Html,
        bibEntryText(formatBibEntry(entry, ctx.csl)),
      ];
    }),
  );
}

// --- Handlers ----------------------------------------------------------------

// The handlers for one page; `cited` holds the page's cited keys in the order
// of first citation (citedKeys), which numbers them, and `listed` the keys
// the page's bibliography blocks list (listedCitationKeys), the only ones a
// citation links to on the page itself.
export function markdownHandlers(
  ctx: ConvertContext,
  cited: readonly string[],
  listed: ReadonlySet<string>,
): Record<string, Handle> {
  const children: Handle = (state, node) => state.all(node);
  const rawHtml: Handle = (_state, node): Html => ({
    type: "html",
    value: elementToHtml(node, ctx.link),
  });

  // A block element: its children as Markdown between its tags. With only
  // phrasing content it stays one line of HTML. A summary stays HTML on the
  // line after the opening tag, as GitHub expects in a details element.
  const rawBlock: Handle = (state, node, parent) => {
    const content = state.all(node);
    if (content.every(isPhrasing)) return rawHtml(state, node, parent);
    let open = `<${node.tagName}${attributes(node, ctx.link)}>`;
    const summaries = childElements(node, "summary");
    for (const summary of summaries) {
      open += `\n${elementToHtml(summary, ctx.link)}`;
    }
    const body = node.children.filter(
      (child) => !isElement(child) || !summaries.includes(child),
    );
    return [
      { type: "html", value: open } satisfies Html,
      ...flow(state, { ...node, children: body }),
      { type: "html", value: `</${node.tagName}>` } satisfies Html,
    ];
  };

  // Children, or the label prop when there are none.
  const labelled = (state: State, node: Element): RootContent[] => {
    const label = stringProp(node, "label");
    return node.children.length === 0 && label
      ? [text(label)]
      : state.all(node);
  };

  const handlers: Record<string, Handle> = {
    // Named slots keep their content; components that place slots read them directly.
    template: children,

    // An empty component renamed by prepareHast, or a real object element.
    [CONTENT_TAG](state, node, parent) {
      const tag = stringProp(node, TAG);
      if (tag === undefined) return state.all(node);
      // In place, so handlers find the element among its parent's children.
      node.properties[TAG] = undefined;
      node.tagName = tag;
      return Object.hasOwn(state.handlers, tag)
        ? state.handlers[tag]!(state, node, parent)
        : state.all(node);
    },

    a(state, node) {
      if (hasProp(node, "dataFootnoteBackref")) return undefined;
      if (hasProp(node, "dataFootnoteRef")) return footnoteReference(node);
      const href = stringProp(node, "href");
      const content = state.all(node) as PhrasingContent[];
      if (href === undefined) return content;
      const result = link(ctx.link(href), content);
      result.title = stringProp(node, "title") ?? null;
      return result;
    },

    img(_state, node) {
      const src = stringProp(node, "src");
      if (!src) return undefined;
      return {
        type: "image",
        url: ctx.link(src),
        alt: stringProp(node, "alt") ?? "",
        title: stringProp(node, "title") ?? null,
      };
    },

    span(state, node) {
      const tex = stringProp(node, TEX);
      if (tex !== undefined) {
        const classes = classList(node);
        if (classes.includes("katex-display")) {
          return { type: "math", value: tex.trim() } satisfies Math;
        }
        if (classes.includes("katex")) {
          return { type: "inlineMath", value: tex.trim() } satisfies InlineMath;
        }
      }
      return state.all(node);
    },

    pre(_state, node) {
      const { code, language } = codeBlock(node);
      const block = fence(code, language ?? null);
      const filename = stringProp(node, "filename");
      return filename
        ? [paragraph([{ type: "inlineCode", value: filename }]), block]
        : block;
    },

    sup(state, node) {
      const refs = childElements(node, "a").filter((a) =>
        hasProp(a, "dataFootnoteRef"),
      );
      if (refs.length > 0) {
        return refs.flatMap((a) => footnoteReference(a) ?? []);
      }
      return rawHtml(state, node, undefined);
    },

    section(state, node, parent) {
      if (!hasProp(node, "dataFootnotes")) return rawBlock(state, node, parent);
      return childElements(node, "ol")
        .flatMap((ol) => childElements(ol, "li"))
        .flatMap((li): FootnoteDefinition[] => {
          const label = footnoteLabel(
            stringProp(li, "id"),
            /^(?:user-content-)?fn-(.+)$/,
          );
          if (!label) return [];
          return [
            {
              type: "footnoteDefinition",
              identifier: label.toLowerCase(),
              label,
              children: flow(state, li) as FootnoteDefinition["children"],
            },
          ];
        });
    },

    "docyard-callout"(state, node) {
      return alert(
        stringProp(node, "type"),
        stringProp(node, "title"),
        flow(state, node),
      );
    },

    "code-tabs"(state, node) {
      const tabs: [string, string][] = [
        ["match", stringProp(node, "match-label") ?? "match()"],
        ["direct", stringProp(node, "direct-label") ?? "direct op"],
      ];
      return tabs.flatMap(([name, label]) => {
        const content = slot(node, name);
        return content
          ? [paragraph([strong(label)]), ...flow(state, content)]
          : [];
      });
    },

    "u-tabs": itemsHandler,
    "u-accordion": itemsHandler,

    "docyard-steps"(state, node) {
      const items = childElements(node, "docyard-step").map((step) =>
        listItem(stepContent(state, step), true),
      );
      return items.length > 0 ? list(items, true) : undefined;
    },

    "docyard-step"(state, node) {
      return stepContent(state, node);
    },

    "docyard-notebook-output"(_state, node) {
      const data = decodeBase64Utf8(stringProp(node, "data") ?? "");
      if (stringProp(node, "kind") !== "html") return fence(data, "text");
      const plain = stringProp(node, "plain");
      return plain
        ? fence(decodeBase64Utf8(plain), "text")
        : fence(data, "html");
    },

    "docyard-notebook-meta"(_state, node) {
      const lastRun = stringProp(node, "last-run");
      return lastRun ? paragraph(`Last run: ${lastRun}`) : undefined;
    },

    "u-button"(state, node, parent) {
      const url = stringProp(node, "to") ?? stringProp(node, "href");
      const content = labelled(state, node) as PhrasingContent[];
      const out = url ? [link(ctx.link(url), content)] : content;
      // Buttons written on their own lines are stored side by side;
      // a space keeps their links apart.
      const siblings = parent?.children ?? [];
      const next = siblings[siblings.indexOf(node) + 1];
      if (next?.type === "element") out.push(text(" "));
      return out;
    },

    "u-badge"(state, node) {
      return labelled(state, node);
    },

    "u-kbd"(_state, node) {
      return {
        type: "inlineCode",
        value: stringProp(node, "value") ?? textContent(node),
      };
    },

    "u-separator"() {
      return { type: "thematicBreak" };
    },

    "u-alert"(state, node) {
      const description = stringProp(node, "description");
      return alert("note", stringProp(node, "title"), [
        ...(description ? [paragraph(description)] : []),
        ...flow(state, node),
      ]);
    },

    "u-card"(state, node) {
      const out: FlowContent[] = [];
      const header = slot(node, "header");
      const title = stringProp(node, "title");
      if (header) {
        const content = state.all(header);
        out.push(
          ...(content.every(isPhrasing)
            ? [paragraph([strong(content)])]
            : (state.toFlow(content) as FlowContent[])),
        );
      } else if (title) {
        out.push(paragraph([strong(title)]));
      }
      const description = stringProp(node, "description");
      if (description) out.push(paragraph(description));
      const body = node.children.filter(
        (child) =>
          !isElement(child) ||
          !["header", "footer"].includes(slotName(child) ?? ""),
      );
      out.push(...flow(state, { ...node, children: body }));
      const footer = slot(node, "footer");
      if (footer) out.push(...flow(state, footer));
      return out;
    },

    eyebrow(state, node) {
      return labelled(state, node);
    },

    "docyard-hero"(_state, node) {
      return heroNodes(
        {
          title: stringProp(node, "title"),
          eyebrow: stringProp(node, "eyebrow"),
          lead: stringProp(node, "lead"),
          badge: objectProp(node, "badge") ?? stringProp(node, "badge"),
          specs: objectProp(node, "specs"),
          links: objectProp(node, "links"),
          terminal: stringProp(node, "terminal"),
          image: objectProp(node, "image"),
        },
        ctx.link,
      );
    },

    "docyard-team-grid"(_state, node) {
      return teamList(objectProp(node, "members"), ctx.link);
    },

    "docyard-family-sites"() {
      return familySitesList(ctx.familySites);
    },

    "docyard-timeline"(_state, node) {
      return timelineList(objectProp(node, "milestones"));
    },

    "docyard-contact-card"(_state, node) {
      return contactList(objectProp(node, "contact"), ctx.link);
    },

    "docyard-blog-card"(_state, node) {
      return paragraph(
        blogCardLine(
          {
            path: stringProp(node, "path"),
            title: stringProp(node, "title"),
            date: stringProp(node, "date"),
            description: stringProp(node, "description"),
          },
          ctx.link,
        ),
      );
    },

    "docyard-license-grid"(_state, node) {
      return lineList(
        childElements(node, "docyard-license-card").map(licenseLine),
      );
    },

    "docyard-license-card"(_state, node) {
      return paragraph(licenseLine(node));
    },

    "docyard-cross-ref"(_state, node) {
      const target = stringProp(node, "target") ?? "";
      const entry = ctx.crossrefs.get(target);
      if (!entry) return text(`?@${target}`);
      const url =
        entry.path === ctx.path
          ? `#${target}`
          : ctx.link(`${entry.path}#${target}`);
      return link(
        url,
        `${CROSSREF_LABELS[entry.kind] ?? "Ref"} ${entry.number}`,
      );
    },

    // The formula with its number as a TeX tag, after its anchor on a line
    // of its own.
    "docyard-equation"(state, node) {
      const number = floatNumber(node);
      const content = state.all(node);
      const math = content.findLast(
        (child): child is Math => child.type === "math",
      );
      if (math) math.value = `${math.value} \\tag{${number}}`;
      else content.push(paragraph(`(${number})`));
      return [...floatAnchor(node), ...content];
    },

    "docyard-figure"(_state, node) {
      const src = stringProp(node, "src");
      const alt = stringProp(node, "alt");
      const number = floatNumber(node);
      return [
        ...(src
          ? [paragraph([{ type: "image", url: ctx.link(src), alt: alt ?? "" }])]
          : []),
        paragraph([
          ...floatAnchor(node),
          emphasis(alt ? `Figure ${number}: ${alt}` : `Figure ${number}`),
        ]),
      ];
    },

    "docyard-table"(state, node) {
      const caption = stringProp(node, "caption");
      const number = floatNumber(node);
      return [
        paragraph([
          ...floatAnchor(node),
          emphasis(caption ? `Table ${number}: ${caption}` : `Table ${number}`),
        ]),
        ...flow(state, node),
      ];
    },

    "docyard-cite"(_state, node) {
      const keys = (stringProp(node, "bib") ?? "")
        .split(/[\s,]+/)
        .filter(Boolean);
      const entries = ctx.bibliographies.get(DEFAULT_BIBLIOGRAPHY_PATH) ?? [];
      return keys.flatMap((key, i) => {
        const entry = entries.find((e) => e.key === key);
        const label =
          ctx.csl && entry
            ? formatInlineCite(entry, ctx.csl, cited.indexOf(key) + 1)
            : `[${key}]`;
        const href = citationHref(ctx.bibliographyPath, key, listed.has(key));
        const ref = href ? link(ctx.link(href), label) : text(label);
        return i > 0 ? [text(", "), ref] : [ref];
      });
    },

    // The cited entries in the order of first citation, under a heading.
    bibliography(_state, node) {
      const entries = ctx.bibliographies.get(
        stringProp(node, "path") ?? DEFAULT_BIBLIOGRAPHY_PATH,
      );
      if (!entries) return paragraph(BIBLIOGRAPHY_ERROR);
      const rows = cited.flatMap((key, i) => {
        const entry = entries.find((e) => e.key === key);
        return entry ? [{ entry, num: i + 1 }] : [];
      });
      if (rows.length === 0) return undefined;
      const title = stringProp(node, "title") ?? "References";
      return [
        ...(title
          ? [{ type: "heading", depth: 2, children: [text(title)] } as Heading]
          : []),
        ...bibliographyList(ctx, rows),
      ];
    },

    // Every entry in file order; in a numbered style cited entries keep
    // their numbers and the others are numbered after them.
    "full-bibliography"(_state, node) {
      const entries = ctx.bibliographies.get(
        stringProp(node, "path") ?? DEFAULT_BIBLIOGRAPHY_PATH,
      );
      if (!entries) return paragraph(BIBLIOGRAPHY_ERROR);
      const numbers = new Map(
        isNumberedCslStyle(ctx.csl) ? cited.map((key, i) => [key, i + 1]) : [],
      );
      let next = cited.length + 1;
      return bibliographyList(
        ctx,
        entries.map((entry) => ({
          entry,
          num: numbers.get(entry.key) ?? next++,
        })),
      );
    },

    "docyard-cite-us"(_state, node) {
      return citationFence(objectProp(node, "citation"));
    },
  };

  // The anchor of a figure, table, or equation, when it has an id.
  function floatAnchor(node: Element): Html[] {
    const id = stringProp(node, "id");
    return id ? [anchor(id)] : [];
  }

  // The number of a figure, table, or equation, "?" when it has none.
  function floatNumber(node: Element): number | "?" {
    return ctx.crossrefs.get(stringProp(node, "id") ?? "")?.number ?? "?";
  }

  for (const tag of RAW_INLINE_TAGS) {
    if (!(tag in handlers)) handlers[tag] = rawHtml;
  }
  for (const tag of RAW_BLOCK_TAGS) {
    if (!(tag in handlers)) handlers[tag] = rawBlock;
  }
  return handlers;
}

const BIBLIOGRAPHY_ERROR = "The references failed to load.";

// The tabs or items of a Nuxt UI tabs or accordion element: each label in
// bold, then its content (a slot named by the item, or its content text).
const itemsHandler: Handle = (state, node) => {
  const items = objectProp<
    { label?: string; content?: string; slot?: string }[]
  >(node, "items");
  if (!Array.isArray(items)) return state.all(node);
  return items.flatMap((item) => {
    const out: FlowContent[] = [];
    if (item.label) out.push(paragraph([strong(item.label)]));
    const content = item.slot ? slot(node, item.slot) : undefined;
    if (content) out.push(...flow(state, content));
    else if (item.content) out.push(paragraph(item.content));
    return out;
  });
};

// A step's title in bold, then its content.
function stepContent(state: State, node: Element): FlowContent[] {
  const title = stringProp(node, "title");
  return [...(title ? [paragraph([strong(title)])] : []), ...flow(state, node)];
}

// A license links its file in the repository, else its canonical text.
function licenseLine(node: Element): PhrasingContent[] {
  const title = stringProp(node, "title") ?? "";
  const url =
    webLink(stringProp(node, "repo")) ?? webLink(stringProp(node, "link"));
  return [url ? link(url, title) : text(title)];
}
