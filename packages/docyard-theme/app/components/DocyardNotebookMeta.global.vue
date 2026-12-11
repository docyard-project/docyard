<template>
  <div
    class="docyard-nb-meta my-2 inline-flex items-center gap-1 text-xs text-muted"
  >
    <UIcon name="i-lucide-clock" class="shrink-0" />
    <span>Last run: {{ lastRun }}</span>
  </div>
</template>

<script setup lang="ts">
defineProps<{ lastRun: string }>();
</script>
