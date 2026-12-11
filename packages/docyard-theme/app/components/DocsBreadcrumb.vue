<script setup lang="ts">
const route = useRoute();
const segments = computed(() =>
  route.path
    .split("/")
    .filter(Boolean)
    .map((seg, i, arr) => ({
      label: seg.replace(/-/g, " "),
      to: "/" + arr.slice(0, i + 1).join("/"),
    })),
);
</script>

<template>
  <UBreadcrumb :items="segments" class="mb-4" />
</template>
