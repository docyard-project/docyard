<script setup lang="ts">
import type { BenchmarkSample } from "../composables/useBenchmarks";
import type { Aggregator } from "../utils/format";
import { aggregate, formatSeconds } from "../utils/format";

const props = withDefaults(
  defineProps<{
    group: string;
    row: string; // param name for row keys (e.g. "n")
    col: string; // param name for column keys (e.g. "op")
    filter?: string; // JSON-encoded {dist: "uniform", dtype: "f32"}
    agg?: Aggregator;
    stat?: keyof BenchmarkSample["stats"];
    title?: string;
  }>(),
  {
    filter: "{}",
    agg: "median",
    stat: "median",
  },
);

const { samples, loaded, load, error } = useBenchmarks();
const { selected } = useBenchmarkSelection();
onMounted(load);

const filterObj = computed<Record<string, unknown>>(() => {
  try {
    return JSON.parse(props.filter);
  } catch {
    return {};
  }
});

function pick(s: BenchmarkSample, key: string): unknown {
  return (s as unknown as Record<string, unknown>)[key];
}

const filtered = computed(() => {
  const sel = selected.value;
  return samples.value.filter((s) => {
    if (s.group !== props.group) return false;
    if (sel.length > 0 && !sel.includes(s.slug)) return false;
    for (const [k, v] of Object.entries(filterObj.value)) {
      if (pick(s, k) !== v) return false;
    }
    return true;
  });
});

const rowKeys = computed(() => {
  const set = new Set<string | number>();
  for (const s of filtered.value) {
    const r = pick(s, props.row);
    if (r != null) set.add(r as string | number);
  }
  return Array.from(set).sort((a, b) => {
    if (typeof a === "number" && typeof b === "number") return a - b;
    return String(a).localeCompare(String(b));
  });
});

const colKeys = computed(() => {
  const set = new Set<string | number>();
  for (const s of filtered.value) {
    const c = pick(s, props.col);
    if (c != null) set.add(c as string | number);
  }
  return Array.from(set).sort((a, b) => String(a).localeCompare(String(b)));
});

const cellValue = (
  rowVal: string | number,
  colVal: string | number,
): number | null => {
  const values: number[] = [];
  for (const s of filtered.value) {
    if (pick(s, props.row) !== rowVal) continue;
    if (pick(s, props.col) !== colVal) continue;
    const v = s.stats?.[props.stat];
    if (typeof v === "number") values.push(v);
  }
  return aggregate(values, props.agg);
};
</script>

<template>
  <div class="bench-table">
    <h4 v-if="title" class="bench-table-title">
      {{ title }}
    </h4>
    <div v-if="!loaded" class="bench-empty">Loading…</div>
    <div v-else-if="error" class="bench-error">
      Failed to load benchmark data.
    </div>
    <div
      v-else-if="rowKeys.length === 0 || colKeys.length === 0"
      class="bench-empty"
    >
      No data for this view.
    </div>
    <div v-else class="bench-table-wrap">
      <table>
        <thead>
          <tr>
            <th>{{ row }}</th>
            <th v-for="c in colKeys" :key="String(c)">
              {{ c }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rowKeys" :key="String(r)">
            <td class="bench-row-key">
              {{ r }}
            </td>
            <td v-for="c in colKeys" :key="String(c)" class="bench-cell">
              {{ formatSeconds(cellValue(r, c)) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.bench-table {
  margin-block: 1.25rem;
  overflow-x: auto;
}
.bench-table-title {
  font-weight: 600;
  margin-bottom: 0.5rem;
}
.bench-empty {
  padding: 0.75rem;
  font-style: italic;
  color: var(--ui-text-muted);
}
.bench-error {
  padding: 0.75rem;
  font-style: italic;
  color: var(--ui-color-error-500, #c2410c);
}
.bench-table-wrap {
  width: 100%;
  overflow-x: auto;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}
th,
td {
  padding: 0.4rem 0.75rem;
  border-bottom: 1px solid var(--ui-border);
  text-align: right;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
}
th {
  font-family: var(--font-sans);
  font-weight: 600;
  text-align: left;
}
th:first-child,
.bench-row-key {
  text-align: left;
}
.bench-cell {
  white-space: nowrap;
}
</style>
