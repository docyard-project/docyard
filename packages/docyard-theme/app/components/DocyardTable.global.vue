<template>
  <figure :id="id" class="docyard-table my-4">
    <figcaption class="text-sm text-muted mb-1">
      <strong>Table {{ number }}</strong
      ><template v-if="caption">: {{ caption }}</template>
    </figcaption>
    <slot />
  </figure>
</template>

<script setup lang="ts">
const props = defineProps<{ id: string; caption?: string }>();

const { resolve } = await useCrossrefs();
const number = computed(() => resolve(props.id)?.number ?? "?");
</script>

<style scoped>
/* Float labels share the secondary accent with DocyardCrossRef links (see
 * the ramp-role map in main.css), tying a reference to its target. */
figcaption strong {
  color: var(--ui-secondary);
}

/* Keep the caption with its table instead of a full paragraph gap away. */
.docyard-table > :deep(div:has(> table)) {
  margin-top: 0.4rem;
  margin-bottom: 0;
}
</style>
