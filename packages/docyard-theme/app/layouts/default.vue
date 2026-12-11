<script setup lang="ts">
import DocsLayout from "./docs.vue";

// "sidebar" nav mode hides the header's section menu, so the left nav is the
// only navigation and must be on every page, not just docs pages. Pages
// without an explicit layout (the landing, the blog and papers listings, a
// site's own custom pages) render through the docs layout in that mode.
// Choosing it here rather than via setPageLayout in each page keeps the
// server and client renders on the same layout.
const { sidebarMode: sidebarOnly } = useNavigation();
</script>

<template>
  <DocsLayout v-if="sidebarOnly">
    <slot />
  </DocsLayout>
  <div v-else class="contents">
    <slot />
  </div>
</template>
