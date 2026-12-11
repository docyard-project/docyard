<script setup lang="ts">
/**
 * A small identity card for one design preset: its name in its own display
 * type, a line of running text, a few components, and its colors. It is
 * not linked from the site; scripts/capture-preset-previews.mjs photographs
 * it once per preset and color mode for the preset picker.
 *
 * The preset comes from the `?preset=` query like every other page. The card
 * reuses the theme's real classes (page header, prose, sidebar label), so
 * each preset styles it as it would a docs page.
 */
import { presetFromQuery } from "../utils/designPresets";

const preset = presetFromQuery(useRequestURL().searchParams);

useHead({ title: `${preset.label} preset card` });
useSeoMeta({ robots: "noindex" });
</script>

<template>
  <div class="dy-shell preset-card-stage">
    <div class="dy-main">
      <section class="preset-card" data-preset-card :data-preset="preset.name">
        <header class="dy-page-header dh">
          <h1 class="dh-title">{{ preset.label }}</h1>
        </header>
        <div class="docs-prose">
          <p>
            Readable text with a <a href="#">link</a> and
            <code>inline_code()</code> in the body face.
          </p>
        </div>
        <div class="preset-card-row">
          <nav class="docs-sidebar-nav">
            <p class="docs-sidebar-section-label">Guides</p>
          </nav>
          <UButton size="sm">Get started</UButton>
          <UButton size="sm" color="neutral" variant="outline">
            Reference
          </UButton>
          <span class="preset-card-swatches" aria-hidden="true">
            <span style="background: var(--ui-primary)" />
            <span style="background: var(--ui-text-highlighted)" />
            <span style="background: var(--ui-bg-elevated)" />
            <span style="background: var(--ui-bg)" />
          </span>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
/* The stage covers the whole page (header, sidebar, footer) so nothing
 * else shows inside the capture, and centers the card. The card has a
 * fixed size so every preview has the same proportions; it is drawn at
 * twice its size so the capture stays sharp when the picker shows it
 * smaller. */
.preset-card-stage {
  position: fixed !important;
  inset: 0;
  z-index: 2147483000;
  display: grid !important;
  place-items: center;
  padding: 0 !important;
  background: var(--ui-bg) !important;
}
.preset-card-stage > .dy-main {
  display: block !important;
  width: auto !important;
  max-width: none !important;
  min-height: 0 !important;
  padding: 0 !important;
  margin: 0 !important;
}
.preset-card {
  zoom: 2;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 18px;
  width: 640px !important;
  max-width: none !important;
  height: 360px;
  margin: 0 !important;
  padding: 40px 48px !important;
  overflow: hidden;
  background: var(--ui-bg);
  color: var(--ui-text);
}
.preset-card .dy-page-header {
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
}
.preset-card .dh-title {
  margin: 0 !important;
  /* One size on every card, so the names compare by typeface, weight,
   * and color rather than by each preset's title scale. */
  font-size: 48px !important;
  line-height: 1.1 !important;
}
.preset-card .docs-prose {
  margin: 0 !important;
  padding: 0 !important;
}
.preset-card .docs-prose {
  max-width: none !important;
}
.preset-card .docs-prose p {
  margin: 0 !important;
  max-width: none !important;
}
.preset-card-row {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 6px;
}
.preset-card-row .docs-sidebar-nav {
  display: block;
  margin: 0;
  padding: 0;
}
.preset-card-row .docs-sidebar-section-label {
  margin: 0 !important;
  padding: 0 !important;
}
.preset-card-swatches {
  display: inline-flex;
  gap: 6px;
  margin-left: auto;
}
.preset-card-swatches > span {
  width: 22px;
  height: 22px;
  border-radius: 999px;
  box-shadow: inset 0 0 0 1px
    color-mix(in oklab, var(--ui-text) 22%, transparent);
}
</style>

<style>
/* Some presets lift their sidebar into a stacking layer the card cannot
 * cover, so on this page everything except the stage and the card is
 * hidden outright. */
body:has([data-preset-card]) * {
  visibility: hidden;
}
body:has([data-preset-card]) .preset-card-stage,
body:has([data-preset-card]) [data-preset-card],
body:has([data-preset-card]) [data-preset-card] * {
  visibility: visible;
}
</style>
