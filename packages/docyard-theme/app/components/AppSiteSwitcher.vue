<script setup lang="ts">
// The site title in the header as a menu of the sites of the family
// ([[family.sites]] in the root's docyard.toml): the title is the field that opens it, and choosing a site
// goes there. The entry whose path is this site's base URL is marked as the
// current one; a site missing from the list is added first and links home.
const appConfig = useAppConfig();
const appBaseURL = useRuntimeConfig().app.baseURL || "/";

const title = computed(
  () => appConfig.header?.title || appConfig.docyard?.name || "Docs",
);

function withTrailingSlash(path: string): string {
  return path.endsWith("/") ? path : `${path}/`;
}
function pathOf(to: string): string {
  try {
    return withTrailingSlash(new URL(to, "https://site.invalid").pathname);
  } catch {
    return withTrailingSlash(to);
  }
}

const items = computed(() => {
  const here = withTrailingSlash(appBaseURL);
  const sites = (appConfig.header?.sites ?? []).map((site) => ({
    ...site,
    current: pathOf(site.to) === here,
  }));
  if (!sites.some((site) => site.current)) {
    sites.unshift({
      label: title.value,
      to: appConfig.header?.to || "/",
      description: undefined,
      icon: undefined,
      current: true,
    });
  }
  return sites.map((site) => ({
    label: site.label,
    description: site.description,
    icon: site.icon,
    to: site.to,
    current: site.current,
    "aria-current": site.current ? ("true" as const) : undefined,
  }));
});

function isCurrent(item: unknown): boolean {
  return (item as { current?: boolean }).current === true;
}
</script>

<template>
  <UDropdownMenu
    :items="items"
    :content="{ align: 'start' }"
    :ui="{ content: 'dy-switcher-menu min-w-56' }"
  >
    <button type="button" class="dy-switcher" aria-label="Switch site">
      <AppLogo class="dy-switcher-title" />
      <UIcon name="i-lucide-chevrons-up-down" class="dy-switcher-icon" />
    </button>

    <template #item-trailing="{ item }">
      <UIcon
        v-if="isCurrent(item)"
        name="i-lucide-check"
        class="dy-switcher-check"
      />
    </template>
  </UDropdownMenu>
</template>

<style scoped>
/* The trigger reads as a form field: a border, a fill on hover, and a
 * chevron pair. A design sets its look through the --dy-switcher-* variables. */
.dy-switcher {
  display: inline-flex;
  align-items: center;
  gap: var(--dy-switcher-gap, 0.6rem);
  max-width: var(--dy-switcher-max-width, 16rem);
  min-width: 0;
  padding: var(--dy-switcher-pad, 0.3rem 0.5rem 0.3rem 0.75rem);
  border: var(--dy-switcher-border, 1px solid var(--ui-border-accented));
  border-radius: var(--dy-switcher-radius, var(--ui-radius));
  background: var(--dy-switcher-bg, transparent);
  color: var(--dy-switcher-color, var(--ui-text-highlighted));
  font-family: var(--dy-switcher-font, var(--font-sans));
  font-size: var(--dy-switcher-size, 0.98rem);
  font-weight: var(--dy-switcher-weight, 700);
  line-height: 1.3;
  cursor: pointer;
}
.dy-switcher:hover,
.dy-switcher[data-state="open"] {
  background: var(--dy-switcher-hover-bg, var(--ui-bg-elevated));
}
.dy-switcher:focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 2px;
}
.dy-switcher-title {
  min-width: 0;
}
/* The field's own type settings, not the design's site-name settings. */
.dy-switcher :deep(.dy-logo-text) {
  font: inherit;
  letter-spacing: inherit;
  color: inherit;
}
.dy-switcher-icon {
  flex: none;
  width: 1rem;
  height: 1rem;
  color: var(--dy-switcher-icon-color, var(--ui-text-muted));
}
.dy-switcher-check {
  width: 1rem;
  height: 1rem;
  color: var(--ui-primary);
}
</style>
