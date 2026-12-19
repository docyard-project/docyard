// An API reference page as one Markdown document,
// built from the view and the block list the HTML page builds
// and written in the order the HTML page shows them:
// the title, the kind line, the summary,
// the item's own parts (DocsApiItem), and one section per block.
// The prose of an API file is Markdown already,
// so it passes through with its `docyard:` links resolved.
import type {
  ApiView,
  DocyardContent,
  DocyardExample,
  DocyardFileMeta,
  DocyardItem,
  DocyardParam,
  DocyardRef,
  DocyardSecurityRequirement,
  DocyardTypeParam,
  ItemSummary,
} from "../../app/types/docyard-api";
import {
  exampleFence,
  fenceCode,
  flagLabel,
  highlightLanguage,
} from "../../app/utils/apiExamples";
import { idNames } from "../../app/utils/apiId";
import {
  kindLabel,
  pageTitle,
  qualifiedName,
  sourceRef,
  visibilityLabel,
} from "../../app/utils/apiLabels";
import { resolveProseHref } from "../../app/utils/apiMarkdown";
import { paramBadges, paramName } from "../../app/utils/apiParams";
import { linkifyTypeText, unlinkedSee } from "../../app/utils/apiRefs";
import {
  apiLinkHref,
  type ApiMount,
  type ApiVersions,
  versionLabel,
} from "../../app/utils/apiRoute";
import {
  nestedModules,
  pageBlocks,
  type PageBlock,
} from "../../app/utils/apiSections";
import {
  isWebhook,
  summarizeItem,
  type ApiIndex,
} from "../../app/utils/apiView";
import {
  buildOpenApiOverview,
  describeSecurityScheme,
  schemeScopes,
  type OpenApiGroup,
} from "../../app/utils/openApiSummary";

export interface ApiPageInput {
  index: ApiIndex;
  // buildApiView of the page's slug.
  view: ApiView;
  mount: ApiMount;
  versions: ApiVersions | null;
  // bodyToMarkdown of a hand-written page at this address.
  contentPage: string | null;
  // The hand-written page's title, which the HTML header shows instead of
  // the API's.
  contentTitle?: string;
  // The hand-written page's description, which the HTML header shows under
  // the title (as written: the API page does not hide one derived from the
  // first paragraph).
  contentDescription?: string;
  // The published OpenAPI file, through link.
  specUrl: string | null;
  // Set for a page of a past site version: its slug, and the page of the
  // current version the archived banner links to, before link.
  archived?: { slug: string; latestPath: string } | null;
  // linkRewriter of the page's site.
  link: (href: string) => string;
}

interface Writer {
  file: DocyardFileMeta;
  index: ApiIndex;
  mount: ApiMount;
  link: (href: string) => string;
}

// The page of the item that `slug` names, or null when it names none.
export function apiPageToMarkdown(input: ApiPageInput): string | null {
  const view = input.view;
  if (view.notFound) return null;
  const w: Writer = {
    file: view.file,
    index: input.index,
    mount: input.mount,
    link: input.link,
  };
  const subject = view.item ?? view.root;
  const title = pageTitle(view.file, view.item);

  // An OpenAPI file's index is a page of its own, as on the site; it shows
  // no hand-written page.
  if (view.file.language === "openapi" && !view.item && view.file.spec) {
    return finish([
      `# ${escapeText(title)}`,
      archivedLine(w, input.archived),
      subject ? kindLine(w, view, subject, input.versions) : "",
      ...openApiIndex(w, input.specUrl),
    ]);
  }

  // A hand-written page comes first under its own title, and the header's
  // kind, summary, and facts give way to it, as on the HTML page.
  const content = input.contentPage?.trim() ?? "";
  const parts: string[] = [
    `# ${escapeText((content && input.contentTitle) || title)}`,
  ];
  if (content) {
    if (input.contentDescription?.trim()) {
      parts.push(blockquote(escapeText(input.contentDescription.trim())));
    }
    parts.push(archivedLine(w, input.archived), content, "---");
  } else if (subject) {
    parts.push(archivedLine(w, input.archived));
    parts.push(kindLine(w, view, subject, input.versions));
    if (subject.summary) parts.push(prose(w, subject.summary));
    parts.push(factsLine(w, subject, !view.item));
  }
  if (view.item) {
    parts.push(...itemParts(w, view.item));
  } else if (view.root?.description) {
    parts.push(prose(w, view.root.description));
  }
  const blocks = pageBlocks({
    item: view.item,
    root: view.root,
    members: view.members,
    derived: view.derived,
    aliases: view.aliases,
    modules: nestedModules(view.index),
  });
  for (const block of blocks) {
    parts.push(...blockParts(w, view, subject, block));
  }
  return finish(parts);
}

