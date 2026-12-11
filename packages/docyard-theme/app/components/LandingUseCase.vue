<script setup lang="ts">
defineProps<{
  index: string;
  domain: string;
  title: string;
  systems?: string;
  related?: { label: string; to: string }[];
}>();
</script>

<template>
  <article class="lu">
    <header class="lu-head">
      <div class="lu-meta">
        <span class="lu-domain"
          >U.{{ index }} &mdash; {{ domain.toUpperCase() }}</span
        >
        <span v-if="systems" class="lu-systems">{{ systems }}</span>
      </div>
      <h3 class="lu-title">
        {{ title }}
      </h3>
    </header>

    <div class="lu-prose">
      <slot name="prose" />
    </div>

    <div class="lu-code">
      <slot name="code" />
    </div>

    <footer v-if="related?.length" class="lu-related">
      <span class="lu-related-label">Related</span>
      <ul class="lu-related-list">
        <li v-for="r in related" :key="r.to">
          <NuxtLink :to="r.to">
            {{ r.label }}
            <span class="lu-related-glyph" aria-hidden="true">→</span>
          </NuxtLink>
        </li>
      </ul>
    </footer>
  </article>
</template>

<style scoped>
.lu {
  display: grid;
  /* minmax(0, …) lets a long code line scroll inside its <pre> instead of
   * widening the card (and the page) on narrow screens. */
  grid-template-columns: minmax(0, 1fr);
  gap: 1.25rem;
  padding: 1.75rem;
  border: 1px solid var(--ui-border);
  border-radius: 2px;
  background: var(--ui-bg-elevated, transparent);
  position: relative;
}

/* Vertical accent rule on the left edge: 64px of cobalt primary, reads
 * as a block-index tick. */
.lu::before {
  content: "";
  position: absolute;
  left: -1px;
  top: 0;
  width: 2px;
  height: 64px;
  background: var(--ui-primary);
}

@media (min-width: 980px) {
  .lu {
    grid-template-columns: minmax(0, 11fr) minmax(0, 14fr);
    column-gap: 2.5rem;
    row-gap: 1.25rem;
    align-items: start;
  }
  .lu-head {
    grid-column: 1;
  }
  .lu-prose {
    grid-column: 1;
  }
  .lu-related {
    grid-column: 1;
  }
  .lu-code {
    grid-column: 2;
    grid-row: 1 / span 3;
    align-self: stretch;
  }
}

.lu-head {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.lu-meta {
  display: flex;
  align-items: baseline;
  gap: 1.25rem;
  flex-wrap: wrap;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
}
.lu-domain {
  color: var(--ui-text);
  font-weight: 600;
}
.lu-systems {
  color: var(--ui-text-dimmed);
}
.lu-title {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: clamp(1.35rem, 2vw, 1.65rem);
  line-height: 1.15;
  margin: 0;
  color: var(--ui-text-highlighted);
  text-wrap: balance;
  font-variation-settings: var(--fvs-heading);
}

.lu-prose {
  font-family: var(--font-sans);
  font-size: 0.95rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
}
.lu-prose :deep(p) {
  margin: 0 0 0.8em;
}
.lu-prose :deep(p:last-child) {
  margin-bottom: 0;
}
.lu-prose :deep(code) {
  font-family: var(--font-mono);
  font-size: 0.86em;
  padding: 0.05em 0.32em;
  border: 1px solid color-mix(in oklab, currentColor 14%, transparent);
  color: var(--ui-text);
  border-radius: 1px;
}
.lu-prose :deep(a) {
  color: var(--ui-primary);
  text-decoration: underline;
  text-decoration-thickness: 1px;
  text-underline-offset: 3px;
}
.lu-prose :deep(a:hover) {
  text-decoration-thickness: 2px;
}

/* Code slot: wraps whatever <ProsePre> renders for the fenced
 * markdown block. Strip prose-pre's default margins so the pre sits
 * flush, then apply our own datasheet chrome. */
.lu-code :deep(pre) {
  margin: 0;
  padding: 1rem 1.15rem;
  font-family: var(--font-mono);
  font-size: 0.8rem;
  line-height: 1.45;
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 18%, transparent)
    );
  border-radius: 2px;
  background: var(--ui-bg-elevated, white);
  overflow-x: auto;
  tab-size: 4;
}
.lu-code :deep(pre code) {
  font-family: inherit;
  font-size: inherit;
  background: transparent;
  border: 0;
  padding: 0;
  color: var(--ui-text);
}
/* Shiki line wrappers. */
.lu-code :deep(.line) {
  display: block;
}

.lu-related {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.5rem;
  padding-top: 1rem;
  border-top: 1px dashed var(--ui-border);
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.72rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
}
.lu-related-label {
  color: var(--ui-text-highlighted);
  font-weight: 700;
  position: relative;
  padding-right: 1rem;
}
.lu-related-label::after {
  content: "";
  position: absolute;
  right: 0;
  top: 50%;
  width: 1px;
  height: 0.85em;
  transform: translateY(-50%);
  background: var(
    --ui-border-accented,
    color-mix(in oklab, currentColor 22%, transparent)
  );
}
.lu-related-list {
  display: flex;
  list-style: none;
  margin: 0;
  padding: 0;
  gap: 1.25rem;
  flex-wrap: wrap;
}
.lu-related-list a {
  color: var(--ui-text);
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
}
.lu-related-list a:hover {
  color: var(--ui-primary);
}
.lu-related-glyph {
  transition: transform 120ms ease;
}
.lu-related-list a:hover .lu-related-glyph {
  transform: translateX(2px);
}
</style>
