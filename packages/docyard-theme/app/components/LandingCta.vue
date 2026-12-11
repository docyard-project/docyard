<script setup lang="ts">
defineProps<{
  command?: string;
  links?: { label: string; href: string; external?: boolean }[];
  specs?: { key: string; value: string }[];
}>();
</script>

<template>
  <section class="cta">
    <div class="cta-eyebrow"><Eyebrow label="INSTALL" tone="muted" /></div>
    <div class="cta-row">
      <pre
        class="cta-code"
      ><code>{{ command ?? '$ pip install mypackage' }}</code></pre>
      <div v-if="links?.length" class="cta-actions">
        <NuxtLink
          v-for="(link, i) in links"
          :key="i"
          :class="[
            'cta-btn',
            i === 0 ? 'cta-btn-primary' : 'cta-btn-secondary',
          ]"
          :to="link.href"
          :target="link.external ? '_blank' : undefined"
          :rel="link.external ? 'noopener' : undefined"
        >
          {{ link.label }}
        </NuxtLink>
      </div>
    </div>
    <p v-if="specs?.length" class="cta-spec">
      <span v-for="(spec, i) in specs" :key="i">
        <span class="cta-spec-k">{{ spec.key }}</span> {{ spec.value }}
      </span>
    </p>
  </section>
</template>

<style scoped>
.cta {
  padding-block: clamp(3rem, 6vw, 5rem);
  padding-inline: clamp(1rem, 4vw, 3rem);
  border-bottom: 1px solid var(--ui-border);
}
.cta-eyebrow {
  margin: 0 0 1.5rem 0;
}

.cta-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1rem;
  align-items: stretch;
}
@media (min-width: 860px) {
  .cta-row {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 2rem;
  }
}

.cta-code {
  margin: 0;
  padding: 1.1rem 1.2rem;
  font-family: var(--font-mono);
  font-size: 1.1rem;
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 22%, transparent)
    );
  border-radius: 2px;
  background: color-mix(
    in oklab,
    var(--ui-bg-muted, transparent) 50%,
    transparent
  );
  color: var(--ui-text);
}

.cta-actions {
  display: flex;
  gap: 0.6rem;
  flex-wrap: wrap;
}
.cta-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.1rem;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.72rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  text-decoration: none;
  border: 1px solid transparent;
  transition:
    background 120ms ease,
    color 120ms ease,
    border-color 120ms ease;
}
.cta-btn-primary {
  background: var(--ui-primary);
  color: white;
  border-color: var(--ui-primary);
}
.cta-btn-primary:hover {
  background: var(--color-primary-600);
  border-color: var(--color-primary-600);
}
.cta-btn-secondary {
  background: transparent;
  color: var(--ui-text);
  border-color: var(
    --ui-border-accented,
    color-mix(in oklab, currentColor 22%, transparent)
  );
}
.cta-btn-secondary:hover {
  border-color: var(--ui-primary);
  color: var(--ui-primary);
}

.cta-spec {
  margin: 1.5rem 0 0 0;
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 2.5rem;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.7rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-muted);
}
.cta-spec-k {
  color: var(--ui-text-dimmed);
  margin-right: 0.6em;
}
</style>
