<script setup lang="ts">
/**
 * The sites of the family this site belongs to, as a grid of cards: the label,
 * the description, and the icon of each site that the family root's
 * `[[family.sites]]` sets, in the order the root lists them, each card
 * linking to its site. It renders nothing on a site without a family.
 *
 * Authored in Markdown as `::docyard-family-sites`; it takes no props.
 */
const appConfig = useAppConfig();

const sites = computed(() => appConfig.docyard?.family?.sites ?? []);
</script>

<template>
  <UPageGrid v-if="sites.length > 0" class="dy-family-sites my-6">
    <UPageCard
      v-for="site in sites"
      :key="site.to"
      :title="site.label"
      :description="site.description"
      :icon="site.icon"
      :to="site.to"
    />
  </UPageGrid>
</template>
