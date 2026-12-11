/** A minimal view of the `file` object passed to `content:file:beforeParse`. */
export interface QmdFileLike {
  id?: string;
  extension?: string;
}

/**
 * Rewrite a `.qmd` file descriptor so Nuxt Content treats it as Markdown.
 *
 * Nuxt Content's collection DB constrains the stored `extension` to an enum
 * (`md|yaml|yml|json|csv|xml`), so a `.qmd` file is silently dropped unless we
 * normalize it to `.md` before parsing. Mutates `file` in place.
 */
export function normalizeQmdFile(file: QmdFileLike): void {
  if (file.id?.endsWith(".qmd")) {
    file.id = file.id.replace(/\.qmd$/, ".md");
    file.extension = ".md";
  }
}

/** Parsed-content shape relevant to frontmatter stripping. */
export interface ParsedContentLike {
  meta?: Record<string, unknown>;
  [key: string]: unknown;
}

const QUARTO_ONLY_KEYS = ["format", "execute"] as const;

/**
 * Drop Quarto-only frontmatter keys (`format`, `execute`) from parsed content,
 * whether they sit at the top level or under `meta`. Mutates in place.
 */
export function stripQuartoMeta(content: ParsedContentLike): void {
  for (const key of QUARTO_ONLY_KEYS) {
    // Nuxt Content routes unknown frontmatter into `meta`, so the `meta` delete
    // is the load-bearing one; the top-level delete is harmless defense in case
    // a key was promoted to a declared collection field.
    Reflect.deleteProperty(content, key);
    if (content.meta) Reflect.deleteProperty(content.meta, key);
  }
}
