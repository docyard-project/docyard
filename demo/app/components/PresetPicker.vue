<script setup lang="ts">
/**
 * Preset picker for the demo: a dialog with a preview card for every
 * design preset. Each card is a plain link to the current page with
 * `?preset=<name>`, so choosing one loads the page again and the server
 * renders it in that preset (see plugins/preset.ts); a middle click opens
 * it in a new tab for side-by-side comparison.
 *
 * The previews are images captured from /preset-card by
 * scripts/capture-preset-previews.mjs, one per preset and color mode; the
 * one matching the current color mode is shown.
 */
import { joinURL } from "ufo";
import { PRESETS } from "../utils/designPresets";

const active = useState<string>("docyard-demo-preset");
const route = useRoute();
const open = ref(false);
// The site may be served under a subpath (such as /demo/); plain
// links and image sources need it added by hand.
const baseURL = useRuntimeConfig().app.baseURL;

const activeLabel = computed(
  () => PRESETS.find((p) => p.name === active.value)?.label ?? "Preset",
);

function hrefFor(name: string): string {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(route.query)) {
    if (key === "preset" || value == null) continue;
    for (const v of Array.isArray(value) ? value : [value])
      if (v != null) query.append(key, String(v));
  }
  query.set("preset", name);
  return `${joinURL(baseURL, route.path)}?${query.toString()}${route.hash}`;
}

const previews = PRESETS.map((p) => ({
  name: p.name,
  label: p.label,
  light: joinURL(baseURL, `preset-previews/${p.name}-light.png`),
  dark: joinURL(baseURL, `preset-previews/${p.name}-dark.png`),
}));
</script>

<template>
  <UModal
    v-model:open="open"
    title="Preset"
    description="Choose a design preset. The page reloads in the preset you pick."
    :ui="{ content: 'sm:max-w-6xl' }"
  >
    <UButton
      color="neutral"
      variant="outline"
      icon="i-lucide-palette"
      size="sm"
      :aria-label="`Preset: ${activeLabel}`"
    >
      <span class="hidden sm:inline-flex">{{ activeLabel }}</span>
    </UButton>

    <template #body>
      <ul class="preset-grid">
        <li v-for="p in previews" :key="p.name">
          <a
            :href="hrefFor(p.name)"
            class="preset-option"
            :aria-current="p.name === active ? 'true' : undefined"
          >
            <span class="preset-option-image">
              <img
                class="preset-preview-light"
                :src="p.light"
                :alt="`${p.label} preset preview`"
                width="1280"
                height="720"
                loading="lazy"
                decoding="async"
              />
              <img
                class="preset-preview-dark"
                :src="p.dark"
                :alt="`${p.label} preset preview`"
                width="1280"
                height="720"
                loading="lazy"
                decoding="async"
              />
            </span>
            <span class="preset-option-name">
              {{ p.label }}
              <UBadge
                v-if="p.name === active"
                size="sm"
                color="primary"
                variant="subtle"
                >Current</UBadge
              >
            </span>
          </a>
        </li>
      </ul>
    </template>
  </UModal>
</template>

<style scoped>
.preset-grid {
  display: grid;
  grid-template-columns: repeat(1, minmax(0, 1fr));
  gap: 1rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
@media (min-width: 640px) {
  .preset-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (min-width: 1024px) {
  .preset-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
.preset-option {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.375rem;
  border-radius: 0.625rem;
  color: var(--ui-text);
  text-decoration: none;
  outline: 2px solid transparent;
  outline-offset: 2px;
  transition:
    background-color 120ms ease,
    outline-color 120ms ease;
}
.preset-option:hover {
  background: var(--ui-bg-elevated);
}
.preset-option:focus-visible {
  outline-color: var(--ui-primary);
}
.preset-option[aria-current="true"] {
  outline-color: var(--ui-primary);
}
.preset-option-image {
  display: block;
  overflow: hidden;
  aspect-ratio: 16 / 9;
  border-radius: 0.375rem;
  box-shadow: 0 0 0 1px var(--ui-border);
  background: var(--ui-bg-muted);
}
.preset-option-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.preset-option-name {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding-inline: 0.125rem;
  font-size: 0.875rem;
  font-weight: 600;
}
</style>

<style>
/* Show the preview for the current color mode. Unscoped, because the
 * color mode is a class on the root element. */
html.dark .preset-option .preset-preview-light,
html:not(.dark) .preset-option .preset-preview-dark {
  display: none;
}
</style>
