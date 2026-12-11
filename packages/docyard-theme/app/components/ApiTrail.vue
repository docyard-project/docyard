<script setup lang="ts">
import type { ItemSummary } from "../types/docyard-api";
import { apiSlugHref } from "../utils/apiRoute";

// Where the item sits: its ancestors from the API's root down, each a link.
// The last entry is the item's own name. Below 600px only the nearest
// ancestors show, so the trail never wraps over several lines.
const props = defineProps<{
  ancestors: ItemSummary[];
  /** Name of the current item; absent on the index. */
  current?: string;
  /** Name shown for the API's root. */
  rootLabel: string;
}>();

const context = useApiContext();
const entries = computed(() =>
  props.ancestors.map((a, i) => ({
    key: a.id,
    label: i === 0 ? props.rootLabel : a.name,
    to: apiSlugHref(context.value.mount, a.slug),
  })),
);
</script>

<template>
  <nav
    v-if="entries.length > 0"
    class="api-trail"
    aria-label="Location in the API"
  >
    <ol>
      <li
        v-for="(entry, i) in entries"
        :key="entry.key"
        :data-far="i < entries.length - 1 - (current ? 0 : 1) || undefined"
      >
        <NuxtLink :to="entry.to">{{ entry.label }}</NuxtLink>
      </li>
      <li v-if="current" aria-current="page" class="api-trail-current">
        {{ current }}
      </li>
    </ol>
  </nav>
</template>

<style scoped>
.api-trail {
  margin-bottom: 0.5rem;
  font-family: var(--font-mono);
  font-size: 0.8rem;
  color: var(--ui-text-muted);
}
.api-trail ol {
  display: flex;
  flex-wrap: wrap;
  gap: 0.15rem 0.4rem;
  margin: 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
.api-trail li {
  display: inline-flex;
  margin: 0;
  padding: 0;
  font-size: inherit;
  font-family: inherit;
  overflow-wrap: anywhere;
}
.api-trail li::marker {
  content: "";
}
.api-trail li + li::before {
  content: "/";
  margin-inline-end: 0.4rem;
  color: var(--ui-text-dimmed);
}
.api-trail a {
  color: inherit;
  text-decoration: none;
}
.api-trail a:hover {
  color: var(--ui-primary);
  text-decoration: underline;
}
.api-trail-current {
  color: var(--ui-text);
}

/* Narrow screens keep the nearest two ancestors and the item. */
@media (max-width: 599.98px) {
  .api-trail li[data-far] {
    display: none;
  }
  .api-trail:has(li[data-far]) ol::before {
    content: "…";
    color: var(--ui-text-dimmed);
  }
}
</style>
