<script setup lang="ts">
import { parseRunTimestamp } from "../utils/format";

const { samples, machines, loaded, load, error } = useBenchmarks();
onMounted(load);

const stats = computed(() => {
  const runIds = new Set(samples.value.map((s) => s.run_id));
  const versions = new Set(samples.value.map((s) => s.version));
  const latest = machines.value
    .map((m) => m.latest_run)
    .filter((t): t is string => Boolean(t))
    .sort()
    .at(-1);
  const latestDate = latest ? parseRunTimestamp(latest) : null;
  return {
    machines: machines.value.length,
    runs: runIds.size,
    samples: samples.value.length,
    versions: versions.size,
    latest:
      latestDate && !isNaN(latestDate.getTime())
        ? latestDate.toISOString().slice(0, 10)
        : null,
  };
});
</script>

<template>
  <div class="bench-summary">
    <UAlert
      v-if="error"
      icon="i-lucide-circle-x"
      color="error"
      variant="subtle"
      title="Failed to load benchmark data"
      :description="error"
    />
    <UAlert
      v-else-if="loaded && machines.length === 0"
      icon="i-lucide-flask-conical"
      color="info"
      variant="subtle"
      title="No benchmark contributions yet"
      description="Run the suite on your hardware and open a PR. See Contributing below."
    />
    <UCard v-else-if="loaded">
      <div class="grid grid-cols-2 md:grid-cols-5 gap-4">
        <div class="bench-stat">
          <div class="bench-stat-value">
            {{ stats.machines }}
          </div>
          <div class="bench-stat-label">machines</div>
        </div>
        <div class="bench-stat">
          <div class="bench-stat-value">
            {{ stats.runs }}
          </div>
          <div class="bench-stat-label">runs</div>
        </div>
        <div class="bench-stat">
          <div class="bench-stat-value">
            {{ stats.samples }}
          </div>
          <div class="bench-stat-label">samples</div>
        </div>
        <div class="bench-stat">
          <div class="bench-stat-value">
            {{ stats.versions }}
          </div>
          <div class="bench-stat-label">versions</div>
        </div>
        <div class="bench-stat">
          <div class="bench-stat-value bench-stat-value-mono">
            {{ stats.latest ?? "—" }}
          </div>
          <div class="bench-stat-label">latest run</div>
        </div>
      </div>
    </UCard>
  </div>
</template>

<style scoped>
.bench-summary {
  margin-block: 1.5rem;
}
.bench-stat {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
}
.bench-stat-value {
  font-size: 1.5rem;
  font-weight: 600;
  line-height: 1.1;
}
.bench-stat-value-mono {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 1rem;
}
.bench-stat-label {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  text-transform: uppercase;
  font-weight: 600;
  letter-spacing: 0.06em;
}
</style>
