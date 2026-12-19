<script setup lang="ts">
import type { ItemSummary } from "../types/docyard-api";
import { idNames } from "../utils/apiId";
import { kindLabel, qualifiedName } from "../utils/apiLabels";
import { apiSlugLinkHref } from "../utils/apiRoute";

// A plain list of items with their one-line summaries: subclasses and
// implementors, other paths to an item, and nested modules.
const props = defineProps<{
  items: ItemSummary[];
  label: string;
  /** Show the item's path below the root instead of its name. */
  qualified?: boolean;
}>();

const context = useApiContext();
// The item's own name ends the path; its ancestors come from the id.
function nameOf(m: ItemSummary): string {
  return props.qualified
    ? qualifiedName(context.value, [...idNames(m.id).slice(1, -1), m.name])
    : m.name;
}
</script>

<template>
  <ul class="api-links" :aria-label="label">
    <li v-for="m in items" :key="m.id">
      <NuxtLink
        :to="apiSlugLinkHref(context.mount, m.slug)"
        class="api-links-name"
      >
        {{ nameOf(m) }}
      </NuxtLink>
      <ApiBadge :label="kindLabel(m.kind, m.subkind, m.webhook)" tone="muted" />
      <ApiBadge v-if="m.deprecated" label="deprecated" tone="warning" />
      <span v-if="m.summary" class="api-links-summary">
        <ApiMarkdown :text="m.summary" inline />
      </span>
    </li>
  </ul>
</template>

<style scoped>
.api-links {
  margin: 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
.api-links > li {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.2rem 0.6rem;
  margin: 0;
  padding: 0.5rem 0;
  border-bottom: 1px solid var(--ui-border-muted, var(--ui-border));
  font-size: 0.95rem;
  line-height: 1.45;
}
.api-links > li::marker {
  content: "";
}
.api-links-name {
  font-family: var(--font-mono);
  font-size: 0.92rem;
  color: var(--ui-primary);
  overflow-wrap: anywhere;
}
.api-links-name:hover {
  text-decoration: underline;
}
.api-links-summary {
  flex-basis: 100%;
  color: var(--ui-text-muted);
  min-width: 0;
}
</style>
