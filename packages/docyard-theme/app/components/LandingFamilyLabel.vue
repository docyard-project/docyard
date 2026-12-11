<script setup lang="ts">
defineProps<{
  label: string;
}>();
</script>

<template>
  <div class="lfl">
    <span class="lfl-label">{{ label }}</span>
    <div class="lfl-rule" aria-hidden="true" />
  </div>
</template>

<style scoped>
/* Extra top margin on every label except the first creates a larger
 * visual gap before each new family group, distinct from the uniform
 * 1.25rem gap the section body uses between cards. The first label
 * sits flush against the section header with no extra space. */
.lfl {
  display: flex;
  align-items: center;
  gap: 1rem;
}

/* Not "* + .lfl": the compiler drops a leading "*" from a scoped selector,
 * and the minifier rejects what is left. */
.lfl:not(:first-child) {
  margin-top: 2rem;
}

.lfl-label {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-dimmed);
  white-space: nowrap;
  flex-shrink: 0;
}

.lfl-rule {
  flex: 1;
  height: 1px;
  background: var(
    --ui-border-accented,
    color-mix(in oklab, currentColor 18%, transparent)
  );
}
</style>
