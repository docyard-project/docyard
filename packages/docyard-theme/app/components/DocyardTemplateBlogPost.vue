<script setup lang="ts">
import type { TocLink } from "@nuxt/content";
import type { InlineAuthor } from "./DocyardAuthorByline.vue";

const props = defineProps<{
  page: unknown;
  title: string;
  date?: string;
  author?: string | InlineAuthor;
  tags?: string[];
}>();

const appConfig = useAppConfig();
const showRail = useTocRail();

// The route passes the raw content record; pull the generated TOC out of it
// so posts with sections get the same right rail as ordinary docs pages.
const tocLinks = computed(
  () =>
    (props.page as { body?: { toc?: { links?: TocLink[] } } })?.body?.toc
      ?.links ?? [],
);
</script>

<template>
  <div class="dy-blog-post">
    <DocsPageHeader :title="title" section="Blog">
      <template #meta>
        <DocyardAuthorByline :author="author" :date="date" />
        <div v-if="tags?.length" class="blog-post-tags">
          <NuxtLink
            v-for="tag in tags"
            :key="tag"
            :to="{ path: '/blog', query: { tag } }"
            class="blog-tag"
          >
            #{{ tag }}
          </NuxtLink>
        </div>
      </template>
    </DocsPageHeader>

    <UPage class="dy-article">
      <div class="dy-column">
        <UPageBody class="docs-prose">
          <Suspense>
            <ContentRenderer v-if="page" :value="page" />
          </Suspense>
        </UPageBody>
        <!-- The page's page actions. -->
        <slot name="actions" />
      </div>

      <template v-if="showRail" #right>
        <DocsToc
          v-if="tocLinks.length"
          class="dy-toc"
          aria-label="On this page"
          highlight
          :title="appConfig.toc?.title"
          :links="tocLinks"
        />
        <!-- No headings: the rail's place stays empty, so the column sits
             where it does on every other page. -->
        <div v-else class="dy-toc dy-toc--empty" aria-hidden="true" />
      </template>
    </UPage>
  </div>
</template>

<style scoped>
.blog-post-tags {
  display: flex;
  gap: 0.6rem;
  margin-top: 0.75rem;
}
.blog-tag {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.72rem;
  color: var(--ui-primary);
  text-decoration: none;
}
</style>
