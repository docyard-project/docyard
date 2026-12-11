<script lang="ts">
/* Landing hero with selectable layout variants. Used by pages/index.vue
 * (driven by `hero.*` frontmatter) and registered globally so content pages
 * can showcase or embed heroes directly via MDC (`::docyard-hero`).
 *
 * Variants:
 *   centered — single content column centered on the page (default)
 *   featured — left-aligned copy with a figure column on the right; the
 *              figure is `image` (screenshot/diagram) or `terminal`
 *              (a CSS-only terminal card, e.g. install commands)
 *   minimal  — compact single column for utilitarian sites where the
 *              landing is a doorway, not a poster
 *   search   — centered copy with a large search trigger as the primary
 *              affordance (support-center style); reuses the configured
 *              search backend
 */
export type DocyardHeroLink = {
  label?: string;
  to?: string;
  href?: string;
  icon?: string;
  leadingIcon?: string;
  trailingIcon?: string;
  // Narrowed to the Nuxt UI button tokens so the props spread typechecks
  // against UButton (frontmatter strings are validated against these).
  color?:
    | "primary"
    | "secondary"
    | "neutral"
    | "success"
    | "info"
    | "warning"
    | "error";
  variant?: "solid" | "outline" | "soft" | "subtle" | "ghost" | "link";
  target?: string;
};
</script>

<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    variant?: "centered" | "featured" | "minimal" | "search";
    title?: string;
    eyebrow?: string;
    lead?: string;
    /** Announcement pill above the title, optionally linked. */
    badge?: string | { label: string; to?: string };
    /** Mono colophon facts under the actions ("Nuxt 4 · Quarto · …"). */
    specs?: string[];
    links?: DocyardHeroLink[];
    /** featured: figure image; `dark` is an optional dark-mode source. */
    image?: { src: string; alt?: string; dark?: string };
    /** featured: newline-separated shell lines rendered as a terminal card.
     * Lines starting with "#" render dimmed (comments); others get a
     * primary-accented "$" prompt. */
    terminal?: string;
    /** Ambient decorative layer behind the whole section. "none" (default)
     * or "network": an animated field of small connected node clusters,
     * colored from --ui-primary, still under prefers-reduced-motion. */
    background?: "none" | "network";
  }>(),
  { variant: "centered", background: "none" },
);

const badgeLabel = computed(() =>
  typeof props.badge === "string" ? props.badge : props.badge?.label,
);
const badgeTo = computed(() =>
  typeof props.badge === "string" ? undefined : props.badge?.to,
);

