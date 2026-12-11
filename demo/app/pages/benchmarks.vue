<script setup lang="ts">
definePageMeta({ layout: "docs" });
</script>

<template>
  <div class="benchmarks-page dy-column dy-column--wide">
    <DocsPageHeader title="Benchmarks">
      <template #meta>
        <p class="benchmarks-lead">
          Demonstrates <code>BenchExplorer</code>, <code>BenchChart</code>, and
          <code>BenchTable</code> against fixture data in
          <code>public/benchmarks.json</code> and
          <code>public/machines.json</code>.
        </p>
      </template>
    </DocsPageHeader>

    <BenchExplorer />

    <BenchChart
      title="Matmul latency by size and dtype"
      group="matmul"
      x="n"
      y="median"
      series="dtype"
    />

    <BenchTable
      title="Median matmul latency (s)"
      group="matmul"
      row="n"
      col="dtype"
      stat="median"
      agg="median"
    />
  </div>
</template>

<style scoped>
.benchmarks-page {
  padding-bottom: 1.5rem;
}
/* The page header's margin is the gap above the first block. */
.benchmarks-page > :deep(.dy-page-header + *),
.benchmarks-page > :deep(.dy-page-header + * > :first-child) {
  margin-top: 0;
  padding-top: 0;
}
.benchmarks-lead {
  margin: 0;
  max-width: var(--dy-measure);
  color: var(--ui-text-muted);
}
</style>
