<script setup lang="ts">
import type { DocyardHeroLink } from "./DocyardHero.global.vue";
import type { TeamMember } from "./DocyardTeamGrid.vue";
import type { Milestone } from "./DocyardTimeline.vue";

export interface Hero {
  eyebrow?: string;
  lead?: string;
  links?: DocyardHeroLink[];
  image?: { src: string; alt?: string; dark?: string };
}

defineProps<{
  page: unknown;
  title: string;
  description?: string;
  hero?: Hero;
  team?: TeamMember[];
  timeline?: Milestone[];
}>();

const showRail = useTocRail();
</script>

<template>
  <div class="dy-about">
    <DocsPageHeader
      :title="title"
      :section="hero?.eyebrow"
      :description="hero?.lead ?? description"
    >
      <template v-if="hero?.links?.length" #links>
        <UButton
          v-for="(link, index) in hero.links"
          :key="index"
          v-bind="link"
        />
      </template>
    </DocsPageHeader>

    <!-- The same grid as an article page, with the rail's place kept
         empty, so the column sits where it does on every other page. -->
    <UPage class="dy-article">
      <div class="dy-column">
        <figure v-if="hero?.image" class="about-image">
          <img
            :src="hero.image.src"
            :alt="hero.image.alt ?? ''"
            :class="{ 'dark:hidden': hero.image.dark }"
          />
          <img
            v-if="hero.image.dark"
            :src="hero.image.dark"
            :alt="hero.image.alt ?? ''"
            class="hidden dark:block"
          />
        </figure>

        <section v-if="team?.length" class="about-section">
          <Eyebrow as="h2" label="Team" class="about-heading" />
          <DocyardTeamGrid :members="team" />
        </section>

        <section v-if="timeline?.length" class="about-section">
          <Eyebrow as="h2" label="History" class="about-heading" />
          <DocyardTimeline :milestones="timeline" />
        </section>

        <UPageBody class="docs-prose about-prose">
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
.about-image {
  margin: 0 0 2.5rem;
}
.about-image img {
  width: 100%;
  height: auto;
  border-radius: var(--ui-radius);
}
.about-section {
  padding-block: clamp(2rem, 4vw, 3rem);
}
/* The page header's margin is the gap above the first section. */
.dy-page-header + .about-section {
  padding-top: 0;
}
.about-section + .about-section {
  border-top: 1px solid var(--ui-border);
}
.about-heading {
  display: block;
  margin-bottom: 1.5rem;
}
/* A rule separates the prose from team or history sections above it; right
 * under the header it would double the header's own rule. */
.about-section + .about-prose {
  border-top: 1px solid var(--ui-border);
}
</style>
