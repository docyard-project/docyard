<script setup lang="ts">
// A link inside API prose. Site paths go through the router so the base URL
// of the site is kept; everything else is an ordinary anchor.
defineProps<{
  href?: string;
  target?: string;
  rel?: string;
}>();
</script>

<template>
  <NuxtLink v-if="href?.startsWith('/')" :to="href" class="api-link">
    <slot />
  </NuxtLink>
  <a v-else-if="href" :href="href" :target="target" :rel="rel" class="api-link">
    <slot />
  </a>
  <span v-else><slot /></span>
</template>