// The line of the archived banner, which every page of a past site version
// shows (see page.ts).
function archivedLine(w: Writer, archived: ApiPageInput["archived"]): string {
  if (!archived) return "";
  const latest = destination(w.link(archived.latestPath));
  return `You are viewing archived docs for **${escapeText(archived.slug)}**. [View latest](${latest})`;
}

function finish(parts: string[]): string {
  return `${parts.filter((p) => p !== "").join("\n\n")}\n`;
}

// "Class in pkg.mod, version 2.0": the kind, the parent, and the version
// of a versioned API.
function kindLine(
  w: Writer,
  view: ApiView,
  subject: DocyardItem,
  versions: ApiVersions | null,
): string {
  const webhook = isWebhook(subject, w.index.byId);
  let line = kindLabel(subject.kind, subject.subkind, webhook);
  if (view.item && subject.path.length > 1) {
    line += ` in ${escapeText(qualifiedName(w.file, subject.path.slice(0, -1)))}`;
  }
  if (w.mount.version) line += `, version ${versionText(w.mount, versions)}`;
  return line;
}

// The version as the version selector names it.
function versionText(mount: ApiMount, versions: ApiVersions | null): string {
  const version = versions?.versions.find((v) => v.slug === mount.version);
  return escapeText(
    version ? versionLabel(version).label : (mount.version ?? ""),
  );
}

// What the HTML header shows beside the kind: modifiers, visibility,
// feature gates, the version of the API on its index, since when the item
// exists, and its source.
function factsLine(
  w: Writer,
  subject: DocyardItem | null,
  index: boolean,
): string {
  if (!subject) return "";
  const facts: string[] = [...(subject.modifiers ?? []).map(escapeText)];
  const visibility = visibilityLabel(subject.visibility);
  if (visibility) facts.push(escapeText(visibility));
  if (subject.synthesized) facts.push("generated");
  for (const f of subject.features ?? []) facts.push(`feature ${code(f)}`);
  if (index && w.file.version) {
    facts.push(`Version ${escapeText(w.file.version)}`);
  }
  if (subject.since) facts.push(`Since ${escapeText(subject.since)}`);
  const source = sourceRef(subject);
  if (source) {
    facts.push(
      source.url
        ? `Source: [${code(source.label)}](${destination(source.url)})`
        : `Source: ${code(source.label)}`,
    );
  }
  return facts.join(" · ");
}

// What an item's page shows between its header and its blocks.
function itemParts(w: Writer, item: DocyardItem): string[] {
  const parts: string[] = [];
  if (item.deprecated) {
    const { since, message, replacement } = item.deprecated;
    const notice = [
      `**Deprecated**${since ? ` since ${escapeText(since)}` : ""}`,
    ];
    if (message) notice.push(prose(w, message));
    if (replacement && !message?.includes(`docyard:${replacement}`)) {
      notice.push(`Use ${itemLink(w, replacement)} instead.`);
    }
    parts.push(blockquote(notice.join("\n\n")));
  }
  if (item.aliasOf) {
    parts.push(`Defined in ${itemLink(w, item.aliasOf)}.`);
  } else if (item.inheritedFrom) {
    parts.push(`Inherited from ${itemLink(w, item.inheritedFrom)}.`);
  }
  if (item.signature) {
    parts.push(fenceCode(item.signature, signatureLanguage(w.file, item)));
  }
  if (item.decorators?.length) {
    parts.push(item.decorators.map((d) => `- ${code(d.text)}`).join("\n"));
  }
  for (const relation of ["extends", "implements"] as const) {
    const bases = (item.bases ?? []).filter((b) => b.relation === relation);
    if (bases.length === 0) continue;
    const label = relation === "extends" ? "Extends" : "Implements";
    const names = bases.map((b) => typeText(w, b.text, item.refs, b.id));
    parts.push(`${label}: ${names.join(", ")}`);
  }
  if (item.description) parts.push(prose(w, item.description));
  return parts;
}

