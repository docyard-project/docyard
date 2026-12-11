<template>
  <NuxtLink
    v-if="resolved"
    :to="`${resolved.path}#${target}`"
    class="docyard-xref"
    >{{ label }}</NuxtLink
  >
  <span
    v-else
    class="docyard-xref-missing"
    :title="`Unresolved reference: ${target}`"
    >?@{{ target }}</span
  >
</template>

<script setup lang="ts">
const props = defineProps<{ target: string }>();

const KIND_LABELS: Record<string, string> = {
  fig: "Figure",
  tbl: "Table",
  eq: "Equation",
  sec: "Section",
  lst: "Listing",
};

const { resolve } = useCrossrefs();
const resolved = computed(() => resolve(props.target));
const label = computed(() =>
  resolved.value
    ? `${KIND_LABELS[resolved.value.kind] ?? "Ref"} ${resolved.value.number}`
    : "",
);
</script>
