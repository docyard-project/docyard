<script setup lang="ts">
import * as echarts from "echarts/core";
import { BarChart, LineChart } from "echarts/charts";
import {
  DataZoomComponent,
  GridComponent,
  LegendComponent,
  TitleComponent,
  TooltipComponent,
} from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import type { BenchmarkSample } from "../composables/useBenchmarks";
import { formatSeconds } from "../utils/format";

echarts.use([
  CanvasRenderer,
  LineChart,
  BarChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  TitleComponent,
]);

const props = withDefaults(
  defineProps<{
    group: string;
    x: string; // param name for x-axis (e.g. "n")
    y?: keyof BenchmarkSample["stats"];
    series?: string; // param name to split into distinct series
    filter?: string; // JSON-encoded extra filters
    scale?: "log" | "linear";
    xScale?: "log" | "linear";
    title?: string;
    kind?: "line" | "bar";
  }>(),
  {
    y: "median",
    filter: "{}",
    scale: "log",
    xScale: "log",
    kind: "line",
  },
);

const { samples, loaded, load, error } = useBenchmarks();
const { selected } = useBenchmarkSelection();
const colorMode = useColorMode();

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

const matchingSamples = computed(() => {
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

const option = computed(() => {
  const data = matchingSamples.value;
  const groups = new Map<string, [number, number][]>();
  for (const s of data) {
    const xVal = pick(s, props.x);
    const yVal = s.stats?.[props.y];
    if (xVal == null || yVal == null) continue;
    const seriesName = props.series
      ? String(pick(s, props.series) ?? "all")
      : "all";
    if (!groups.has(seriesName)) groups.set(seriesName, []);
    groups.get(seriesName)!.push([Number(xVal), Number(yVal)]);
  }
  for (const points of groups.values()) {
    points.sort((a, b) => a[0] - b[0]);
  }
  const dark = colorMode.value === "dark";
  const seriesArr = Array.from(groups.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([name, points]) => ({
      name,
      type: props.kind,
      data: points,
      showSymbol: true,
      symbolSize: 6,
      smooth: false,
    }));
  return {
    backgroundColor: "transparent",
    grid: { left: 64, right: 20, top: 36, bottom: 48, containLabel: true },
    tooltip: {
      trigger: "axis",
      backgroundColor: dark ? "#0f172a" : "#ffffff",
      borderColor: dark ? "#1e293b" : "#e2e8f0",
      textStyle: { color: dark ? "#f1f5f9" : "#0f172a" },
      formatter: (
        params: { seriesName: string; value: [number, number] }[],
      ) => {
        if (!Array.isArray(params) || params.length === 0) return "";
        const head = `${props.x}=${params[0]!.value[0]}`;
        const lines = params.map(
          (p) => `${p.seriesName}: ${formatSeconds(p.value[1])}`,
        );
        return [head, ...lines].join("<br/>");
      },
    },
    legend: {
      type: "scroll",
      top: 0,
      textStyle: { color: dark ? "#cbd5e1" : "#334155" },
    },
    xAxis: {
      type: props.xScale,
      name: props.x,
      nameLocation: "middle",
      nameGap: 26,
      axisLine: { lineStyle: { color: dark ? "#475569" : "#94a3b8" } },
      axisLabel: { color: dark ? "#cbd5e1" : "#334155" },
      splitLine: { lineStyle: { color: dark ? "#1e293b" : "#e2e8f0" } },
    },
    yAxis: {
      type: props.scale,
      name: `${props.y} (s)`,
      nameLocation: "middle",
      nameGap: 56,
      axisLine: { lineStyle: { color: dark ? "#475569" : "#94a3b8" } },
      axisLabel: {
        color: dark ? "#cbd5e1" : "#334155",
        formatter: (v: number) => formatSeconds(v),
      },
      splitLine: { lineStyle: { color: dark ? "#1e293b" : "#e2e8f0" } },
    },
    series: seriesArr,
  };
});

const container = ref<HTMLElement | null>(null);
let chart: echarts.ECharts | null = null;

function ensureChart() {
  if (!container.value) return;
  if (matchingSamples.value.length === 0) {
    if (chart) {
      chart.dispose();
      chart = null;
    }
    return;
  }
  if (!chart) {
    // ECharts reads an unlaid-out container (display:none, or not yet sized)
    // as its CSS width, so `width: 100%` becomes a fixed 100px plot. Wait
    // until the container has a real width; the resize observer below calls
    // back here once it does.
    if (container.value.clientWidth === 0) return;
    chart = echarts.init(container.value);
  }
  chart.setOption(option.value, true);
}

// Post-flush, so the v-show on the container has been applied by the time
// ensureChart measures it and creates the chart.
watch([loaded, option], ensureChart, { flush: "post" });

// Follow the container's own size, not just the window: the column can change
// width without a window resize (sidebar collapse, layout changes, fonts
// loading). The observer attaches through a watch on the template ref rather
// than in onMounted, because the client-only wrapper mounts this component
// before its template renders, so the ref is still empty in onMounted.
let observer: ResizeObserver | null = null;

watch(
  container,
  (el, _old, onCleanup) => {
    if (!el) return;
    observer = new ResizeObserver(() => {
      if (chart) chart.resize();
      else ensureChart();
    });
    observer.observe(el);
    ensureChart();
    onCleanup(() => {
      observer?.disconnect();
      observer = null;
    });
  },
  { flush: "post", immediate: true },
);

onBeforeUnmount(() => {
  observer?.disconnect();
  observer = null;
  chart?.dispose();
  chart = null;
});
</script>

<template>
  <div class="bench-chart">
    <h4 v-if="title" class="bench-chart-title">
      {{ title }}
    </h4>
    <div v-if="!loaded" class="bench-empty">Loading…</div>
    <div v-else-if="error" class="bench-error">
      Failed to load benchmark data.
    </div>
    <div v-else-if="matchingSamples.length === 0" class="bench-empty">
      No data for this view.
    </div>
    <div
      v-show="matchingSamples.length > 0"
      ref="container"
      class="bench-chart-canvas"
    />
  </div>
</template>

<style scoped>
.bench-chart {
  margin-block: 1.5rem;
}
.bench-chart-title {
  font-weight: 600;
  margin-bottom: 0.5rem;
}
.bench-chart-canvas {
  width: 100%;
  height: 360px;
}
.bench-empty {
  padding: 1rem;
  color: var(--ui-text-muted);
  font-style: italic;
}
.bench-error {
  padding: 1rem;
  color: var(--ui-color-error-500, #c2410c);
  font-style: italic;
}
</style>
