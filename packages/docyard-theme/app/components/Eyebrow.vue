<script setup lang="ts">
// Small eyebrow label: mono, uppercase, letter-spaced. The typography alone
// carries the "kicker" role — no leading glyph. Shared by the generic
// surfaces (landing hero + section labels, DocsPageHeader) and the Landing*
// components. Polymorphic so it can be a section's single <h2> (as="h2") or
// an inline <span>.
withDefaults(
  defineProps<{
    label: string | number;
    /** Element to render as — e.g. "span" (default), "h2", "p". */
    as?: string;
    /** Text tone: "muted" (default) or the quieter "dimmed". */
    tone?: "muted" | "dimmed";
  }>(),
  { as: "span", tone: "muted" },
);
</script>

<template>
  <component :is="as" class="eyebrow" :data-tone="tone">{{ label }}</component>
</template>

<style scoped>
.eyebrow {
  display: inline-flex;
  align-items: baseline;
  gap: 0.4rem;
  margin: 0;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  /* Small capitals need a heavier weight to stay crisp; set here so
   * as="h2" does not pick up the heading weight either. */
  font-weight: 700;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  line-height: 1.2;
  text-transform: uppercase;
  font-variation-settings: normal;
  color: var(--ui-text-muted);
}
.eyebrow[data-tone="dimmed"] {
  color: var(--ui-text-dimmed);
}
</style>
