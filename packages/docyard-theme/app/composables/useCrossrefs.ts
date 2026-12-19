import { collectCrossrefs, type CrossrefEntry } from "../utils/crossrefIndex";

const CROSSREF_KEY = "docyard:crossref-index";

type CrossrefIndex = Record<string, CrossrefEntry>;

// Build the cross-reference index across the whole content collection:
// `id -> { kind, number, path }`, with per-page, per-kind numbering assigned in
// document order. This is the single numbering authority for both labeled
// floats and `@fig-`/`@tbl-`/`@eq-`/`@sec-`/`@lst-` references.
async function buildCrossrefIndex(): Promise<CrossrefIndex> {
  const docs = await queryCollection("content").all();
  const map: CrossrefIndex = {};
  for (const doc of docs) {
    collectCrossrefs(
      (doc as { body?: { value?: unknown } }).body?.value,
      {},
      (doc as { path?: string }).path ?? "",
      map,
    );
  }
  return map;
}

/**
 * Reactive accessor for the cross-reference index. **Synchronous** by design —
 * call it without `await` so the Markdown float/reference components
 * (DocyardFigure / DocyardCrossRef / DocyardEquation) do NOT become async
 * (`<script setup>` top-level await) components. An async float component
 * suspends inside MDCRenderer's slot during client hydration and produces a
 * hydration mismatch. Pages must `await prefetchCrossrefs()` in their setup so
 * the underlying `useAsyncData` is already resolved and `data.value` is
 * populated synchronously here, on both server and client.
 */
export function useCrossrefs() {
  const { data } = useAsyncData(CROSSREF_KEY, buildCrossrefIndex);

  // Read data.value inside the accessors (not captured once) so the index
  // stays reactive across hydration and HMR updates.
  return {
    index: computed(() => data.value ?? {}),
    resolve: (id: string): CrossrefEntry | undefined => data.value?.[id],
  };
}

/**
 * Prefetch the cross-reference index inside a page's Suspense boundary. Await
 * this in page setup before the content body renders, so the (synchronous)
 * `useCrossrefs()` accessor used by Markdown components reads a resolved index
 * instead of triggering a late async fetch that mismatches on hydration.
 */
export async function prefetchCrossrefs(): Promise<void> {
  await useAsyncData(CROSSREF_KEY, buildCrossrefIndex);
}