// `python`, `rust`, `ts`, and `http` for an OpenAPI operation; the other
// items of an OpenAPI file (schemas, fields) have a plain declaration.
function signatureLanguage(file: DocyardFileMeta, item: DocyardItem): string {
  if (file.language === "openapi") {
    return item.kind === "operation" ? "http" : "text";
  }
  return highlightLanguage(file.language);
}

function blockParts(
  w: Writer,
  view: ApiView,
  subject: DocyardItem | null,
  block: PageBlock,
): string[] {
  const parts = [`## ${escapeText(block.label)}`];
  const refs = subject?.refs;
  switch (block.type) {
    case "members":
      if (block.group) {
        parts.push(memberList(w, block.group.items, !view.item, 0));
      }
      break;
    case "modules":
      parts.push(linkList(w, nestedModules(view.index), true));
      break;
    case "derived":
      parts.push(linkList(w, view.derived, false));
      break;
    case "aliases":
      parts.push(linkList(w, view.aliases, true));
      break;
    case "overloads":
      (subject?.overloads ?? []).forEach((o, i) => {
        parts.push(`### Overload ${i + 1}`);
        parts.push(fenceCode(o.signature, signatureLanguage(w.file, subject!)));
        if (o.doc) parts.push(prose(w, o.doc));
        if (o.params?.length) parts.push(paramTable(w, o.params, refs));
        if (o.returns?.type || o.returns?.doc) {
          parts.push(typedTable(w, [o.returns], refs));
        }
      });
      break;
    case "typeParams":
      parts.push(typeParamTable(w, subject?.typeParams ?? [], refs));
      break;
    case "params":
      parts.push(paramTable(w, subject?.params ?? [], refs));
      break;
    case "returns":
      if (subject?.returns) parts.push(typedTable(w, [subject.returns], refs));
      break;
    case "yields":
      if (subject?.yields) parts.push(typedTable(w, [subject.yields], refs));
      break;
    case "raises":
      parts.push(typedTable(w, subject?.raises ?? [], refs));
      break;
    case "request": {
      const request = subject?.http?.request;
      if (!request) break;
      if (request.required) parts.push("Required.");
      if (request.description) parts.push(prose(w, request.description));
      parts.push(...contentParts(w, request.content ?? [], refs));
      break;
    }
    case "responses":
      for (const r of subject?.http?.responses ?? []) {
        parts.push(`### ${escapeText(r.status)}`);
        if (r.description) parts.push(prose(w, r.description));
        parts.push(...contentParts(w, r.content ?? [], refs));
        if (r.headers?.length) parts.push(paramTable(w, r.headers, refs));
      }
      break;
    case "security":
      parts.push(
        "Any one of the following authorizes the call.",
        securityList(w, subject?.http?.security ?? []),
      );
      break;
    case "examples":
      parts.push(...examples(w, subject?.examples ?? []));
      break;
    case "section":
      if (block.section) {
        parts.push(prose(w, block.section.markdown));
        const see = block.withSee
          ? unlinkedSee(subject?.see ?? [], block.section.markdown)
          : [];
        if (see.length > 0) parts.push(seeList(w, see));
      }
      break;
    case "see":
      parts.push(seeList(w, subject?.see ?? []));
      break;
  }
  return parts;
}

