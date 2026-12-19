<script setup lang="ts">
import type { Contact } from "./DocyardContactCard.vue";

defineProps<{
  page: unknown;
  title: string;
  contact?: Contact;
}>();

const showRail = useTocRail();
</script>

<template>
  <div class="dy-contact">
    <DocsPageHeader :title="title" />

    <!-- The same grid as an article page, with the rail's place kept
         empty, so the column sits where it does on every other page. -->
    <UPage class="dy-article">
      <div class="dy-column">
        <DocyardContactCard v-if="contact" :contact="contact" />
        <UPageBody class="docs-prose">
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
/* The card's own bottom padding already separates it from the prose. */
.contact-card + .docs-prose {
  margin-top: 0;
}
</style>