const terminalLines = computed(() =>
  (props.terminal ?? "")
    .split("\n")
    .map((line) => line.trimEnd())
    .filter((line, index, all) => line || index < all.length - 1)
    .map((line) => ({
      text: line.replace(/^#\s?/, ""),
      comment: line.startsWith("#"),
    })),
);

const hasFigure = computed(
  () =>
    props.variant === "featured" && (props.image || terminalLines.value.length),
);

const { backend } = useSearchBackend();

// In "sidebar" nav mode every page, the landing included, renders inside the
// docs content column beside the left nav. The hero then switches to a
// column-fitted layout (top-aligned, tighter spacing, title sized to the
// column) instead of the full-page poster proportions used in "top" mode.
const { sidebarMode: inColumn } = useNavigation();
</script>

<template>
  <section
    class="dy-hero"
    :class="{ 'dy-hero--column': inColumn }"
    :data-variant="variant"
  >
    <HeroBackgroundNetwork v-if="background === 'network'" />

    <div class="dy-hero-copy">
      <Eyebrow
        v-if="eyebrow"
        :label="eyebrow"
        class="dy-hero-eyebrow reveal"
        style="--d: 0ms"
      />
      <NuxtLink
        v-if="badgeLabel"
        :to="badgeTo"
        class="dy-hero-badge reveal"
        :class="{ 'dy-hero-badge--static': !badgeTo }"
        style="--d: 20ms"
      >
        {{ badgeLabel }}
        <span v-if="badgeTo" aria-hidden="true">→</span>
      </NuxtLink>
      <h1 class="dy-hero-title reveal" style="--d: 40ms">
        {{ title }}
      </h1>
      <p v-if="lead" class="dy-hero-lead reveal" style="--d: 110ms">
        {{ lead }}
      </p>

      <!-- search: the configured backend's trigger, scaled up to read as
           the page's primary input. ClientOnly because the triggers render
           platform-dependent kbd hints (⌘/Ctrl) that mismatch on hydration. -->
      <div
        v-if="variant === 'search'"
        class="dy-hero-search reveal"
        style="--d: 150ms"
      >
        <ClientOnly>
          <UContentSearchButton v-if="backend === 'content'" />
          <AppPagefindSearchButton v-else-if="backend === 'pagefind'" />
          <LazyAppAlgoliaSearch v-else-if="backend === 'algolia'" />
        </ClientOnly>
      </div>

      <div
        v-if="links?.length"
        class="dy-hero-actions reveal"
        style="--d: 180ms"
      >
        <UButton
          v-for="(action, index) in links"
          :key="index"
          v-bind="{
            size: variant === 'minimal' ? 'md' : 'lg',
            color: index === 0 && variant !== 'search' ? 'primary' : 'neutral',
            variant: index === 0 && variant !== 'search' ? 'solid' : 'outline',
            ...action,
          }"
        />
      </div>
      <p v-if="specs?.length" class="dy-hero-specs reveal" style="--d: 250ms">
        {{ specs.join("  ·  ") }}
      </p>
    </div>

    <figure v-if="hasFigure" class="dy-hero-figure reveal" style="--d: 200ms">
      <template v-if="image">
        <UColorModeImage
          v-if="image.dark"
          :light="image.src"
          :dark="image.dark"
          :alt="image.alt ?? ''"
        />
        <img v-else :src="image.src" :alt="image.alt ?? ''" />
      </template>
      <div v-else class="dy-hero-terminal" aria-label="Terminal example">
        <div class="dy-hero-terminal-bar" aria-hidden="true">
          <span /><span /><span />
        </div>
        <pre><code><span
          v-for="(line, index) in terminalLines"
          :key="index"
          class="dy-hero-terminal-line"
          :data-comment="line.comment || undefined"
        >{{ line.text }}</span></code></pre>
      </div>
    </figure>
  </section>
</template>

<style scoped>
.dy-hero {
  position: relative;
  /* Own stacking context so the `background` layer's negative z-index is
   * resolved here, behind the hero's content but above the section's own
   * background. Without it the canvas escapes to the nearest ancestor
   * stacking context, and any consumer preset that paints a wrapper
   * background hides it entirely. */
  isolation: isolate;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-items: center;
  padding-block: var(--space-2xl) var(--space-lg);
}
.dy-hero-copy {
  max-width: 54rem;
}

.dy-hero-eyebrow {
  margin-bottom: clamp(0.5rem, 1vw, 0.75rem);
}

/* Announcement pill: hairline border, no fill — consistent with the
 * wireframe aesthetic. The arrow marks the linked form. */
.dy-hero-badge {
  display: table;
  margin-bottom: clamp(1rem, 2vw, 1.5rem);
  padding: 0.3rem 0.85rem;
  border: 1px solid color-mix(in oklab, var(--ui-primary) 35%, transparent);
  border-radius: 999px;
  font-family: var(--font-sans);
  font-size: 0.8rem;
  font-weight: 500;
  color: var(--ui-primary);
  text-decoration: none;
  font-variation-settings: var(--fvs-ui);
}
.dy-hero-badge:not(.dy-hero-badge--static):hover {
  background: color-mix(in oklab, var(--ui-primary) 7%, transparent);
}