// The member lines of a group. On the index a module lists its own items
// below it, so the index reaches every module and item.
function memberList(
  w: Writer,
  members: readonly ItemSummary[],
  nested: boolean,
  depth: number,
): string {
  const indent = "  ".repeat(depth);
  return members
    .map((m) => {
      let line = `${indent}${itemLine(w, m, m.name, false)}`;
      // Each card shows the member's signature; the lines nested under a
      // module on the index stay short.
      if (depth === 0 && m.signature)
        line += `\n${indent}  ${code(m.signature)}`;
      if (!nested || (m.kind !== "module" && m.kind !== "namespace")) {
        return line;
      }
      const children = (w.index.children.get(m.id) ?? []).map((it) =>
        summarizeItem(it, isWebhook(it, w.index.byId)),
      );
      return children.length > 0
        ? `${line}\n${memberList(w, children, true, depth + 1)}`
        : line;
    })
    .join("\n");
}

// Subclasses, implementors, aliases, and nested modules, as ApiLinkList
// shows them: the kind beside each name.
function linkList(
  w: Writer,
  items: readonly ItemSummary[],
  qualified: boolean,
): string {
  return items
    .map((m) => {
      const name = qualified
        ? qualifiedName(w.file, [...idNames(m.id).slice(1, -1), m.name])
        : m.name;
      return itemLine(w, m, name, true);
    })
    .join("\n");
}

// "- [name](address) (badges): summary".
function itemLine(
  w: Writer,
  m: ItemSummary,
  name: string,
  showKind: boolean,
): string {
  const badges: string[] = [];
  if (m.deprecated) badges.push("deprecated");
  const showsSubkind =
    !!m.subkind &&
    m.kind !== "operation" &&
    !(m.kind === "method" && m.subkind === "special");
  if (showKind || m.webhook || showsSubkind) {
    badges.push(kindLabel(m.kind, m.subkind, m.webhook));
  }
  badges.push(...(m.modifiers ?? []));
  for (const f of m.features ?? []) badges.push(`feature ${code(f)}`);
  const visibility = visibilityLabel(m.visibility);
  if (visibility) badges.push(visibility);
  if (m.synthesized) badges.push("generated");
  if (m.aliasOf) badges.push(`defined in ${code(belowRoot(w, m.aliasOf))}`);
  else if (m.inheritedFrom) {
    const names = idNames(m.inheritedFrom);
    badges.push(
      `inherited from ${code(qualifiedName(w.file, names.slice(-2)))}`,
    );
  }
  let line = `- [${escapeText(name)}](${destination(w.link(apiLinkHref(w.mount, m.id)))})`;
  if (badges.length > 0) line += ` (${badges.join(", ")})`;
  if (m.summary) line += `: ${inline(prose(w, m.summary))}`;
  return line;
}

function paramTable(
  w: Writer,
  params: readonly DocyardParam[],
  refs: readonly DocyardRef[] | undefined,
): string {
  return table(
    ["Name", "Type", "Default", "Description"],
    params.map((p) => {
      const badges = paramBadges(p).map((b) => b.label);
      const type = [
        p.type ? typeText(w, p.type, refs) : "",
        badges.length > 0 ? `(${badges.join(", ")})` : "",
      ]
        .filter(Boolean)
        .join(" ");
      return [
        code(paramName(p)),
        type,
        p.default !== undefined ? code(p.default) : "",
        p.doc ? inline(prose(w, p.doc)) : "",
      ];
    }),
  );
}

function typeParamTable(
  w: Writer,
  params: readonly DocyardTypeParam[],
  refs: readonly DocyardRef[] | undefined,
): string {
  return table(
    ["Name", "Constraint", "Default", "Description"],
    params.map((p) => [
      code(p.name) + (p.kind && p.kind !== "type" ? ` (${p.kind})` : ""),
      p.bound ? typeText(w, p.bound, refs) : "",
      p.default !== undefined ? code(p.default) : "",
      p.doc ? inline(prose(w, p.doc)) : "",
    ]),
  );
}

