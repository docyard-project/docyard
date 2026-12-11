export function formatSeconds(s: number | null | undefined): string {
  if (s == null || Number.isNaN(s)) return "";
  if (s < 1e-6) return `${(s * 1e9).toFixed(0)} ns`;
  if (s < 1e-3) return `${(s * 1e6).toFixed(1)} µs`;
  if (s < 1) return `${(s * 1e3).toFixed(2)} ms`;
  return `${s.toFixed(2)} s`;
}

export function parseRunTimestamp(ts: string): Date | null {
  const m = /^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})Z$/.exec(ts);
  if (!m) return null;
  const [, y, mo, d, h, mi, se] = m as unknown as [
    string,
    string,
    string,
    string,
    string,
    string,
    string,
  ];
  return new Date(Date.UTC(+y, +mo - 1, +d, +h, +mi, +se));
}

export function median(values: number[]): number | null {
  const xs = values.filter((v) => typeof v === "number" && !Number.isNaN(v));
  if (xs.length === 0) return null;
  xs.sort((a, b) => a - b);
  const mid = xs.length >> 1;
  return xs.length % 2 ? xs[mid]! : (xs[mid - 1]! + xs[mid]!) / 2;
}

export function mean(values: number[]): number | null {
  const xs = values.filter((v) => typeof v === "number" && !Number.isNaN(v));
  if (xs.length === 0) return null;
  let total = 0;
  for (const x of xs) total += x;
  return total / xs.length;
}

export type Aggregator = "median" | "mean" | "min" | "max";

export function aggregate(values: number[], how: Aggregator): number | null {
  const xs = values.filter((v) => typeof v === "number" && !Number.isNaN(v));
  if (xs.length === 0) return null;
  switch (how) {
    case "median":
      return median(xs);
    case "mean":
      return mean(xs);
    case "min":
      return Math.min(...xs);
    case "max":
      return Math.max(...xs);
  }
}
