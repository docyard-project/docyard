<script setup lang="ts">
import type { PageBottomLink } from "~/composables/usePageToc";

const props = withDefaults(
  defineProps<{
    title: string;
    /** True when the title is a code symbol (an API item), set as code. */
    titleCode?: boolean;
    description?: string;
    section?: string;
    /** "center" centers the block over the column (paper title pages). */
    align?: "start" | "center";
    /** "large" sets a bigger title (paper title pages). */
    size?: "default" | "large";
    /** Links at the end of the inline breadcrumb row
     * (toc.bottom.placement "header"). */
    actions?: PageBottomLink[];
  }>(),
  { align: "start", size: "default", actions: () => [] },
);

const sectionLabel = computed(() => (props.section ?? "").toUpperCase());

// docyard.breadcrumbs "inline" puts the breadcrumb trail where the section
// eyebrow would be. Error pages keep the eyebrow: their path is not a page.
const appConfig = useAppConfig();
const error = useError();
const inlineBreadcrumbs = computed(
  () => appConfig.docyard?.breadcrumbs === "inline" && !error.value,
);
</script>

<template>
  <header class="dh dy-page-header" :data-align="align" :data-size="size">
    <!-- The eyebrow row keeps its height even when empty, so every page
         type's title lands at the same distance from the top. -->
    <div class="dh-eyebrow">
      <DocsBreadcrumbs
        v-if="inlineBreadcrumbs"
        :title="title"
        :actions="actions"
      />
      <Eyebrow v-else-if="sectionLabel" :label="sectionLabel" tone="muted" />
    </div>
    <h1 class="dh-title">
      <code v-if="titleCode">{{ title }}</code>
      <template v-else>{{ title }}</template>
    </h1>
    <p v-if="description" class="dh-description">
      {{ description }}
    </p>
    <div v-if="$slots.meta" class="dh-meta">
      <slot name="meta" />
    </div>
    <div v-if="$slots.links" class="dh-links">
      <slot name="links" />
    </div>
  </header>
</template>

<style scoped>
.dh {
  display: flex;
  flex-direction: column;
  padding-bottom: 2.25rem;
  /* Every page type's first content block starts flush, so this margin is
   * the single gap between the header rule and the content below it. */
  margin-bottom: var(--dy-header-gap);
  border-bottom: 1px solid var(--ui-border);
}

.dh-eyebrow {
  display: flex;
  min-height: calc(0.68rem * 1.2);
}

.dh-title {
  margin-top: 0.65rem;
  max-width: var(--dy-column-max);
  font-family: var(--font-display);
  font-weight: 700;
  font-size: var(--dy-page-title-size);
  letter-spacing: normal;
  line-height: 1.08;
  color: var(--ui-text-highlighted);
  text-wrap: balance;
  font-variation-settings: var(--fvs-display);
}

/* A code symbol keeps the monospace face at a size that sits level with the
 * display face; it carries no chip, which a heading does not need. */
.dh-title code {
  padding: 0;
  border: 0;
  background: none;
  font-size: 0.88em;
  font-weight: inherit;
  letter-spacing: normal;
  overflow-wrap: anywhere;
}

.dh[data-size="large"] .dh-title {
  font-size: var(--dy-paper-title-size);
  line-height: 1.02;
}

.dh-description {
  margin-top: 1.1rem;
  font-family: var(--font-sans);
  font-size: 1.06rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
  max-width: var(--dy-measure);
  text-wrap: pretty;
  font-variation-settings: var(--fvs-body);
}

.dh-meta {
  margin-top: 1rem;
}

.dh-links {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 1.5rem;
}

.dh[data-align="center"] {
  align-items: center;
  text-align: center;
}
.dh[data-align="center"] .dh-eyebrow,
.dh[data-align="center"] .dh-links {
  justify-content: center;
}
</style>