// Returns, Yields, and Raises: a type and what it means.
function typedTable(
  w: Writer,
  rows: readonly { type?: string; id?: string; doc?: string }[],
  refs: readonly DocyardRef[] | undefined,
): string {
  return table(
    ["Type", "Description"],
    rows.map((r) => [
      r.type ? typeText(w, r.type, refs, r.id) : "",
      r.doc ? inline(prose(w, r.doc)) : "",
    ]),
  );
}

// The media types of a request or response, each with its examples.
function contentParts(
  w: Writer,
  content: readonly DocyardContent[],
  refs: readonly DocyardRef[] | undefined,
): string[] {
  return content.flatMap((c) => [
    c.type
      ? `${code(c.mediaType)}: ${typeText(w, c.type, refs)}`
      : code(c.mediaType),
    ...examples(w, c.examples ?? []),
  ]);
}

function securityList(
  w: Writer,
  security: readonly DocyardSecurityRequirement[],
): string {
  const schemes = w.file.securitySchemes ?? [];
  return security
    .map((alt) => {
      // The schemes of one alternative are needed together.
      const uses = alt.schemes.map((use) => {
        const scheme = schemes.find((s) => s.name === use.name);
        let text = code(use.name);
        if (scheme) text += `: ${escapeText(describeSecurityScheme(scheme))}`;
        if (use.scopes?.length) {
          text += `, scopes ${use.scopes.map(code).join(", ")}`;
        }
        return text;
      });
      return `- ${uses.join("; and ")}`;
    })
    .join("\n");
}

function examples(w: Writer, list: readonly DocyardExample[]): string[] {
  return list.flatMap((ex) => {
    const head = [
      ex.title ? `**${escapeText(ex.title)}**` : "",
      ex.flags?.length
        ? `(${ex.flags.map((f) => escapeText(flagLabel(f))).join(", ")})`
        : "",
    ]
      .filter(Boolean)
      .join(" ");
    return [head, ex.text ? prose(w, ex.text) : "", exampleFence(ex)].filter(
      Boolean,
    );
  });
}

function seeList(w: Writer, links: readonly DocyardRef[]): string {
  return links
    .map((ref) => {
      if (ref.id) {
        const href = destination(w.link(apiLinkHref(w.mount, ref.id)));
        return `- [${code(ref.text)}](${href})`;
      }
      if (ref.url) {
        return `- [${escapeText(ref.text)}](${destination(ref.url)})`;
      }
      return `- ${escapeText(ref.text)}`;
    })
    .join("\n");
}

// The OpenAPI overview (DocsOpenApi): versions and the spec, the
// description, servers, authentication, and the operations of each tag.
function openApiIndex(w: Writer, specUrl: string | null): string[] {
  const overview = buildOpenApiOverview(w.index.file, w.mount);
  const parts: string[] = [];
  const facts: string[] = [];
  if (w.file.version) facts.push(`Version ${escapeText(w.file.version)}`);
  if (w.file.generator.toolVersion) {
    facts.push(`OpenAPI ${escapeText(w.file.generator.toolVersion)}`);
  }
  if (specUrl) facts.push(`[Raw spec](${destination(specUrl)})`);
  if (facts.length > 0) parts.push(facts.join(" · "));
  if (overview.description) parts.push(prose(w, overview.description));

  const servers = w.file.servers ?? [];
  if (servers.length > 0) {
    parts.push(
      "## Servers",
      servers.map((s) => serverItem(w, s.url, s.description)).join("\n"),
    );
  }
  const schemes = w.file.securitySchemes ?? [];
  if (schemes.length > 0) {
    parts.push(
      "## Authentication",
      schemes
        .map((s) => {
          let line = `- ${code(s.name)}: ${escapeText(describeSecurityScheme(s))}`;
          const scopes = schemeScopes(s);
          if (scopes.length > 0) {
            line += `. Scopes: ${scopes.map(code).join(", ")}`;
          }
          return s.description
            ? `${line}\n\n${indent(prose(w, s.description), "  ")}`
            : line;
        })
        .join("\n"),
    );
  }
  const named = overview.groups.some((g) => g.name !== "");
  for (const group of overview.groups) {
    parts.push(...operationGroup(w, group, named));
  }
  return parts;
}

