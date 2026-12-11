import { defineCollection, defineContentConfig } from "@nuxt/content";
import { resolve } from "node:path";

// Multi-version demo: a second source registers content-v1/ under the "v1"
// path prefix, in the same collection as the default (latest) source. This
// mirrors the pattern in templates/site/content.config.ts, but the version
// list here is a fixed local demo rather than DOCYARD_VERSIONS-driven, since
// nuxt.config.ts (which sets DOCYARD_VERSIONS for the app-config side) needs
// the exact same slug/tag/contentDir values.
export const demoVersions = [
  {
    slug: "v1",
    tag: "v1.0.0",
    contentDir: resolve(__dirname, "content-v1"),
  },
];

export default defineContentConfig({
  collections: {
    content: defineCollection({
      type: "page",
      source: [
        { include: "**/*.{md,qmd,ipynb,mdoc,markdoc}" },
        // Pages the command generates (the license page and the cookie policy).
        ...(process.env.DOCYARD_GENERATED_DIR
          ? [
              {
                include: "**/*.{md,qmd,ipynb,mdoc,markdoc}",
                cwd: process.env.DOCYARD_GENERATED_DIR,
              },
            ]
          : []),
        ...demoVersions.map((v) => ({
          include: "**/*.{md,qmd,ipynb,mdoc,markdoc}",
          cwd: v.contentDir,
          prefix: v.slug,
        })),
      ],
    }),
  },
});