.dy-hero-title {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 700;
  font-size: clamp(3rem, 9vw, 6rem);
  letter-spacing: normal;
  line-height: 0.94;
  color: var(--ui-text-highlighted);
  text-wrap: balance;
  font-variation-settings: var(--fvs-display);
}
.dy-hero-lead {
  margin: clamp(1.5rem, 3vw, 2.25rem) 0 0;
  max-width: 46ch;
  font-family: var(--font-sans);
  font-size: clamp(1.1rem, 1.7vw, 1.35rem);
  line-height: 1.45;
  color: var(--ui-text-muted);
  text-wrap: pretty;
}
.dy-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: clamp(2rem, 4vw, 2.75rem);
}

/* Colophon-style spec line: build-sheet facts with a short hairline rule. */
.dy-hero-specs {
  width: fit-content;
  margin: clamp(2.5rem, 5vw, 3.5rem) 0 0;
  padding-top: 0.9rem;
  padding-inline-end: clamp(2rem, 5vw, 4rem);
  border-top: 1px solid var(--ui-border);
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-muted);
}

/* centered ------------------------------------------------------------- */
.dy-hero[data-variant="centered"],
.dy-hero[data-variant="search"] {
  justify-items: center;
  text-align: center;
}
.dy-hero[data-variant="centered"] .dy-hero-copy,
.dy-hero[data-variant="search"] .dy-hero-copy {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.dy-hero[data-variant="centered"] .dy-hero-lead,
.dy-hero[data-variant="search"] .dy-hero-lead {
  max-width: 56ch;
}
.dy-hero[data-variant="centered"] .dy-hero-actions,
.dy-hero[data-variant="search"] .dy-hero-actions {
  justify-content: center;
}
.dy-hero[data-variant="centered"] .dy-hero-specs,
.dy-hero[data-variant="search"] .dy-hero-specs {
  padding-inline: clamp(1rem, 2.5vw, 2rem);
}

/* featured ------------------------------------------------------------- */
@media (min-width: 64rem) {
  .dy-hero[data-variant="featured"] {
    grid-template-columns: minmax(0, 34rem) minmax(0, 30rem);
    justify-content: space-between;
    column-gap: clamp(2.5rem, 6vw, 6rem);
  }
}
.dy-hero[data-variant="featured"] .dy-hero-title {
  font-size: clamp(2.75rem, 6.5vw, 4.5rem);
}
.dy-hero-figure {
  display: none;
  margin: 0;
  min-width: 0;
}
@media (min-width: 64rem) {
  .dy-hero-figure {
    display: block;
  }
}
.dy-hero-figure img {
  display: block;
  width: 100%;
  height: auto;
  border-radius: var(--radius-lg);
  border: 1px solid var(--ui-border);
  box-shadow: var(--shadow-lg);
}

/* Terminal card: CSS-only quickstart figure. Shares the code-block look
 * from main.css (border, elevated bg, mono) plus a window bar. */
.dy-hero-terminal {
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 18%, transparent)
    );
  border-radius: 10px;
  background: var(--ui-bg-elevated, white);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
}
.dy-hero-terminal-bar {
  display: flex;
  gap: 6px;
  padding: 0.7rem 1rem;
  border-bottom: 1px solid var(--ui-border);
}
.dy-hero-terminal-bar span {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--ui-bg-accented);
}
.dy-hero-terminal pre {
  margin: 0;
  padding: 1.1rem 1.25rem;
  font-family: var(--font-mono);
  font-size: 0.83rem;
  line-height: 1.45;
  overflow-x: auto;
  color: var(--ui-text);
}
.dy-hero-terminal-line {
  display: block;
}
.dy-hero-terminal-line:not([data-comment])::before {
  content: "$ ";
  color: var(--ui-primary);
}
.dy-hero-terminal-line[data-comment] {
  color: var(--ui-text-dimmed);
}

