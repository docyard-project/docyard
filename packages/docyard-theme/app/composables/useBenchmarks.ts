import type { Ref } from "vue";

export interface BenchmarkStats {
  median: number | null;
  mean: number | null;
  stddev: number | null;
  min: number | null;
  max: number | null;
  rounds: number | null;
  iterations: number | null;
}

export interface BenchmarkSample {
  slug: string;
  run_id: string;
  version: string;
  py_version: string;
  torch_version: string;
  variant: string;
  ts: string;
  group: string | null;
  op: string | null;
  n: number | null;
  b: number | null;
  dtype: string | null;
  dist: string | null;
  stats: BenchmarkStats;
}

export interface Machine {
  slug: string;
  machine_type: string | null;
  cpu_brand: string | null;
  gpu_brand: string | null;
  ram_gb: number | null;
  run_count: number;
  latest_run: string | null;
  raw: Record<string, unknown>;
}

interface State {
  samples: Ref<BenchmarkSample[]>;
  machines: Ref<Machine[]>;
  loaded: Ref<boolean>;
  error: Ref<string | null>;
}

export function useBenchmarks() {
  const samples = useState<BenchmarkSample[]>("bench-samples", () => []);
  const machines = useState<Machine[]>("bench-machines", () => []);
  const loaded = useState<boolean>("bench-loaded", () => false);
  const error = useState<string | null>("bench-error", () => null);

  async function load() {
    if (loaded.value || !import.meta.client) return;
    loaded.value = true;
    try {
      const [s, m] = await Promise.all([
        $fetch<BenchmarkSample[]>("/benchmarks.json").catch((err) => {
          console.error("Failed to fetch benchmarks.json:", err);
          error.value = (err as Error).message;
          return [] as BenchmarkSample[];
        }),
        $fetch<Machine[]>("/machines.json").catch((err) => {
          console.error("Failed to fetch machines.json:", err);
          error.value = (err as Error).message;
          return [] as Machine[];
        }),
      ]);
      samples.value = Array.isArray(s) ? s : [];
      machines.value = Array.isArray(m) ? m : [];
    } catch {
      // unreachable: both inner $fetch calls have .catch handlers that resolve
    }
  }

  return { samples, machines, loaded, error, load } satisfies State & {
    load: () => Promise<void>;
  };
}

export function useBenchmarkSelection() {
  const selected = useState<string[]>("bench-selected-machines", () => []);
  function toggle(slug: string) {
    const i = selected.value.indexOf(slug);
    if (i >= 0) selected.value.splice(i, 1);
    else selected.value.push(slug);
  }
  function reset() {
    selected.value = [];
  }
  return { selected, toggle, reset };
}
