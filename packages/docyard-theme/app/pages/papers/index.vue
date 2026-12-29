<script setup lang="ts">
import type { Paper } from "~/components/DocyardTemplatePaper.vue";
import { newestFirst } from "~/utils/newestFirst";
import { emptyListingHead } from "~/utils/unlisted";

interface PaperEntry {
  path: string;
  title: string;
  // Narrows the canonical Paper shape rather than re-declaring a subset of
  // its fields independently, so this listing can't silently drift from
  // what DocyardTemplatePaper actually renders.
  paper?: Pick<Paper, "title" | "authors" | "venue" | "date" | "teaser">;
}

const { data: docs, error } = await useAsyncData("papers-index", () =>
  queryCollection("content").where("path", "LIKE", "/papers/%").all(),
);

const papers = computed<PaperEntry[]>(() =>
  newestFirst(
    (docs.value ?? []).map((d) => {
      const meta = (d as { meta?: Record<string, unknown> }).meta ?? {};
      return {
        path: d.path,
        title: d.title ?? "",
        paper: meta.paper as PaperEntry["paper"],
      };
    }),
    (entry) => entry.paper?.date,
  ),
);

useSeoMeta({ title: "Papers" });
useHead(() => emptyListingHead(docs.value));

const showRail = useTocRail();

// The listing has Markdown when it lists a page, as the Markdown server
// decides; it has no front matter of its own.
const { markdownHref, showActions } = usePageMarkdown(
  "/papers",
  undefined,
  () => (docs.value ?? []).map((d) => ({ path: d.path, frontmatter: {} })),
);
</script>

<template>
  <!-- See blog/index.vue for the dy-standalone wrapper. -->
  <UContainer class="papers-index dy-standalone">
    <DocsPageHeader title="Papers" />

    <!-- The same grid as an article page, with the rail's place kept
         empty, so the column sits where it does on every other page. -->
    <UPage class="dy-article">
      <div class="dy-column">
        <p v-if="error" class="papers-empty">Couldn't load papers.</p>
        <p v-else-if="!papers.length" class="papers-empty">No papers yet.</p>
        <ul v-else class="papers-list">
          <li v-for="entry in papers" :key="entry.path" class="papers-item">
            <NuxtLink :to="entry.path" class="papers-link">
              <img
                v-if="entry.paper?.teaser"
                :src="entry.paper.teaser"
                :alt="entry.paper?.title ?? entry.title"
                class="papers-teaser"
              />
              <div class="papers-info">
                <p class="papers-item-title">
                  {{ entry.paper?.title ?? entry.title }}
                </p>
                <p v-if="entry.paper?.authors?.length" class="papers-authors">
                  {{ entry.paper.authors.map((a) => a.name).join(", ") }}
                </p>
                <p
                  v-if="entry.paper?.venue || entry.paper?.date"
                  class="papers-meta"
                >
                  {{
                    [entry.paper?.venue, entry.paper?.date]
                      .filter(Boolean)
                      .join(" · ")
                  }}
                </p>
              </div>
            </NuxtLink>
          </li>
        </ul>

        <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />
      </div>

      <template v-if="showRail" #right>
        <div class="dy-toc dy-toc--empty" aria-hidden="true" />
      </template>
    </UPage>
  </UContainer>
</template>

<style scoped>
.papers-empty {
  font-size: 0.9rem;
  color: var(--ui-text-muted);
}
.papers-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.papers-link {
  display: flex;
  gap: 1.25rem;
  text-decoration: none;
  color: inherit;
  border-bottom: 1px solid var(--ui-border);
  padding-bottom: 1.5rem;
}
.papers-teaser {
  width: 8rem;
  height: 5rem;
  object-fit: cover;
  border-radius: 2px;
  flex-shrink: 0;
}
.papers-item-title {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.15rem;
  color: var(--ui-text-highlighted);
}
.papers-authors {
  margin: 0.3rem 0 0;
  font-size: 0.9rem;
  color: var(--ui-text-muted);
}
.papers-meta {
  margin: 0.2rem 0 0;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.7rem;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-dimmed);
}
</style>
