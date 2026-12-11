// packages/docyard-theme/remark/markdoc/types.ts

/** Shape of a Markdoc Tag node in the renderable tree (after Markdoc.transform). */
export interface MarkdocTag {
  $$mdtype: "Tag";
  name: string;
  attributes: Record<string, unknown>;
  children: MarkdocRenderableTreeNode[];
}

/**
 * The union type returned by Markdoc.transform (v0.5.x).
 *
 * Markdoc's actual type is `Tag | Scalar` where `Scalar` is
 * `null | boolean | number | string | Scalar[] | { [key: string]: Scalar }`.
 * We expose the subset relevant to our serializer; the wildcard covers
 * booleans, numbers, plain objects, and undefined that can appear when
 * variables resolve to those values (e.g. `{% $draft %}` with `draft: false`).
 */
export type MarkdocRenderableTreeNode =
  | string
  | number
  | boolean
  | null
  | undefined
  | MarkdocTag
  | MarkdocRenderableTreeNode[];

/** Schema for a single Markdoc tag definition. */
export interface MarkdocTagSchema {
  render?: string;
  selfClosing?: boolean;
  children?: string[];
  attributes?: Record<
    string,
    {
      type?: unknown;
      required?: boolean;
      default?: unknown;
      matches?: unknown[];
    }
  >;
}

/** Schema for a Markdoc custom function. */
export interface MarkdocFunctionSchema {
  parameters?: Record<string, { type?: unknown }>;
  transform: (
    params: Record<string, unknown>,
    config: MarkdocUserConfig,
  ) => unknown;
}

/**
 * The shape of the user-facing markdoc.config.ts export and the Docyard
 * default schema — both use this type. Mirrors the subset of Markdoc's
 * Config we expose.
 */
export interface MarkdocUserConfig {
  tags?: Record<string, MarkdocTagSchema>;
  nodes?: Record<string, MarkdocTagSchema>;
  functions?: Record<string, MarkdocFunctionSchema>;
  variables?: Record<string, unknown>;
}
