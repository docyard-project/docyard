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
import { CROSSREF_LABELS } from "../utils/crossrefIndex";

const props = defineProps<{ target: string }>();

const { resolve } = useCrossrefs();
const resolved = computed(() => resolve(props.target));
const label = computed(() =>
  resolved.value
    ? `${CROSSREF_LABELS[resolved.value.kind] ?? "Ref"} ${resolved.value.number}`
    : "",
);
</script>
