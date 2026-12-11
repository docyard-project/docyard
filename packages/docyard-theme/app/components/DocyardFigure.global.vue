<template>
  <figure :id="id" class="docyard-figure my-4">
    <img :src="resolveAssetPath(src)" :alt="alt" />
    <figcaption class="text-sm text-muted mt-1">
      <strong>Figure {{ number }}</strong
      ><template v-if="alt">: {{ alt }}</template>
    </figcaption>
  </figure>
</template>

<script setup lang="ts">
const props = defineProps<{ id: string; src?: string; alt?: string }>();

const { resolve } = useCrossrefs();
const number = computed(() => resolve(props.id)?.number ?? "?");
</script>

<style scoped>
/* Float labels share the secondary accent with DocyardCrossRef links (see
 * the ramp-role map in main.css), tying a reference to its target. */
figcaption strong {
  color: var(--ui-secondary);
}
</style>
