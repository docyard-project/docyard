<script setup lang="ts">
import { computed, ref, useSlots } from "vue";

const props = defineProps<{
  default?: "match" | "direct";
  matchLabel?: string;
  directLabel?: string;
}>();

const slots = useSlots();
const hasMatch = computed(() => !!slots.match);
const hasDirect = computed(() => !!slots.direct);
const tabs = computed(() => {
  const out: { key: "match" | "direct"; label: string }[] = [];
  if (hasMatch.value)
    out.push({ key: "match", label: props.matchLabel ?? "match()" });
  if (hasDirect.value)
    out.push({ key: "direct", label: props.directLabel ?? "direct op" });
  return out;
});
const active = ref<"match" | "direct">(
  props.default ?? (slots.match ? "match" : slots.direct ? "direct" : "match"),
);
</script>

<template>
  <div class="ct">
    <div class="ct-strip" role="tablist">
      <button
        v-for="t in tabs"
        :key="t.key"
        type="button"
        role="tab"
        :aria-selected="active === t.key"
        :class="['ct-tab', { 'ct-tab--active': active === t.key }]"
        @click="active = t.key"
      >
        {{ t.label }}
      </button>
    </div>
    <div class="ct-panel">
      <slot v-if="active === 'match'" name="match" />
      <slot v-else-if="active === 'direct'" name="direct" />
    </div>
  </div>
</template>

<style scoped>
.ct {
  margin: 1rem 0;
  border: 1px solid var(--ui-border);
  border-radius: 4px;
  overflow: hidden;
}

.ct-strip {
  display: flex;
  gap: 0;
  padding: 0 0.5rem;
  border-bottom: 1px solid var(--ui-border);
  background: color-mix(
    in oklab,
    var(--ui-bg-muted, transparent) 50%,
    transparent
  );
}

.ct-tab {
  font-family: var(--font-mono);
  font-size: 0.78rem;
  padding: 0.55rem 0.85rem;
  background: transparent;
  border: 0;
  color: var(--ui-text-dimmed);
  cursor: pointer;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
}
.ct-tab:hover {
  color: var(--ui-text-muted);
}
.ct-tab--active {
  color: var(--ui-text);
  font-weight: 600;
  border-bottom-color: var(--ui-primary);
}

/* The tab frame is the code block's box: the block inside sits flush, with
 * no margin band and no border, radius, or shadow of its own. */
.ct-panel :deep(.docyard-code-block) {
  margin: 0;
  width: auto;
  min-width: 0;
}
.ct-panel :deep(pre) {
  margin: 0;
  border: 0;
  border-radius: 0;
  box-shadow: none;
}
</style>
