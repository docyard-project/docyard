import type {
  DocyardItem,
  DocyardKind,
  DocyardSection,
  ItemSummary,
} from "../types/docyard-api";
import { anchorId } from "./apiId";
import { groupId, groupMembers, type MemberGroup } from "./apiMembers";

export type BlockType =
  | "overloads"
  | "typeParams"
  | "params"
  | "returns"
  | "yields"
  | "raises"
  | "request"
  | "responses"
  | "security"
  | "examples"
  | "section"
  | "members"
  | "modules"
  | "derived"
  | "aliases"
  | "see";

/** One headed part of a page body. */
export interface PageBlock {
  type: BlockType;
  /** Id of the block's heading. */
  id: string;
  label: string;
  section?: DocyardSection;
  group?: MemberGroup;
  /** A "see-also" section also lists the item's `see` links. */
  withSee?: boolean;
}

/** A heading of the page, for the "On this page" outline. */
export interface OutlineLink {
  id: string;
  text: string;
  depth: number;
  children?: OutlineLink[];
}

const SECTION_LABELS: Record<DocyardSection["kind"], string> = {
  notes: "Notes",
  warnings: "Warnings",
  "see-also": "See also",
  attributes: "Attributes",
  safety: "Safety",
  errors: "Errors",
  panics: "Panics",
  other: "More",
};

function slug(text: string): string {
  return (
    text
      .toLowerCase()
      .replace(/[^\p{L}\p{N}]+/gu, "-")
      .replace(/^-|-$/g, "") || "section"
  );
}

/** The modules below the first level of the API, for the index page. */
export function nestedModules(index: readonly ItemSummary[]): ItemSummary[] {
  return index.filter(
    (m) => m.slug.length > 1 && (m.kind === "module" || m.kind === "namespace"),
  );
}

/** Heading for the list of items that name this one among their bases. */
export function derivedLabel(kind: DocyardKind | undefined): string {
  return kind === "trait" || kind === "interface"
    ? "Implementors"
    : "Subclasses";
}

export interface BlockInput {
  item: DocyardItem | null;
  /** The item whose description and examples head the index page. */
  root: DocyardItem | null;
  members: readonly ItemSummary[];
  derived: readonly ItemSummary[];
  aliases: readonly ItemSummary[];
  /** Nested modules to list on an index page. */
  modules: readonly ItemSummary[];
}

/**
 * The headed blocks of a page body, in reading order. The page renders from
 * this list and the outline is built from it, so a heading exists exactly
 * when the outline links to it.
 */
export function pageBlocks(input: BlockInput): PageBlock[] {
  const subject = input.item ?? input.root;
  const blocks: PageBlock[] = [];
  const used = new Set<string>();
  const unique = (base: string) => {
    let id = base;
    for (let n = 2; used.has(id); n++) id = `${base}-${n}`;
    used.add(id);
    return id;
  };

  if (subject) {
    // When each overload documents its own parameters and return value, the
    // item's own parameters and return value repeat the first overload, so
    // only the overloads show them.
    const overloadsDocumented =
      (subject.overloads?.length ?? 0) >= 2 &&
      !!subject.overloads?.some(
        (o) => o.params?.some((p) => p.doc) || !!o.returns?.doc,
      );
    if ((subject.overloads?.length ?? 0) >= 2) {
      blocks.push({
        type: "overloads",
        id: unique("overloads"),
        label: "Overloads",
      });
    }
    if (subject.typeParams?.length) {
      blocks.push({
        type: "typeParams",
        id: unique("type-parameters"),
        label: "Type parameters",
      });
    }
    if (subject.params?.length && !overloadsDocumented) {
      blocks.push({
        type: "params",
        id: unique(subject.kind === "component" ? "props" : "parameters"),
        label: subject.kind === "component" ? "Props" : "Parameters",
      });
    }
    if (
      !overloadsDocumented &&
      subject.returns &&
      (subject.returns.type || subject.returns.doc)
    ) {
      blocks.push({ type: "returns", id: unique("returns"), label: "Returns" });
    }
    if (subject.yields && (subject.yields.type || subject.yields.doc)) {
      blocks.push({ type: "yields", id: unique("yields"), label: "Yields" });
    }
    if (subject.raises?.length) {
      blocks.push({ type: "raises", id: unique("raises"), label: "Raises" });
    }
    const http = subject.http;
    if (http?.request) {
      blocks.push({
        type: "request",
        id: unique("request"),
        label: "Request body",
      });
    }
    if (http?.responses?.length) {
      blocks.push({
        type: "responses",
        id: unique("responses"),
        label: "Responses",
      });
    }
    if (http?.security?.length) {
      blocks.push({
        type: "security",
        id: unique("authentication"),
        label: "Authentication",
      });
    }
    if (subject.examples?.length) {
      blocks.push({
        type: "examples",
        id: unique("examples"),
        label: "Examples",
      });
    }
    let seeShown = false;
    for (const section of subject.sections ?? []) {
      const label =
        section.kind === "other" && section.title
          ? section.title
          : SECTION_LABELS[section.kind];
      const id = unique(section.kind === "other" ? slug(label) : section.kind);
      const withSee =
        section.kind === "see-also" && (subject.see?.length ?? 0) > 0;
      seeShown ||= withSee;
      blocks.push({ type: "section", id, label, section, withSee });
    }
    if (!seeShown && subject.see?.length) {
      blocks.push({ type: "see", id: unique("see-also"), label: "See also" });
    }
  }

  for (const group of groupMembers(subject?.kind, input.members)) {
    blocks.push({
      type: "members",
      id: unique(groupId(group.key)),
      label: group.label,
      group,
    });
  }
  if (!input.item && input.modules.length > 0) {
    blocks.push({
      type: "modules",
      id: unique("nested-modules"),
      label: "Nested modules",
    });
  }
  if (input.item && input.derived.length > 0) {
    blocks.push({
      type: "derived",
      id: unique("derived"),
      label: derivedLabel(input.item.kind),
    });
  }
  if (input.item && input.aliases.length > 0) {
    blocks.push({
      type: "aliases",
      id: unique("aliases"),
      label: "Also available as",
    });
  }
  return blocks;
}

/** The outline of a page: every block, with its member cards under it. */
export function pageOutline(blocks: readonly PageBlock[]): OutlineLink[] {
  return blocks.map((b) => {
    const link: OutlineLink = { id: b.id, text: b.label, depth: 2 };
    if (b.group) {
      link.children = b.group.items.map((m) => ({
        id: anchorId(m.id),
        text: m.name,
        depth: 3,
      }));
    }
    return link;
  });
}
