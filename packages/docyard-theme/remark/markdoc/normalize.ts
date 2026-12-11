// packages/docyard-theme/remark/markdoc/normalize.ts

export interface MarkdocFileLike {
  id?: string;
  extension?: string;
}

/** Returns true for paths ending in .markdoc, .mdoc, or .markdoc.md. */
export function isMarkdocFile(path: string | undefined): boolean {
  if (!path) return false;
  return (
    path.endsWith(".markdoc") ||
    path.endsWith(".mdoc") ||
    path.endsWith(".markdoc.md")
  );
}

/**
 * Rewrite a Markdoc file descriptor so Nuxt Content treats it as Markdown.
 * Nuxt Content's extension enum only allows `md`, so any other extension is
 * silently dropped unless normalized. Mutates file in place.
 */
export function normalizeMarkdocFile(file: MarkdocFileLike): void {
  if (!file.id) return;
  if (file.id.endsWith(".markdoc")) {
    file.id = file.id.replace(/\.markdoc$/, ".md");
    file.extension = ".md";
  } else if (file.id.endsWith(".mdoc")) {
    file.id = file.id.replace(/\.mdoc$/, ".md");
    file.extension = ".md";
  } else if (file.id.endsWith(".markdoc.md")) {
    file.id = file.id.replace(/\.markdoc\.md$/, ".md");
    file.extension = ".md";
  }
}
