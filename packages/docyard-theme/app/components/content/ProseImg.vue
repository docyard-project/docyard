<template>
  <img :src="resolved" :alt="alt" :width="width" :height="height" />
</template>

<script setup lang="ts">
const props = defineProps<{
  src?: string;
  alt?: string;
  width?: string | number;
  height?: string | number;
}>();

const resolved = computed(() => resolveAssetPath(props.src));
</script>
