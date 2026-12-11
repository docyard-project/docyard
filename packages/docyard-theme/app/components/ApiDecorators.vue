<script setup lang="ts">
import type { DocyardDecorator } from "../types/docyard-api";

// Decorators and attributes written above a declaration, as the source
// writes them.
defineProps<{ decorators: DocyardDecorator[] }>();
</script>

<template>
  <ul class="api-decorators" aria-label="Decorators and attributes">
    <li v-for="(d, i) in decorators" :key="i">
      <code>{{ d.text }}</code>
    </li>
  </ul>
</template>

<style scoped>
.api-decorators {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin: 0.5rem 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
.api-decorators > li {
  margin: 0;
  padding: 0;
  font-size: inherit;
}
.api-decorators > li::marker {
  content: "";
}
.api-decorators code {
  font-family: var(--font-mono);
  font-size: 0.8rem;
  color: var(--ui-text-muted);
  overflow-wrap: anywhere;
}
</style>
