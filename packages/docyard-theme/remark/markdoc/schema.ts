// packages/docyard-theme/remark/markdoc/schema.ts
import type { MarkdocTagSchema } from "./types";

/**
 * Docyard built-in Markdoc tag definitions. Each tag maps to a global Vue
 * component (DocyardCallout, DocyardFigure, etc.) and serializes to MDC block
 * syntax via the serializer.
 */
export const DOCYARD_TAGS: Record<string, MarkdocTagSchema> = {
  callout: {
    render: "DocyardCallout",
    children: ["paragraph", "tag", "list", "fence"],
    attributes: {
      type: {
        type: String,
        default: "note",
        matches: ["note", "tip", "warning", "caution", "important"],
      },
      title: { type: String },
      collapse: { type: String },
    },
  },
  figure: {
    render: "DocyardFigure",
    selfClosing: true,
    attributes: {
      src: { type: String, required: true },
      alt: { type: String },
      caption: { type: String },
      // Matches DocyardFigure.vue's `id` prop — the crossref index
      // (crossrefIndex.ts) looks up floats by an `id` matching `fig-*`/`tbl-*`/
      // `eq-*`, not by a differently-named attribute.
      id: { type: String },
    },
  },
  table: {
    render: "DocyardTable",
    // No children constraint: the body is a Markdown pipe table, which Markdoc
    // parses as a `table` node. Restricting to `["tag"]` would cause a validator
    // warning on every table because `table` is not in the allowed set.
    attributes: {
      caption: { type: String },
      id: { type: String },
    },
  },
  steps: {
    render: "DocyardSteps",
    children: ["tag"],
    attributes: {},
  },
  step: {
    render: "DocyardStep",
    children: ["paragraph", "tag", "list", "fence"],
    attributes: {
      title: { type: String },
    },
  },
  equation: {
    render: "DocyardEquation",
    selfClosing: true,
    attributes: {
      src: { type: String, required: true },
      id: { type: String },
    },
  },
};
