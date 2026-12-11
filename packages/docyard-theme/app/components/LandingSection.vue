<script setup lang="ts">
defineProps<{
  index: string;
  title: string;
  subtitle?: string;
  align?: "left" | "wide";
}>();
</script>

<template>
  <section class="ls">
    <header class="ls-head">
      <Eyebrow :label="index" tone="muted" />
      <h2 class="ls-title">
        {{ title }}
      </h2>
      <p v-if="subtitle" class="ls-subtitle">
        {{ subtitle }}
      </p>
      <div class="ls-rule" aria-hidden="true" />
    </header>

    <div class="ls-body" :class="`ls-body-${align ?? 'left'}`">
      <slot />
    </div>
  </section>
</template>

<style scoped>
.ls {
  padding-block: clamp(3rem, 6vw, 5.5rem);
  padding-inline: clamp(1rem, 4vw, 3rem);
  border-bottom: 1px solid var(--ui-border);
}

/* Directly under a page header, the header's margin is the gap above. */
.dy-page-header + .ls {
  padding-top: 0;
}

.ls-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.5rem;
  margin-bottom: clamp(2rem, 4vw, 3rem);
}
.ls-title {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: clamp(1.9rem, 3.6vw, 2.9rem);
  line-height: 1.05;
  margin: 0;
  color: var(--ui-text-highlighted);
  text-wrap: balance;
}
.ls-subtitle {
  margin: 0.4rem 0 0;
  font-family: var(--font-sans);
  font-size: 0.98rem;
  color: var(--ui-text-muted);
  max-width: 50em;
  line-height: 1.45;
}
.ls-rule {
  height: 0;
  border-top: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 22%, transparent)
    );
  margin-top: 1.5rem;
}

.ls-body-left {
  max-width: 100%;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.ls-body-wide {
  max-width: 100%;
}

/* "Full decision tree →" / "Transport reference →" inline links
 * that sit below a chooser table. Styled as a small mono pill so they
 * read as a follow-through action rather than inline prose. */
.ls-body :deep(.lc-link) {
  display: inline-flex;
  align-items: center;
  gap: 0.35em;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.72rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-primary);
  text-decoration: none;
  transition: opacity 120ms ease;
}
.ls-body :deep(.lc-link):hover {
  opacity: 0.72;
}
</style>
