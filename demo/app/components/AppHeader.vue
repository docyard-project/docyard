<script setup lang="ts">
// Demo-only override of the theme's AppHeader.vue (Nuxt layers let an
// extending app shadow a component by filename). Renders the theme's real
// header, imported explicitly since this file shadows its auto-registered
// name, and puts the design-preset picker at the end of the header's
// controls through its actions slot, so it is reachable from the top of
// every page, with the navigation mode switcher beside it and a link to
// the Theme page, where a visitor adjusts the preset.
import ThemeAppHeader from "@docyard/theme/app/components/AppHeader.vue";
</script>

<template>
  <ThemeAppHeader>
    <template #actions>
      <NavigationPicker />
      <PresetPicker />
      <UButton
        to="/theme"
        color="neutral"
        variant="outline"
        size="sm"
        icon="i-lucide-sliders-horizontal"
        aria-label="Adjust the theme"
      />
    </template>
  </ThemeAppHeader>
</template>
