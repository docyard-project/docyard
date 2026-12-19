<script setup lang="ts">
// A bar above the site header that the family's root sets once for every site
// of the family ([family.bar] in its docyard.toml): the family's name, then
// links to sibling sites.
// It scrolls away with the page; the site header below stays sticky.
const appConfig = useAppConfig();
const network = computed(() => appConfig.header?.network);
</script>

<template>
  <div v-if="network" class="dy-network">
    <div class="dy-network-inner">
      <ULink :to="network.url || '/'" class="dy-network-name">
        <span v-if="network.mark" class="dy-network-mark">{{
          network.mark
        }}</span>
        <span v-if="network.label" class="dy-network-label">{{
          network.label
        }}</span>
      </ULink>
      <nav
        v-if="network.links?.length"
        class="dy-network-links"
        aria-label="Related sites"
      >
        <ULink
          v-for="link in network.links"
          :key="link.to"
          :to="link.to"
          class="dy-network-link"
          >{{ link.label }}</ULink
        >
      </nav>
    </div>
  </div>
</template>

<style scoped>
.dy-network {
  background: var(--dy-network-bg, var(--ui-bg));
  color: var(--dy-network-color, var(--ui-text));
  border-bottom: var(--dy-network-border, 1px solid var(--ui-border));
}
.dy-network-inner {
  display: flex;
  align-items: center;
  gap: var(--dy-network-gap, 2rem);
  min-height: var(--dy-network-height, 2.75rem);
  padding-inline: var(--dy-network-pad, 1rem);
}
.dy-network-name {
  display: inline-flex;
  flex-shrink: 0;
  gap: 0.3em;
  font-family: var(--dy-network-font, var(--font-display, inherit));
  font-size: var(--dy-network-name-size, 1rem);
  font-weight: var(--dy-network-name-weight, 700);
  color: var(--dy-network-name-color, currentColor);
  text-decoration: none;
}
.dy-network-mark {
  color: var(--dy-network-mark-color, var(--ui-primary));
}
.dy-network-links {
  display: flex;
  gap: var(--dy-network-link-gap, 1.5rem);
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
}
.dy-network-link {
  flex-shrink: 0;
  font-size: var(--dy-network-link-size, 0.9rem);
  color: var(--dy-network-link-color, currentColor);
  text-decoration: none;
}
.dy-network-link:hover {
  color: var(--dy-network-link-hover, var(--ui-primary));
}
</style>
