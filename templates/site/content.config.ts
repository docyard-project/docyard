import { defineCollection, defineContentConfig } from "@nuxt/content";

// The content directory is the project's own; DOCYARD_CONTENT_DIR is its
// absolute path. Build output or static files kept inside it are not pages.
const exclude: string[] = JSON.parse(
  process.env.DOCYARD_CONTENT_EXCLUDE || "[]",
);
const sources: Array<{
  include: string;
  exclude?: string[];
  cwd?: string;
  prefix?: string;
}> = [
  {
    include: "**/*.{md,qmd,ipynb,mdoc,markdoc}",
    exclude,
    cwd: process.env.DOCYARD_CONTENT_DIR || undefined,
  },
];

// Pages the command generates, such as the license page and the cookie
// policy, are a source of their own, so they are never written to the project.
if (process.env.DOCYARD_GENERATED_DIR) {
  sources.push({
    include: "**/*.{md,qmd,ipynb,mdoc,markdoc}",
    cwd: process.env.DOCYARD_GENERATED_DIR,
  });
}

// Multi-version mode: DOCYARD_VERSIONS is a JSON array of
// { slug, tag, contentDir } entries set from [versions] in docyard.toml. Each version's content is registered as a
// source with a path prefix so versioned pages resolve as /<slug>/... in the
// same "content" collection.
if (process.env.DOCYARD_VERSIONS) {
  try {
    const versions: Array<{ slug: string; tag: string; contentDir?: string }> =
      JSON.parse(process.env.DOCYARD_VERSIONS);
    for (const v of versions) {
      if (v.contentDir) {
        sources.push({
          include: "**/*.{md,qmd,ipynb,mdoc,markdoc}",
          cwd: v.contentDir,
          prefix: v.slug,
        });
      }
    }
  } catch {
    // Malformed JSON — fall back to single-version mode silently.
  }
}

export default defineContentConfig({
  collections: {
    content: defineCollection({
      type: "page",
      source: sources,
    }),
  },
});
