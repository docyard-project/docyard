<script setup lang="ts">
import type { DocyardHeroLink } from "./DocyardHero.global.vue";
import type { PaperAuthor } from "./DocyardPaperAuthors.vue";
import type { Citation } from "./DocyardCiteUs.vue";

export interface Paper {
  title: string;
  authors?: PaperAuthor[];
  venue?: string;
  date?: string;
  teaser?: string;
  abstract?: string;
  links?: DocyardHeroLink[];
  citation?: Citation;
}

const props = defineProps<{ page: unknown; paper: Paper }>();

const eyebrow = computed(() =>
  [props.paper.venue, props.paper.date].filter(Boolean).join(" · "),
);

const showRail = useTocRail();
</script>

<template>
  <div class="dy-paper">
    <!-- Centered title block, starting at the same top offset as every
         other page's header. -->
    <DocsPageHeader
      :title="paper.title"
      :section="eyebrow"
      align="center"
      size="large"
    >
      <template v-if="paper.authors?.length" #meta>
        <DocyardPaperAuthors :authors="paper.authors" />
      </template>
      <template v-if="paper.links?.length" #links>
        <UButton
          v-for="(link, index) in paper.links"
          :key="index"
          v-bind="{
            color: index === 0 ? 'primary' : 'neutral',
            variant: index === 0 ? 'solid' : 'outline',
            ...link,
          }"
        />
      </template>
    </DocsPageHeader>

    <!-- The same grid as an article page, with the rail's place kept
         empty, so the column sits where it does on every other page. -->
    <UPage class="dy-article">
      <div class="dy-column">
        <figure v-if="paper.teaser" class="paper-teaser">
          <img :src="paper.teaser" :alt="paper.title" />
        </figure>

        <section v-if="paper.abstract" class="paper-abstract">
          <h2 class="paper-abstract-title">Abstract</h2>
          <p>{{ paper.abstract }}</p>
        </section>

        <DocyardCiteUs v-if="paper.citation" :citation="paper.citation" />

        <UPageBody class="docs-prose paper-prose">
          <Suspense>
            <ContentRenderer v-if="page" :value="page" />
          </Suspense>
        </UPageBody>
        <!-- The page's page actions. -->
        <slot name="actions" />
      </div>

      <template v-if="showRail" #right>
        <div class="dy-toc dy-toc--empty" aria-hidden="true" />
      </template>
    </UPage>
  </div>
</template>

<style scoped>
.paper-teaser {
  margin: 0 0 2.5rem;
}
.paper-teaser img {
  width: 100%;
  height: auto;
  border-radius: var(--ui-radius);
}
.dy-paper :deep(.paper-authors) {
  justify-content: center;
}
/* The abstract starts right under the header rule (the header's margin is
 * the gap) with a section-scale heading, below the title in importance.
 * The citation block's top rule is the one separator after it. */
.paper-abstract {
  padding-bottom: clamp(2rem, 4vw, 3rem);
}
.paper-abstract-title {
  margin: 0 0 0.75rem;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.35rem;
  line-height: 1.2;
  color: var(--ui-text-highlighted);
}
.paper-abstract p {
  margin: 0;
  max-width: var(--dy-measure);
  line-height: 1.45;
  color: var(--ui-text);
}
</style>
