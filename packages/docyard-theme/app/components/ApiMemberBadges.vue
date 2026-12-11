<script setup lang="ts">
import type { ItemSummary } from "../types/docyard-api";
import { kindLabel, visibilityLabel } from "../utils/apiLabels";

// What marks an item besides its name: kind (when asked for), modifiers,
// feature gates, visibility, and the states deprecated and generated.
const props = defineProps<{
  item: Pick<
    ItemSummary,
    | "kind"
    | "subkind"
    | "modifiers"
    | "features"
    | "visibility"
    | "deprecated"
    | "synthesized"
    | "webhook"
  >;
  showKind?: boolean;
}>();

// A subkind (dataclass, exception, tuple struct, ...) tells a card from the
// plain kind under its heading. An operation's method is in its signature and
// a special method has a group of its own.
const showsSubkind = computed(
  () =>
    !!props.item.subkind &&
    props.item.kind !== "operation" &&
    !(props.item.kind === "method" && props.item.subkind === "special"),
);
const visibility = computed(() => visibilityLabel(props.item.visibility));
</script>

<template>
  <span class="api-badges">
    <ApiBadge v-if="item.deprecated" label="deprecated" tone="warning" />
    <ApiBadge
      v-if="showKind || item.webhook || showsSubkind"
      :label="kindLabel(item.kind, item.subkind, item.webhook)"
      tone="primary"
    />
    <ApiBadge v-for="m in item.modifiers" :key="m" :label="m" />
    <ApiBadge
      v-for="f in item.features"
      :key="f"
      :label="`feature: ${f}`"
      tone="muted"
    />
    <ApiBadge v-if="visibility" :label="visibility" tone="muted" />
    <ApiBadge v-if="item.synthesized" label="generated" tone="muted" />
  </span>
</template>

<style scoped>
.api-badges {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.3rem;
}
</style>
