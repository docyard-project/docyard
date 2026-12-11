<script setup lang="ts">
/**
 * Navigation mode switcher for the demo: sidebar only, header tabs, or
 * top-level sections in the header. Choosing one loads the current page again
 * with `?navigation=<mode>`, which plugins/preset.ts applies on the server
 * and before hydration, on top of whatever the preset chose.
 */
import { joinURL } from "ufo";
import { NAVIGATION_OPTIONS } from "../utils/navigationQuery";

const { mode } = useNavigation();
const route = useRoute();
const baseURL = useRuntimeConfig().app.baseURL;

const active = computed(() =>
  NAVIGATION_OPTIONS.find((o) => o.value === mode.value),
);

function hrefFor(value: string): string {
  const query = new URLSearchParams();
  for (const [key, v] of Object.entries(route.query)) {
    if (key === "navigation" || v == null) continue;
    for (const item of Array.isArray(v) ? v : [v])
      if (item != null) query.append(key, String(item));
  }
  query.set("navigation", value);
  return `${joinURL(baseURL, route.path)}?${query.toString()}${route.hash}`;
}

const items = computed(() =>
  NAVIGATION_OPTIONS.map((o) => ({
    label: o.label,
    description: o.description,
    icon: o.icon,
    type: "checkbox" as const,
    checked: o.value === mode.value,
    onSelect: () => window.location.assign(hrefFor(o.value)),
  })),
);
</script>

<template>
  <UDropdownMenu :items="items" :content="{ align: 'end' }">
    <UButton
      color="neutral"
      variant="outline"
      size="sm"
      :icon="active?.icon ?? 'i-lucide-panel-left'"
      :aria-label="`Navigation: ${active?.label ?? ''}`"
      data-testid="navigation-picker"
    >
      <span class="hidden sm:inline-flex">{{ active?.label }}</span>
    </UButton>
  </UDropdownMenu>
</template>
