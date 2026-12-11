<script setup lang="ts">
const { machines, loaded, load } = useBenchmarks();
const { selected, reset } = useBenchmarkSelection();

onMounted(load);

interface MachineOption {
  label: string;
  value: string;
  description: string;
}

const options = computed<MachineOption[]>(() =>
  machines.value.map((m) => ({
    label: `${m.machine_type ?? "?"} · ${m.cpu_brand ?? "?"}`,
    value: m.slug,
    description: [m.gpu_brand, m.ram_gb ? `${m.ram_gb} GB RAM` : null]
      .filter(Boolean)
      .join(" · "),
  })),
);
</script>

<template>
  <div v-if="loaded && machines.length > 0" class="bench-picker">
    <div class="bench-picker-header">
      <span class="bench-picker-label">Compare machines</span>
      <UButton
        v-if="selected.length > 0"
        size="xs"
        color="neutral"
        variant="ghost"
        icon="i-lucide-x"
        @click="reset"
      >
        Clear ({{ selected.length }})
      </UButton>
    </div>
    <USelectMenu
      v-model="selected"
      :items="options"
      value-key="value"
      multiple
      placeholder="All machines"
      class="w-full"
    />
  </div>
</template>

<style scoped>
.bench-picker {
  margin-block: 1rem;
}
.bench-picker-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.375rem;
}
.bench-picker-label {
  font-size: 0.75rem;
  color: var(--ui-text-muted);
  text-transform: uppercase;
  font-weight: 600;
  letter-spacing: 0.06em;
}
</style>
