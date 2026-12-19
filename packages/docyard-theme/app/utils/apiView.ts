import type {
  ApiView,
  DocyardFile,
  DocyardFileMeta,
  DocyardItem,
  ItemSummary,
} from "../types/docyard-api";
import { canonicalSlug, idSlug, slugToId } from "./apiId";
import { cardAnchor, hasApiPage } from "./apiRoute";

/** A file with the lookup tables every page of it needs. */
export interface ApiIndex {
  file: DocyardFile;
  meta: DocyardFileMeta;
  byId: Map<string, DocyardItem>;
  /** Direct children by parent id, in source order. */
  children: Map<string, DocyardItem[]>;
  /** Ids of the items listing the key among their `bases`, in file order. */
  derived: Map<string, DocyardItem[]>;
  /** Items whose `aliasOf` is the key, in file order. */
  aliases: Map<string, DocyardItem[]>;
  /**
   * Operations listed under a tag item that is not their parent: an
   * operation lives under its first tag and is listed under every tag in
   * `http.tags`. Keyed by the tag item's id, in file order.
   */
  tagged: Map<string, DocyardItem[]>;
}

/** File-level metadata: everything but the item tree. */
export function fileMeta(file: DocyardFile): DocyardFileMeta {
  const { items: _items, ...meta } = file;
  return meta;
}

/**
 * Whether `item` is a webhook: an operation inside the module that holds the
 * webhooks of an OpenAPI 3.1 file.
 */
export function isWebhook(
  item: Pick<DocyardItem, "kind" | "parent">,
  byId: ReadonlyMap<string, Pick<DocyardItem, "subkind">>,
): boolean {
  return (
    item.kind === "operation" &&
    item.parent !== undefined &&
    byId.get(item.parent)?.subkind === "webhooks"
  );
}

/** What lists, trees, and cards need about an item. */
export function summarizeItem(item: DocyardItem, webhook = false): ItemSummary {
  const out: ItemSummary = {
    id: item.id,
    name: item.name,
    kind: item.kind,
    slug: idSlug(item.id),
    order: item.order,
    deprecated: item.deprecated !== undefined,
  };
  if (item.subkind) out.subkind = item.subkind;
  if (item.summary) out.summary = item.summary;
  if (item.signature) out.signature = item.signature;
  if (item.visibility) out.visibility = item.visibility;
  if (item.modifiers?.length) out.modifiers = item.modifiers;
  if (item.synthesized) out.synthesized = true;
  if (webhook) out.webhook = true;
  if (item.features?.length) out.features = item.features;
  if (item.aliasOf) out.aliasOf = item.aliasOf;
  if (item.inheritedFrom) out.inheritedFrom = item.inheritedFrom;
  return out;
}

/**
 * The summary of a member card: the item's own summary plus the references
 * that occur in its signature, so the card can link the names in it. Only
 * references the signature uses are kept, which keeps the payload small.
 */
export function summarizeMember(
  item: DocyardItem,
  webhook = false,
): ItemSummary {
  const out = summarizeItem(item, webhook);
  const signature = item.signature ?? "";
  const refs = (item.refs ?? []).filter(
    (ref) => (ref.id || ref.url) && signature.includes(ref.text),
  );
  if (refs.length) out.refs = refs;
  return out;
}

/**
 * A member card with the anchors of the items below the member when the
 * member has no page (see hasApiPage): links to those items lead to this
 * card (see apiSlugLinkHref), each at an anchor of its own.
 */
function withBelowAnchors(index: ApiIndex, member: ItemSummary): ItemSummary {
  const segment = member.slug.at(-1);
  if (segment === undefined || hasApiPage(segment)) return member;
  const start = member.slug.length - 1;
  const anchors: string[] = [];
  const visit = (parent: string) => {
    for (const child of index.children.get(parent) ?? []) {
      anchors.push(cardAnchor(idSlug(child.id).slice(start)));
      visit(child.id);
    }
  };
  visit(member.id);
  return anchors.length ? { ...member, anchors } : member;
}

function push<K, V>(map: Map<K, V[]>, key: K, value: V) {
  const list = map.get(key);
  if (list) list.push(value);
  else map.set(key, [value]);
}