// One tag's operations under a heading of its own. The untagged ones,
// which the HTML shows without a heading, get one so that they are not
// read as the previous tag's.
function operationGroup(
  w: Writer,
  group: OpenApiGroup,
  named: boolean,
): string[] {
  const heading = group.name
    ? escapeText(group.name)
    : named
      ? "Other operations"
      : "Operations";
  const lines = group.operations.map((op) => {
    let line = `- [${code(`${op.method} ${op.route}`)}](${destination(w.link(op.href))})`;
    if (op.operationId) line += ` ${code(op.operationId)}`;
    const flags = [
      op.webhook ? "webhook" : "",
      op.deprecated ? "deprecated" : "",
    ];
    if (flags.some(Boolean)) line += ` (${flags.filter(Boolean).join(", ")})`;
    if (op.summary) line += `: ${inline(prose(w, op.summary))}`;
    return line;
  });
  return [
    `## ${heading}`,
    group.description ? prose(w, group.description) : "",
    lines.join("\n"),
  ];
}

// A link to a documented item, labeled with its path below the root.
function itemLink(w: Writer, id: string): string {
  const href = destination(w.link(apiLinkHref(w.mount, id)));
  return `[${code(belowRoot(w, id))}](${href})`;
}

function belowRoot(w: Writer, id: string): string {
  const names = idNames(id);
  return qualifiedName(w.file, names.length > 1 ? names.slice(1) : names);
}

// A type as adjacent code spans, each name the item's refs resolve linked
// to its page or its documentation, as ApiTypeText links them. A row's own
// `id` names the whole type.
function typeText(
  w: Writer,
  type: string,
  refs: readonly DocyardRef[] | undefined,
  id?: string,
): string {
  const all = id ? [{ text: type, id }, ...(refs ?? [])] : refs;
  return linkifyTypeText(type, all)
    .map((part) => {
      const href = part.id
        ? w.link(apiLinkHref(w.mount, part.id))
        : (part.url ?? null);
      return href === null
        ? code(part.text)
        : `[${code(part.text)}](${destination(href)})`;
    })
    .join("");
}

// A `docyard:` link target in prose: an inline link's destination
// (`](docyard:x)`, `](<docyard:x>)`; a bare one may hold balanced
// parentheses, two levels deep, as CommonMark allows any depth), a reference definition's
// (`[r]: docyard:x`, `[r]: <docyard:x>`), or an autolink (`<docyard:x>`).
const DOCYARD_TARGET =
  /(\]\(\s*|^ {0,3}\[[^\]\n]+\]:[ \t]*)(?:<(docyard:[^\s<>]*)>|(docyard:(?:[^\s()<>]|\((?:[^\s()<>]|\([^\s()<>]*\))*\))*))|<(docyard:[^\s<>]*)>/gm;

// Prose of the API file with each `docyard:` target replaced by the address
// of the item's page. Code (fences and code spans) stays as written, and a
// target that names no item keeps its text.
function prose(w: Writer, markdown: string): string {
  const text = markdown.trim();
  const inCode = codeRanges(text);
  return text.replace(
    DOCYARD_TARGET,
    (
      whole: string,
      before: string | undefined,
      bracketed: string | undefined,
      bare: string | undefined,
      autolink: string | undefined,
      at: number,
    ) => {
      if (inCode.some(([start, end]) => at >= start && at < end)) return whole;
      const target = bracketed ?? bare ?? autolink ?? "";
      const href = resolveProseHref(target, w.mount);
      if (href === null) return whole;
      const address = destination(w.link(href));
      // An autolink shows its target as its text.
      return autolink
        ? `[${escapeText(autolink)}](${address})`
        : `${before}${address}`;
    },
  );
}