/* minimal ---------------------------------------------------------------- */
.dy-hero[data-variant="minimal"] {
  padding-block: var(--space-lg) var(--space-md);
}
.dy-hero[data-variant="minimal"] .dy-hero-eyebrow {
  margin-bottom: 0.9rem;
}
.dy-hero[data-variant="minimal"] .dy-hero-title {
  font-size: clamp(2rem, 4vw, 2.75rem);
  letter-spacing: normal;
  line-height: 1.05;
}
.dy-hero[data-variant="minimal"] .dy-hero-lead {
  margin-top: 1rem;
  font-size: 1.05rem;
}
.dy-hero[data-variant="minimal"] .dy-hero-actions {
  margin-top: 1.5rem;
}
.dy-hero[data-variant="minimal"] .dy-hero-specs {
  margin-top: 1.75rem;
}

/* search ------------------------------------------------------------------
 * The backend components render their compact header buttons; scale the
 * trigger up to a search-field-sized affordance. */
.dy-hero-search {
  width: min(100%, 34rem);
  margin-top: clamp(2rem, 4vw, 2.75rem);
}
.dy-hero-search :deep(button) {
  width: 100%;
  justify-content: flex-start;
  padding: 0.85rem 1.1rem;
  font-size: 1rem;
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-sm);
}
.dy-hero-search :deep(button [class*="ms-"]) {
  margin-left: auto;
}
.dy-hero[data-variant="search"] .dy-hero-actions :deep(button) {
  box-shadow: none;
}

/* column fit -------------------------------------------------------------
 * Sidebar nav mode only (see `inColumn`): the hero sits in the docs content
 * column, so it starts where a docs page title starts, sizes its type to the
 * column rather than the viewport, and leaves room for the body below to
 * show above the fold. Every rule is scoped to .dy-hero--column and declared
 * after the base rules, so the top-mode hero is untouched. */
.dy-hero--column {
  align-items: start;
  padding-block: 0.25rem var(--space-md);
}
/* A hero embedded in prose (after other content) keeps clear of it; only a
 * hero that opens the page starts flush with the docs title offset. */
.dy-hero--column[data-variant]:not(:first-child) {
  padding-top: var(--space-md);
}
/* The copy measures the column for the title size (cqi units). Size
 * containment needs an explicit width, otherwise a centered copy column
 * would shrink to nothing. */
.dy-hero--column .dy-hero-copy {
  container-type: inline-size;
  width: 100%;
}
.dy-hero--column .dy-hero-title {
  font-size: clamp(2.25rem, 9cqi, 4.5rem);
}
.dy-hero--column[data-variant="featured"] .dy-hero-title {
  font-size: clamp(2.25rem, 9.5cqi, 3.5rem);
  line-height: 1;
}
.dy-hero--column[data-variant="minimal"] .dy-hero-title {
  font-size: clamp(1.9rem, 6cqi, 2.75rem);
}
.dy-hero--column .dy-hero-lead {
  margin-top: 1.25rem;
  font-size: clamp(1.05rem, 1.3vw, 1.2rem);
}
.dy-hero--column .dy-hero-actions,
.dy-hero--column .dy-hero-search {
  margin-top: 1.75rem;
}
.dy-hero--column .dy-hero-specs {
  margin-top: 2rem;
}
.dy-hero--column[data-variant="minimal"] {
  padding-block: 0.25rem var(--space-md);
}

/* Featured: copy and figure share the column width. Flex wrapping (rather
 * than fixed grid tracks) drops the figure below the copy whenever the
 * column is too narrow for both, whatever the sidebar and column widths. */
@media (min-width: 64rem) {
  .dy-hero--column[data-variant="featured"] {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    column-gap: clamp(2rem, 3.5vw, 3.5rem);
    row-gap: var(--space-md);
  }
  .dy-hero--column[data-variant="featured"] .dy-hero-copy {
    flex: 1.6 1 24rem;
  }
  .dy-hero--column[data-variant="featured"] .dy-hero-figure {
    flex: 1 1 20rem;
    max-width: 40rem;
  }
}
</style>
