<template>
  <div :id="id" class="docyard-equation my-4 flex items-center gap-4">
    <div class="grow overflow-x-auto"><slot /></div>
    <!-- Equation numbers share the secondary accent with DocyardCrossRef
         links (see the ramp-role map in main.css). -->
    <span class="text-secondary shrink-0">({{ number }})</span>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{ id: string }>();

const { resolve } = useCrossrefs();
const number = computed(() => resolve(props.id)?.number ?? "?");
</script>
