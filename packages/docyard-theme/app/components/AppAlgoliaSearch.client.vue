<script setup lang="ts">
import docsearch from "@docsearch/js";
// Load DocSearch's stylesheet via a JS import (resolved by Vite from the site's
// node_modules, like @docsearch/js above) rather than a CSS `@import`, which
// PostCSS resolves relative to this theme file and so cannot find @docsearch/css
// when the theme is loaded from a path outside the site (DOCYARD_THEME_PATH).
import "@docsearch/css/dist/style.css";

// Algolia DocSearch trigger, rendered in the header when
// `docyard.search.backend === "algolia"`. DocSearch renders its own button and
// modal into the container below, so unlike the other backends it needs no
// separate modal component in app.vue. Client-only (.client.vue): DocSearch
// touches the DOM and ships no SSR output.

// `field` restyles DocSearch's own button as an input-styled field
// (placeholder plus shortcut hint) from lg up and as an icon-only button
// below, for the header's sidebar mode. Without it, DocSearch's default
// button is left as is.
const props = defineProps<{ field?: boolean }>();

const { algolia } = useSearchBackend();
const router = useRouter();
const container = ref<HTMLElement | null>(null);

onMounted(() => {
  const config = algolia.value;
  if (!config?.appId || !config?.apiKey || !config?.indexName) {
    console.warn(
      "[docyard] search.backend is 'algolia' but appId/apiKey/indexName are not configured.",
    );
    return;
  }
  if (!container.value) return;

  docsearch({
    container: container.value,
    appId: config.appId,
    apiKey: config.apiKey,
    indexName: config.indexName,
    // Keep navigation inside the SPA when the hit is on this site. DocSearch
    // indexes the live site, so itemUrl is often absolute — route same-origin
    // hits via the router and fall back to a full navigation otherwise.
    navigator: {
      navigate({ itemUrl }) {
        try {
          const url = new URL(itemUrl, window.location.origin);
          if (url.origin === window.location.origin) {
            router.push(url.pathname + url.search + url.hash);
          } else {
            window.location.href = itemUrl;
          }
        } catch {
          window.location.href = itemUrl;
        }
      },
    },
  });
});
</script>

<template>
  <div ref="container" :class="{ 'dy-algolia-field': props.field }" />
</template>

<style>
/* Field look: match the theme's outline buttons (border, radius, height)
 * instead of DocSearch's rounded gray pill. */
.dy-algolia-field .DocSearch-Button {
  margin: 0;
  height: 2rem;
  padding: 0 0.625rem;
  gap: 0.375rem;
  border-radius: calc(var(--ui-radius) * 1.5);
  background: transparent;
  color: var(--ui-text-muted);
  font-weight: 400;
  font-size: 0.875rem;
  box-shadow: inset 0 0 0 1px var(--ui-border-accented);
}
.dy-algolia-field .DocSearch-Button:hover,
.dy-algolia-field .DocSearch-Button:focus-visible {
  background: var(--ui-bg-elevated);
  color: var(--ui-text);
  box-shadow: inset 0 0 0 1px var(--ui-border-accented);
}
.dy-algolia-field .DocSearch-Button .DocSearch-Search-Icon {
  width: 1.25rem;
  height: 1.25rem;
  color: currentColor;
}
.dy-algolia-field .DocSearch-Button-Placeholder {
  font-size: inherit;
  padding: 0;
}
.dy-algolia-field .DocSearch-Button-Key {
  background: var(--ui-bg-muted);
  box-shadow: inset 0 0 0 1px var(--ui-border);
  color: var(--ui-text-muted);
  top: 0;
}

/* Below lg: icon-only square button. */
@media (max-width: 1023.98px) {
  .dy-algolia-field .DocSearch-Button {
    width: 2rem;
    justify-content: center;
    padding: 0;
    box-shadow: none;
  }
  .dy-algolia-field .DocSearch-Button-Placeholder,
  .dy-algolia-field .DocSearch-Button-Keys {
    display: none;
  }
}

/* lg and up: a fixed-width field with the hint at the far end. */
@media (min-width: 1024px) {
  .dy-algolia-field {
    margin-inline-end: 0.5rem;
  }
  .dy-algolia-field .DocSearch-Button {
    width: clamp(17.5rem, 24vw, 22.5rem);
  }
  .dy-algolia-field .DocSearch-Button-Keys {
    display: flex;
    min-width: 0;
  }
}
</style>