// The ranges of a Markdown text that are code: fenced blocks, then code
// spans in the rest.
function codeRanges(text: string): [number, number][] {
  const ranges: [number, number][] = [];
  let fence: { marker: string; start: number } | null = null;
  let offset = 0;
  for (const line of text.split("\n")) {
    const marker = /^ {0,3}(`{3,}|~{3,})/.exec(line)?.[1];
    const end = offset + line.length + 1;
    if (fence) {
      if (
        marker &&
        marker[0] === fence.marker[0] &&
        marker.length >= fence.marker.length
      ) {
        ranges.push([fence.start, end]);
        fence = null;
      }
    } else if (marker) {
      fence = { marker, start: offset };
    }
    offset = end;
  }
  if (fence) ranges.push([fence.start, text.length]);
  // Code spans, found with the fences blanked out.
  let rest = text;
  for (const [start, end] of ranges) {
    rest = rest.slice(0, start) + " ".repeat(end - start) + rest.slice(end);
  }
  for (const m of rest.matchAll(/(?<!`)(`+)(?!`)[\s\S]*?(?<!`)\1(?!`)/g)) {
    ranges.push([m.index, m.index + m[0].length]);
  }
  return ranges;
}

// A server's list item: its address, its description's first paragraph on
// the same line, and the further paragraphs (such as the text of the
// server's variables) indented below it.
function serverItem(w: Writer, url: string, description?: string): string {
  const line = `- ${code(url)}`;
  if (!description) return line;
  const text = prose(w, description).trim();
  const end = text.search(/\n[ \t]*\n/);
  const first = end === -1 ? text : text.slice(0, end);
  const rest = end === -1 ? "" : text.slice(end).trim();
  return `${line}: ${inline(first)}${rest ? `\n\n${indent(rest, "  ")}` : ""}`;
}

// Prose on one line, for a list item or a table cell.
function inline(markdown: string): string {
  return markdown.replace(/\s*\n\s*/g, " ");
}

function table(header: string[], rows: string[][]): string {
  const row = (cells: string[]) =>
    `| ${cells.map((c) => c.replace(/(?<!\\)\|/g, "\\|")).join(" | ")} |`;
  return [
    row(header),
    `| ${header.map(() => "---").join(" | ")} |`,
    ...rows.map(row),
  ].join("\n");
}

function blockquote(markdown: string): string {
  return markdown
    .split("\n")
    .map((line) => (line ? `> ${line}` : ">"))
    .join("\n");
}

function indent(markdown: string, by: string): string {
  return markdown
    .split("\n")
    .map((line) => (line ? by + line : line))
    .join("\n");
}

// A code span that holds `text` on one line, whatever backticks it has.
function code(text: string): string {
  const value = text.replace(/\s*\n\s*/g, " ");
  const longest = Math.max(
    0,
    ...(value.match(/`+/g) ?? []).map((run) => run.length),
  );
  const ticks = "`".repeat(longest + 1);
  const pad = /^`|`$/.test(value) || /^ .*\S.* $/.test(value) ? " " : "";
  return `${ticks}${pad}${value}${pad}${ticks}`;
}

const WORD = /[\p{L}\p{N}]/u;

// Text that Markdown shows as written: the characters that start emphasis,
// code, links, or HTML are escaped, and so is an underscore at the edge of
// a word (`__init__`, `_lock`); one inside a word (`snake_case`) is text.
export function escapeText(text: string): string {
  const chars = [...text];
  return chars
    .map((ch, i) => {
      if (/[\\`*[\]<>]/.test(ch)) return `\\${ch}`;
      if (
        ch === "_" &&
        !(WORD.test(chars[i - 1] ?? "") && WORD.test(chars[i + 1] ?? ""))
      ) {
        return "\\_";
      }
      return ch;
    })
    .join("");
}

// A link destination; one with spaces or brackets goes in angle brackets.
function destination(url: string): string {
  return /[\s()<>]/.test(url)
    ? `<${url.replace(/[<>]/g, encodeURIComponent)}>`
    : url;
}
