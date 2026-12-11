<script setup lang="ts">
defineProps<{ title?: string }>();
</script>

<template>
  <div class="step">
    <div class="step-body">
      <p v-if="title" class="step-title">{{ title }}</p>
      <slot />
    </div>
  </div>
</template>

<style scoped>
.step {
  counter-increment: dy-step;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.4rem 0;
  padding-block: var(--space-sm);
  border-bottom: 1px solid var(--ui-border);
}
.step::before {
  content: counter(dy-step, decimal-leading-zero);
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.8rem;
  color: var(--ui-text-dimmed);
  font-variant-numeric: tabular-nums;
}
@media (min-width: 820px) {
  .step {
    /* The steps list stops at the prose measure; the body takes what is
     * left after the number column. */
    grid-template-columns: 2.25rem minmax(0, 1fr);
    column-gap: 1.5rem;
    align-items: baseline;
  }
}

.step-title {
  margin: 0 0 0.75rem;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.05rem;
  line-height: 1.3;
  color: var(--ui-text-highlighted);
  font-variation-settings: var(--fvs-heading);
}

/* The step body holds rendered Markdown (usually a fenced code block, which
 * keeps the .docs-prose datasheet chrome + Shiki highlighting). Trim the outer
 * margins so the code sits flush under the title. */
.step-body :deep(pre) {
  margin-top: 0;
}
.step-body :deep(> :last-child) {
  margin-bottom: 0;
}
</style>
