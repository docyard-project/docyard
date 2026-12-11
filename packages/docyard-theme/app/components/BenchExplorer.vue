<script setup lang="ts">
// Convenience wrapper used at the top of the benchmarks page. Renders the
// summary and the machine picker; descendants of the benchmarks page
// (BenchTable, BenchChart) read the same useBenchmarks / useBenchmarkSelection
// state, so a single picker drives every chart on the page.
</script>

<template>
  <div class="bench-explorer">
    <BenchSummary />
    <BenchMachinePicker />
  </div>
</template>

<style scoped>
.bench-explorer {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
</style>
