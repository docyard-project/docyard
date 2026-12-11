<template>
  <p v-if="bibError" class="bib-error">The references failed to load.</p>
  <section v-else-if="allEntries?.length" class="bibliography">
    <ul>
      <li
        v-for="{ entry, num, label } in numberedEntries"
        :id="`ref-${entry.key}`"
        :key="entry.key"
      >
        <span class="bib-key">{{ label }}</span>
        <CslEntry :entry="entry" :style-name="csl" :num="num" />
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import CslEntry from "./CslEntry.vue";

const props = withDefaults(
  defineProps<{
    path?: string;
  }>(),
  { path: "/references.bib" },
);

const appConfig = useAppConfig();
const csl = computed(() => appConfig.docyard.csl ?? null);

const { cited } = useCitations();
const { data: allEntries, error: bibError } = await useBibliography(props.path);

// For numbered styles (IEEE/Vancouver), entries cited in the document keep
// their inline citation number; uncited entries are numbered after them.
const numberedEntries = computed(() => {
  if (!allEntries.value) return [];
  const isNumbered = csl.value === "ieee" || csl.value === "vancouver";
  const citedMap = isNumbered
    ? new Map(cited.value.map((key, i) => [key, i + 1]))
    : new Map<string, number>();
  let next = (cited.value.length || 0) + 1;
  return allEntries.value.map((entry) => {
    const num = citedMap.get(entry.key) ?? next++;
    const label = isNumbered ? `[${num}]` : `[${entry.key}]`;
    return { entry, num, label };
  });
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
