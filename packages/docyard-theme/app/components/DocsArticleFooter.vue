<script setup lang="ts">
import type { PageBottomLink } from "~/composables/usePageToc";

// Edit link and extra links after the article body, for
// toc.bottom.placement "article".
defineProps<{ links: PageBottomLink[] }>();
</script>

<template>
  <div v-if="links.length" class="dy-article-footer">
    <ULink
      v-for="(link, index) in links"
      :key="index"
      :to="link.to"
      :target="link.target"
      class="dy-article-footer-link"
    >
      <UIcon v-if="link.icon" :name="link.icon" aria-hidden="true" />
      <span>{{ link.label }}</span>
    </ULink>
  </div>
</template>
