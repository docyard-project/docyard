<script setup lang="ts">
import type { InlineAuthor } from "./DocyardAuthorByline.vue";

// Exported so the /blog listing page imports this one shape instead of
// re-declaring it (blog/index.vue's fetched-and-filtered entries are exactly
// this shape, passed straight through via v-bind).
export interface BlogPostMeta {
  path: string;
  title: string;
  description?: string;
  date?: string;
  author?: string | InlineAuthor;
  tags?: string[];
  cover?: string;
}

defineProps<BlogPostMeta>();
</script>

<template>
  <article class="blog-card">
    <img v-if="cover" :src="cover" :alt="title" class="blog-card-cover" />
    <div class="blog-card-body">
      <h2 class="blog-card-title">
        <!-- Stretched-link pattern: this is the only real <a>, extended over
             the whole card via ::after, so tag links below can stay
             independently clickable without nesting <a> inside <a> (invalid
             HTML, causes SSR hydration mismatches). -->
        <NuxtLink :to="path" class="blog-card-title-link">{{ title }}</NuxtLink>
      </h2>
      <p v-if="description" class="blog-card-excerpt">{{ description }}</p>
      <DocyardAuthorByline :author="author" :date="date" />
      <div v-if="tags?.length" class="blog-card-tags">
        <NuxtLink
          v-for="tag in tags"
          :key="tag"
          :to="{ path: '/blog', query: { tag } }"
          class="blog-tag"
        >
          #{{ tag }}
        </NuxtLink>
      </div>
    </div>
  </article>
</template>

<style scoped>
.blog-card {
  position: relative;
  display: flex;
  gap: 1.5rem;
  border-bottom: 1px solid var(--ui-border);
  padding-block: 1.75rem;
}
.blog-card-cover {
  width: 9rem;
  height: 6rem;
  object-fit: cover;
  border-radius: 2px;
  flex-shrink: 0;
}
.blog-card-title {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.3rem;
}
.blog-card-title-link {
  color: var(--ui-text-highlighted);
  text-decoration: none;
}
.blog-card-title-link::after {
  content: "";
  position: absolute;
  inset: 0;
}
.blog-card-excerpt {
  margin: 0.4rem 0 0.6rem;
  font-size: 0.95rem;
  color: var(--ui-text-muted);
}
.blog-card-tags {
  position: relative;
  display: flex;
  gap: 0.6rem;
  margin-top: 0.6rem;
}
.blog-tag {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.72rem;
  color: var(--ui-primary);
  text-decoration: none;
}
</style>