/** Build the lookup tables of a file; do this once per file, not per page. */
export function indexApiFile(file: DocyardFile): ApiIndex {
  const byId = new Map<string, DocyardItem>();
  const children = new Map<string, DocyardItem[]>();
  const derived = new Map<string, DocyardItem[]>();
  const aliases = new Map<string, DocyardItem[]>();
  const tagged = new Map<string, DocyardItem[]>();
  const tagIds = new Map<string, string[]>();
  for (const item of file.items) {
    if (item.kind === "module" && item.subkind === "tag")
      push(tagIds, item.name, item.id);
  }
  for (const item of file.items) {
    byId.set(item.id, item);
    if (item.parent) push(children, item.parent, item);
    // An item listing a base twice (a trait implemented for two type
    // arguments) derives from it once.
    for (const baseId of new Set(
      (item.bases ?? []).flatMap((b) => (b.id ? [b.id] : [])),
    )) {
      push(derived, baseId, item);
    }
    if (item.aliasOf) push(aliases, item.aliasOf, item);
    for (const tag of item.http?.tags ?? []) {
      for (const tagId of tagIds.get(tag) ?? []) {
        if (tagId !== item.parent) push(tagged, tagId, item);
      }
    }
  }
  for (const list of children.values()) list.sort((a, b) => a.order - b.order);
  return {
    file,
    meta: fileMeta(file),
    byId,
    children,
    derived,
    aliases,
    tagged,
  };
}

function emptyView(index: ApiIndex, notFound: boolean): ApiView {
  return {
    file: index.meta,
    item: null,
    members: [],
    ancestors: [],
    root: null,
    index: [],
    siblings: [],
    derived: [],
    aliases: [],
    notFound,
  };
}

/**
 * The page data of one request. `slug` is the still-encoded path after
 * `/api/<name>` (see `canonicalSlug`); the dotted form and a trailing slash
 * resolve like the canonical path. Only what the page renders is returned, so
 * the file itself never reaches the page payload.
 *
 * On the index page (`item` null) `root` and `index` are filled; on an item
 * page they are `null` and empty, which keeps the payload to the item, its
 * member summaries, and its neighbors.
 */
export function buildApiView(index: ApiIndex, slug: string[]): ApiView {
  const { file } = index;
  const canonical = canonicalSlug(slug).slug;
  const id = slugToId(file.root, canonical);
  const target = index.byId.get(id);
  if (!target) return emptyView(index, true);

  const webhook = (it: DocyardItem) => isWebhook(it, index.byId);
  const summarize = (it: DocyardItem) => summarizeItem(it, webhook(it));
  const own = index.children.get(id) ?? [];
  const members = [
    ...own.map((it) =>
      withBelowAnchors(index, summarizeMember(it, webhook(it))),
    ),
    // Operations of other tags that name this tag follow the tag's own, with
    // positions that continue its own.
    ...(index.tagged.get(id) ?? []).map((it, i) => ({
      ...summarizeMember(it, webhook(it)),
      order: own.length + i,
    })),
  ];

  if (id === file.root) {
    const rootChildren = index.children.get(id) ?? [];
    const deeperModules = file.items.filter(
      (it) =>
        (it.kind === "module" || it.kind === "namespace") &&
        it.parent !== undefined &&
        it.parent !== file.root,
    );
    return {
      ...emptyView(index, false),
      members,
      root: target,
      index: [...rootChildren, ...deeperModules].map(summarize),
      derived: (index.derived.get(id) ?? []).map(summarize),
      aliases: (index.aliases.get(id) ?? []).map(summarize),
    };
  }

  const ancestors: ItemSummary[] = [];
  for (
    let parent = target.parent ? index.byId.get(target.parent) : undefined;
    parent;
    parent = parent.parent ? index.byId.get(parent.parent) : undefined
  ) {
    ancestors.unshift(summarize(parent));
  }
  const siblings = target.parent
    ? (index.children.get(target.parent) ?? []).map(summarize)
    : [];
  return {
    ...emptyView(index, false),
    item: target,
    members,
    ancestors,
    siblings,
    derived: (index.derived.get(id) ?? []).map(summarize),
    aliases: (index.aliases.get(id) ?? []).map(summarize),
  };
}
