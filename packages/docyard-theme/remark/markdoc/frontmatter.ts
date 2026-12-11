// packages/docyard-theme/remark/markdoc/frontmatter.ts

export interface FrontmatterResult {
  /** File body with the YAML block removed. */
  body: string;
  /** The original YAML block verbatim (including --- delimiters), or "". */
  raw: string;
  /** Parsed top-level scalar values. */
  frontmatter: Record<string, unknown>;
}

/**
 * Extract and parse YAML frontmatter from a Markdoc source string.
 *
 * Parses only top-level (non-indented) key: value lines with scalar values
 * (string, number, boolean). Nested YAML, arrays, and multi-line values are
 * left in `raw` for @nuxt/content's full YAML parser to handle after
 * serialization; they are not injected as Markdoc variables.
 */
export function extractFrontmatter(source: string): FrontmatterResult {
  if (!source.startsWith("---")) {
    return { body: source, raw: "", frontmatter: {} };
  }
  // Find closing --- on its own line (must follow a newline after offset 3).
  const closeIdx = source.indexOf("\n---", 3);
  if (closeIdx === -1) {
    return { body: source, raw: "", frontmatter: {} };
  }
  // raw includes opening ---, the YAML block, and the closing ---
  const raw = source.slice(0, closeIdx + 4);
  const yamlBlock = source.slice(3, closeIdx).trim();
  // Body starts after the closing --- and any immediately following newline.
  const body = source.slice(closeIdx + 4).replace(/^\n/, "");

  const frontmatter: Record<string, unknown> = {};
  for (const line of yamlBlock.split("\n")) {
    // Skip indented lines (nested YAML) and comments.
    if (/^\s/.test(line) || line.trimStart().startsWith("#")) continue;
    const colonIdx = line.indexOf(":");
    if (colonIdx <= 0) continue;
    const key = line.slice(0, colonIdx).trim();
    const rawVal = line.slice(colonIdx + 1).trim();
    if (!key) continue;
    frontmatter[key] = parseScalar(rawVal);
  }

  return { body, raw, frontmatter };
}

function parseScalar(raw: string): unknown {
  if (raw === "true") return true;
  if (raw === "false") return false;
  if (raw !== "" && !isNaN(Number(raw))) return Number(raw);
  // Strip surrounding quotes (single or double).
  return raw.replace(/^(["'])(.*)\1$/, "$2");
}
