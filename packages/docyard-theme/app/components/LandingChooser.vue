<script setup lang="ts">
interface Row {
  have: string;
  use: string;
  why: string;
}
defineProps<{ rows: Row[] }>();
</script>

<template>
  <div class="lc">
    <div class="lc-head">
      <span>WHAT YOU HAVE</span>
      <span>USE</span>
      <span>WHY</span>
    </div>
    <div v-for="(row, i) in rows" :key="i" class="lc-row">
      <span class="lc-have">{{ row.have }}</span>
      <span class="lc-use">{{ row.use }}</span>
      <span class="lc-why">{{ row.why }}</span>
    </div>
  </div>
</template>

<style scoped>
.lc {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.85rem;
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 22%, transparent)
    );
  border-radius: 2px;
  overflow: hidden;
}

.lc-head {
  display: grid;
  grid-template-columns: 1.4fr 1fr 1.4fr;
  gap: 0;
  padding: 0.65rem 1rem;
  background: color-mix(
    in oklab,
    var(--ui-bg-muted, transparent) 60%,
    transparent
  );
  border-bottom: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 22%, transparent)
    );
  font-size: 0.6875rem;
  color: var(--ui-text-dimmed);
  text-transform: uppercase;
  font-weight: 700;
  letter-spacing: 0.12em;
}
@media (max-width: 760px) {
  .lc-head {
    display: none;
  }
}

.lc-row {
  display: grid;
  grid-template-columns: 1.4fr 1fr 1.4fr;
  gap: 1.25rem;
  padding: 1rem;
  border-bottom: 1px solid var(--ui-border);
  font-size: 0.82rem;
}
.lc-row:last-child {
  border-bottom: 0;
}
@media (max-width: 760px) {
  .lc-row {
    grid-template-columns: minmax(0, 1fr);
    gap: 0.4rem;
  }
}

.lc-have {
  color: var(--ui-text-muted);
}
.lc-use {
  color: var(--ui-primary);
  font-weight: 600;
}
.lc-why {
  color: var(--ui-text-muted);
}

.lc :deep(code) {
  background: transparent;
  border: 0;
  padding: 0;
  font-family: var(--font-mono);
  color: inherit;
}
</style>
