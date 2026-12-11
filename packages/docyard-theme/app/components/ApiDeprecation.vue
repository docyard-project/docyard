<script setup lang="ts">
import type { DocyardDeprecation } from "../types/docyard-api";

// The notice on a deprecated item: since when, why, and what to use instead.
const props = defineProps<{
  deprecation: DocyardDeprecation;
}>();

// A message that already links the replacement does not need the pointer.
const showReplacement = computed(() => {
  const { replacement, message } = props.deprecation;
  return !!replacement && !message?.includes(`docyard:${replacement}`);
});
</script>

<template>
  <aside class="api-deprecation" role="note" aria-label="Deprecation notice">
    <p class="api-deprecation-title">
      Deprecated<template v-if="deprecation.since">
        since {{ deprecation.since }}</template
      >
    </p>
    <ApiMarkdown v-if="deprecation.message" :text="deprecation.message" />
    <p v-if="showReplacement" class="api-deprecation-use">
      Use <ApiItemLink :id="deprecation.replacement!" /> instead.
    </p>
  </aside>
</template>

<style scoped>
.api-deprecation {
  margin-block: 1.25rem;
  padding: 0.8rem 1.1rem;
  border: 1px solid color-mix(in oklab, var(--ui-warning) 50%, transparent);
  border-left-width: 4px;
  border-radius: var(--ui-radius, 0.375rem);
  background: color-mix(in oklab, var(--ui-warning) 9%, var(--ui-bg));
  max-width: min(100%, var(--dy-prose-measure, 36rem));
}
.api-deprecation-title {
  margin: 0 0 0.25rem;
  font-weight: 700;
  color: var(--ui-text-highlighted);
}
.api-deprecation p {
  margin-block: 0.4rem 0;
}
.api-deprecation-use {
  margin: 0.4rem 0 0;
}
</style>
