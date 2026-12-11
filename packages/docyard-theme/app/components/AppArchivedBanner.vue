<script setup lang="ts">
import { siteSwitchPath } from "../utils/apiFile";

const { isLatest, currentSlug, basePath } = useVersion();
const route = useRoute();
const { manifest } = useApiManifest();
// An API page leads to its API's index on the current site (see
// siteSwitchPath).
const latestPath = computed(
  () => siteSwitchPath(route.path, null, manifest) ?? basePath.value,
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
