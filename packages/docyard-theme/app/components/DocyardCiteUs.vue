<script setup lang="ts">
import { formatBibEntry } from "../utils/csl";
import { toBibtex, toRis } from "../utils/citationExport";
import { parseBibTeX, type BibEntry } from "../composables/useBibliography";

// Mirrors BibEntry (the shape the real BibTeX parser and CSL formatters
// already agree on) rather than redeclaring its fields, so the structured
// path can't silently drift from what formatBibEntry()/toBibtex()/toRis()
// actually read.
export type StructuredCitation = Omit<BibEntry, "type"> & { type?: string };

// Exactly one of the two forms — a discriminated union, not two independent
// optional fields, so "both present" and "neither present" aren't valid
// states at the type level.
export type Citation =
  | { bibtex: string; structured?: never }
  | { bibtex?: never; structured: StructuredCitation };

const props = defineProps<{ citation: Citation }>();
const appConfig = useAppConfig();

// Reuses the same brace-aware, LaTeX-accent-aware parser as @key prose
// citations (useBibliography.ts) rather than a partial reimplementation —
// a single pasted entry is just the one-entry case of that parser's input.
const entry = computed<BibEntry | undefined>(() => {
  if (props.citation.bibtex) return parseBibTeX(props.citation.bibtex)[0];
  const s = props.citation.structured;
  if (!s) return undefined;
  return { ...s, type: s.type ?? "misc" };
});

const copyText = computed(() =>
  entry.value ? formatBibEntry(entry.value, appConfig.docyard?.csl, 1) : "",
);

function download(filename: string, contents: string) {
  const blob = new Blob([contents], { type: "text/plain" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

function downloadBibtex() {
  if (!entry.value) return;
  const text = props.citation.bibtex ?? toBibtex(entry.value);
  download(`${entry.value.key}.bib`, text);
}

function downloadRis() {
  if (!entry.value) return;
  download(`${entry.value.key}.ris`, toRis(entry.value));
}

// The Clipboard API is only available in secure contexts (HTTPS/localhost),
// so navigator.clipboard can be undefined — guard it, and log a rejection
// (permission denial, unfocused document) instead of failing silently.
function copyToClipboard() {
  if (typeof navigator === "undefined" || !navigator.clipboard) return;
  if (!copyText.value) return;
  navigator.clipboard
    .writeText(copyText.value)
    .catch((err: unknown) => console.error("Failed to copy citation", err));
}
</script>

<template>
  <section v-if="entry" class="cite-us">
    <Eyebrow as="h2" label="Cite us" />
    <pre class="cite-text"><code>{{ copyText }}</code></pre>
    <div class="cite-actions">
      <UButton
        label="Copy citation"
        variant="outline"
        @click="copyToClipboard"
      />
      <UButton
        label="Download BibTeX"
        variant="outline"
        @click="downloadBibtex"
      />
      <UButton label="Download RIS" variant="outline" @click="downloadRis" />
    </div>
  </section>
</template>

<style scoped>
.cite-us {
  padding-block: clamp(2rem, 4vw, 3rem);
  border-top: 1px solid var(--ui-border);
}
/* Directly under a page header, the header's own rule already separates. */
.dy-page-header + .cite-us {
  padding-top: 0;
  border-top: 0;
}
.cite-text {
  margin: 1rem 0 1.25rem;
  padding: 1rem 1.15rem;
  font-family: var(--font-mono);
  font-size: 0.85rem;
  line-height: 1.45;
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 18%, transparent)
    );
  border-radius: 2px;
  background: var(--ui-bg-elevated, transparent);
  white-space: pre-wrap;
}
.cite-actions {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
}
</style>
