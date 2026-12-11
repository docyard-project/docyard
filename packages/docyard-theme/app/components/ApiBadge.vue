<script setup lang="ts">
// A small label for a kind, modifier, visibility, or state of an API item.
withDefaults(
  defineProps<{
    label: string;
    tone?: "neutral" | "primary" | "warning" | "muted";
  }>(),
  { tone: "neutral" },
);
</script>

<template>
  <span class="api-badge" :data-tone="tone">{{ label }}</span>
</template>

<style scoped>
.api-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.05rem 0.45rem;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius, 0.375rem);
  background: var(--ui-bg-muted);
  color: var(--ui-text-toned, var(--ui-text-muted));
  font-family: var(--font-mono);
  font-size: 0.72rem;
  line-height: 1.5;
  white-space: nowrap;
}
.api-badge[data-tone="primary"] {
  border-color: color-mix(in oklab, var(--ui-primary) 40%, transparent);
  background: color-mix(in oklab, var(--ui-primary) 9%, var(--ui-bg));
  color: var(--ui-primary);
}
.api-badge[data-tone="warning"] {
  border-color: color-mix(in oklab, var(--ui-warning) 55%, transparent);
  background: color-mix(in oklab, var(--ui-warning) 12%, var(--ui-bg));
  color: var(--ui-text-highlighted);
}
.api-badge[data-tone="muted"] {
  background: transparent;
  color: var(--ui-text-muted);
}
</style>
