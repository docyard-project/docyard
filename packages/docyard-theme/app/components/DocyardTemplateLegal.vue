<script setup lang="ts">
import type { TocLink } from "@nuxt/content";

const props = defineProps<{
  page: unknown;
  title: string;
  lastUpdated?: string;
}>();

const appConfig = useAppConfig();
const showRail = useTocRail();

// Legal documents are heading-heavy; surface the generated TOC in the right
// rail like ordinary docs pages instead of leaving the column empty.
const tocLinks = computed(
  () =>
    (props.page as { body?: { toc?: { links?: TocLink[] } } })?.body?.toc
      ?.links ?? [],
);
</script>

<template>
  <div class="dy-legal">
    <DocsPageHeader :title="title" section="Legal">
      <template v-if="lastUpdated" #meta>
        <p class="legal-updated">Last updated {{ lastUpdated }}</p>
      </template>
    </DocsPageHeader>

    <UPage class="dy-article">
      <div class="dy-column">
        <UPageBody class="docs-prose legal-prose">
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
.legal-updated {
  margin: 0;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.75rem;
  color: var(--ui-text-dimmed);
  text-transform: uppercase;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.legal-prose {
  font-size: 0.95rem;
  line-height: 1.45;
}
</style>
