<script setup lang="ts">
import type { DocyardRef } from "../types/docyard-api";
import { apiLinkHref } from "../utils/apiRoute";

// Links an item lists as related: a documented item or an external page.
defineProps<{ links: DocyardRef[] }>();

const context = useApiContext();
</script>

<template>
  <ul class="api-see" aria-label="See also">
    <li v-for="(link, i) in links" :key="i">
      <NuxtLink
        v-if="link.id"
        :to="apiLinkHref(context.mount, link.id)"
        class="api-link"
      >
        <code>{{ link.text }}</code>
      </NuxtLink>
      <a
        v-else-if="link.url"
        :href="link.url"
        target="_blank"
        rel="noopener noreferrer"
        class="api-link"
        >{{ link.text }}</a
      >
      <template v-else>{{ link.text }}</template>
    </li>
  </ul>
</template>

<style scoped>
.api-see {
  margin: 0.5rem 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
.api-see > li {
  margin: 0.25rem 0;
  padding: 0;
  font-size: 0.98rem;
}
.api-see > li::marker {
  content: "";
}
</style>
