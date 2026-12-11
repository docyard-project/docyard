<template>
  <!-- eslint-disable-next-line vue/no-v-html -->
  <span class="bib-body" v-html="rendered" />
</template>

<script setup lang="ts">
import type { BibEntry } from "../composables/useBibliography";
import type { CslStyle } from "../utils/csl";
import { formatBibEntry } from "../utils/csl";

const props = defineProps<{
  entry: BibEntry;
  styleName: CslStyle | null;
  num: number;
}>();

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

const rendered = computed(() => {
  const text = formatBibEntry(props.entry, props.styleName, props.num);
  // HTML-escape first so BibTeX field values cannot inject markup.
  // Then layer in known-safe markup: italic spans and https-only links.
  return escapeHtml(text)
    .replace(/\*([^*]+)\*/g, "<em>$1</em>")
    .replace(
      /(https?:\/\/[^\s<&]+(?:&amp;[^\s<&]*)*)/g,
      '<a href="$1" target="_blank" rel="noopener">$1</a>',
    )
    .replace(
      /doi:(10\.[^\s<&]+(?:&amp;[^\s<&]*)*)/g,
      'doi:<a href="https://doi.org/$1" target="_blank" rel="noopener">$1</a>',
    );
});
</script>

<style scoped>
.bib-body {
  line-height: 1.45;
}
</style>
