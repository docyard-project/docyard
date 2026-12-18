<template>
  <p v-if="bibError" class="bib-error">The references failed to load.</p>
  <section v-else-if="allEntries?.length" class="bibliography">
    <ul>
      <li
        v-for="{ entry, label } in numberedEntries"
        :id="`ref-${entry.key}`"
        :key="entry.key"
      >
        <span class="bib-key">{{ label }}</span>
        <CslEntry :entry="entry" :style-name="csl" />
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { DEFAULT_BIBLIOGRAPHY_PATH, isNumberedCslStyle } from "../utils/csl";
import CslEntry from "./CslEntry.vue";

const props = withDefaults(
  defineProps<{
    path?: string;
  }>(),
  { path: DEFAULT_BIBLIOGRAPHY_PATH },
);

const appConfig = useAppConfig();
const csl = computed(() => appConfig.docyard.csl ?? null);

const { cited } = useCitations();
const { data: allEntries, error: bibError } = await useBibliography(props.path);

// For numbered styles (IEEE/Vancouver), entries cited in the document keep
// their inline citation number; uncited entries are numbered after them.
// Other styles label each entry with its key.
const numberedEntries = computed(() => {
  if (!allEntries.value) return [];
  if (!isNumberedCslStyle(csl.value)) {
    return allEntries.value.map((entry) => ({
      entry,
      label: `[${entry.key}]`,
    }));
  }
  const citedMap = new Map(cited.value.map((key, i) => [key, i + 1]));
  let next = cited.value.length + 1;
  return allEntries.value.map((entry) => ({
    entry,
    label: `[${citedMap.get(entry.key) ?? next++}]`,
  }));
});
</script>

<style scoped>
.bib-error {
  color: var(--ui-color-error-500, #c2410c);
  font-style: italic;
}
.bibliography ul {
  list-style: none;
  padding: 0;
}
.bibliography li {
  display: flex;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
  font-size: 0.9em;
}
.bib-key {
  flex-shrink: 0;
  font-weight: 600;
  min-width: 8rem;
  /* Same quaternary accent as inline DocyardCite links (see Bibliography). */
  color: var(--ui-quaternary);
}
</style>
