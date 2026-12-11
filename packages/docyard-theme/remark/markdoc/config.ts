// packages/docyard-theme/remark/markdoc/config.ts
import type { MarkdocUserConfig } from "./types";
import { DOCYARD_TAGS } from "./schema";
import { DOCYARD_FUNCTIONS } from "./functions";

export type { MarkdocUserConfig };

/**
 * Merge a user-supplied MarkdocUserConfig over the Docyard built-in schema.
 * User entries win on name conflicts. Returns a merged config object suitable
 * for passing to Markdoc.transform.
 */
export function mergeMarkdocConfig(
  user: Partial<MarkdocUserConfig>,
): MarkdocUserConfig {
  return {
    tags: { ...DOCYARD_TAGS, ...(user.tags ?? {}) },
    nodes: { ...(user.nodes ?? {}) },
    functions: { ...DOCYARD_FUNCTIONS, ...(user.functions ?? {}) },
    variables: { ...(user.variables ?? {}) },
  };
}
