<script setup lang="ts">
// A heading with a stable id and an anchor link that appears on hover and on
// keyboard focus.
withDefaults(
  defineProps<{
    id: string;
    level?: 2 | 3;
  }>(),
  { level: 2 },
);
</script>

<template>
  <component :is="`h${level}`" :id="id" class="api-heading">
    <slot />
    <a :href="`#${id}`" class="api-anchor" aria-label="Link to this heading"
      >#</a
    >
  </component>
</template>

<style scoped>
.api-heading {
  scroll-margin-top: 5rem;
  overflow-wrap: anywhere;
}
.api-anchor {
  margin-inline-start: 0.4em;
  color: var(--ui-text-dimmed);
  font-weight: 400;
  text-decoration: none;
  opacity: 0;
  transition: opacity 120ms ease;
}
.api-heading:hover .api-anchor,
.api-anchor:focus-visible {
  opacity: 1;
}
.api-anchor:hover {
  color: var(--ui-primary);
}
@media (hover: none) {
  .api-anchor {
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .api-anchor {
    transition: none;
  }
}
</style>
