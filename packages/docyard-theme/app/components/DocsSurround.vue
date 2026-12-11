<script setup lang="ts">
import type { ContentSurroundLink } from "@nuxt/ui";

// Compact previous/next links at the bottom of a docs page: one row per
// card with a small "Previous"/"Next" label over the page title and the
// arrow beside them. Two columns from the small breakpoint up, stacked on
// phones. A missing side leaves its column empty so "Next" stays on the
// right. Renders nothing when neither side exists.
const props = defineProps<{
  surround?: (ContentSurroundLink | null | undefined)[];
}>();

const prev = computed(() => props.surround?.[0] ?? null);
const next = computed(() => props.surround?.[1] ?? null);
</script>

<template>
  <nav
    v-if="prev || next"
    class="dy-surround"
    aria-label="Previous and next pages"
  >
    <NuxtLink
      v-if="prev"
      :to="prev.path"
      class="dy-surround-link dy-surround-link--prev"
    >
      <UIcon
        name="i-lucide-arrow-left"
        class="dy-surround-arrow"
        aria-hidden="true"
      />
      <span class="dy-surround-text">
        <span class="dy-surround-label">Previous</span>
        <span class="dy-surround-title">{{ prev.title }}</span>
      </span>
    </NuxtLink>
    <span v-else class="dy-surround-spacer" aria-hidden="true" />

    <NuxtLink
      v-if="next"
      :to="next.path"
      class="dy-surround-link dy-surround-link--next"
    >
      <span class="dy-surround-text">
        <span class="dy-surround-label">Next</span>
        <span class="dy-surround-title">{{ next.title }}</span>
      </span>
      <UIcon
        name="i-lucide-arrow-right"
        class="dy-surround-arrow"
        aria-hidden="true"
      />
    </NuxtLink>
  </nav>
</template>

<style scoped>
.dy-surround {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.75rem;
  width: 100%;
  max-width: var(--dy-column-max, 48rem);
}
@media (min-width: 640px) {
  .dy-surround {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1rem;
  }
}
/* On phones an absent side takes no row. */
@media (max-width: 639.98px) {
  .dy-surround-spacer {
    display: none;
  }
}

.dy-surround-link {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 4rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius, 0.375rem);
  background: var(--ui-bg);
  color: var(--ui-text);
  text-decoration: none;
  transition:
    border-color 0.15s ease,
    background-color 0.15s ease;
}
.dy-surround-link:hover {
  border-color: var(--ui-primary);
  background: var(--ui-bg-elevated);
}
.dy-surround-link:focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 2px;
}
.dy-surround-link--next {
  justify-content: flex-end;
  text-align: right;
}

.dy-surround-text {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
}
.dy-surround-label {
  font-size: 0.75rem;
  line-height: 1rem;
  color: var(--ui-text-muted);
}
.dy-surround-title {
  font-size: 0.95rem;
  font-weight: 500;
  line-height: 1.35;
  color: var(--ui-text-highlighted);
  overflow-wrap: anywhere;
}
.dy-surround-link:hover .dy-surround-title {
  color: var(--ui-primary);
}

.dy-surround-arrow {
  flex-shrink: 0;
  width: 1.125rem;
  height: 1.125rem;
  color: var(--ui-text-muted);
  transition:
    transform 0.15s ease,
    color 0.15s ease;
}
.dy-surround-link:hover .dy-surround-arrow {
  color: var(--ui-primary);
}
.dy-surround-link--prev:hover .dy-surround-arrow {
  transform: translateX(-2px);
}
.dy-surround-link--next:hover .dy-surround-arrow {
  transform: translateX(2px);
}
</style>
