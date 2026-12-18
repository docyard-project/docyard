<script setup lang="ts">
import { latestSitePath } from "../utils/apiFile";

const { isLatest, currentSlug } = useVersion();
const route = useRoute();
const { manifest } = useApiManifest();
// The same page on the current site; an API page leads to its API's index
// there (see latestSitePath). The page's Markdown links to the same place.
const latestPath = computed(() =>
  currentSlug.value
    ? latestSitePath(route.path, currentSlug.value, manifest)
    : route.path,
);
</script>

<template>
  <div
    v-if="!isLatest && currentSlug"
    class="flex items-center gap-2 border-b border-amber-300 bg-amber-50 px-4 py-2 text-sm text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
    role="alert"
  >
    <UIcon
      name="i-lucide-archive"
      class="shrink-0 text-amber-600 dark:text-amber-400"
    />
    <span>
      You are viewing archived docs for <strong>{{ currentSlug }}</strong
      >.
      <NuxtLink
        :to="{ path: latestPath, query: $route.query, hash: $route.hash }"
        class="font-medium underline underline-offset-2"
        >View latest →</NuxtLink
      >
    </span>
  </div>
</template>
