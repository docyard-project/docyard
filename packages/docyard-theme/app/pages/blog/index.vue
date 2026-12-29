<script setup lang="ts">
import type { BlogPostMeta } from "~/components/DocyardBlogCard.vue";
import { newestFirst } from "~/utils/newestFirst";
import { emptyListingHead } from "~/utils/unlisted";

const route = useRoute();
const appConfig = useAppConfig();

const { data: docs, error } = await useAsyncData("blog-index", () =>
  queryCollection("content").where("path", "LIKE", "/blog/%").all(),
);

const allPosts = computed<BlogPostMeta[]>(() =>
  newestFirst(
    (docs.value ?? []).map((d) => {
      const meta = (d as { meta?: Record<string, unknown> }).meta ?? {};
      return {
        path: d.path,
        title: d.title ?? "",
        description: d.description,
        date: meta.date as string | undefined,
        author: meta.author as BlogPostMeta["author"],
        tags: meta.tags as string[] | undefined,
        cover: meta.cover as string | undefined,
      };
    }),
    (post) => post.date,
  ),
);

const activeTag = computed(() => route.query.tag as string | undefined);
const filteredPosts = computed(() =>
  activeTag.value
    ? allPosts.value.filter((p) => p.tags?.includes(activeTag.value!))
    : allPosts.value,
);

const postsPerPage = computed(
  () => appConfig.docyard?.blog?.postsPerPage ?? 10,
);
const currentPage = computed(() => {
  const page = Number(route.query.page);
  return Number.isInteger(page) && page > 0 ? page : 1;
});
const totalPages = computed(() =>
  Math.max(1, Math.ceil(filteredPosts.value.length / postsPerPage.value)),
);
const pagedPosts = computed(() => {
  const start = (currentPage.value - 1) * postsPerPage.value;
  return filteredPosts.value.slice(start, start + postsPerPage.value);
});

useSeoMeta({ title: "Blog" });
useHead(() => emptyListingHead(docs.value));
useHead({
  link: [
    {
      rel: "alternate",
      type: "application/rss+xml",
      title: appConfig.docyard?.blog?.feed?.title || "Blog RSS feed",
      href: blogFeedHref(useRuntimeConfig().app.baseURL),
    },
  ],
});

const showRail = useTocRail();

// The listing has Markdown when it lists a page, as the Markdown server
// decides; it has no front matter of its own.
const { markdownHref, showActions } = usePageMarkdown("/blog", undefined, () =>
  (docs.value ?? []).map((d) => ({ path: d.path, frontmatter: {} })),
);
</script>

<template>
  <!-- dy-standalone: a full page container in top-menu mode; inside the
       docs shell (sidebar mode) it defers to the shell's gutter and top
       spacing so the column lines up with every other page. -->
  <UContainer class="blog-index dy-standalone">
    <DocsPageHeader title="Blog" />

    <!-- The same grid as an article page, with the rail's place kept
         empty, so the column sits where it does on every other page. -->
    <UPage class="dy-article">
      <div class="dy-column">
        <p v-if="activeTag" class="blog-filter">
          Tagged &ldquo;{{ activeTag }}&rdquo; &middot;
          <NuxtLink to="/blog">Clear filter</NuxtLink>
        </p>

        <p v-if="error" class="blog-empty">Couldn't load posts.</p>
        <p v-else-if="!allPosts.length" class="blog-empty">No posts yet.</p>

        <div v-else class="blog-list">
          <DocyardBlogCard
            v-for="post in pagedPosts"
            :key="post.path"
            v-bind="post"
          />
        </div>

        <nav v-if="totalPages > 1" class="blog-pagination">
          <NuxtLink
            v-for="p in totalPages"
            :key="p"
            :to="{ query: { ...route.query, page: p } }"
            class="blog-page-link"
            :class="{ 'blog-page-active': p === currentPage }"
          >
            {{ p }}
          </NuxtLink>
        </nav>

        <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />
      </div>

      <template v-if="showRail" #right>
        <div class="dy-toc dy-toc--empty" aria-hidden="true" />
      </template>
    </UPage>
  </UContainer>
</template>

<style scoped>
/* The header's rule separates the first post, so it starts flush under the
 * header's margin like the first block of every other page type. */
.blog-list > :deep(:first-child) {
  padding-top: 0;
}
.blog-empty {
  font-size: 0.9rem;
  color: var(--ui-text-muted);
}
.blog-filter {
  font-size: 0.85rem;
  color: var(--ui-text-muted);
  margin-bottom: 1.5rem;
}
.blog-pagination {
  display: flex;
  gap: 0.75rem;
  margin-top: 2rem;
}
.blog-page-link {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.85rem;
  color: var(--ui-text-muted);
  text-decoration: none;
}
.blog-page-active {
  color: var(--ui-primary);
  font-weight: 600;
}
</style>
