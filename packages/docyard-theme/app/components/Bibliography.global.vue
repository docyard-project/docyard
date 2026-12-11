<template>
  <p v-if="bibError" class="bib-error">The references failed to load.</p>
  <section v-else-if="entries.length" class="bibliography">
    <h2 v-if="title">{{ title }}</h2>
    <ul>
      <li
        v-for="{ entry, num, label } in entries"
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
    title?: string;
  }>(),
  { path: "/references.bib", title: "References" },
);

const appConfig = useAppConfig();
const csl = computed(() => appConfig.docyard.csl ?? null);

const { cited } = useCitations();
const { data: allEntries, error: bibError } = await useBibliography(props.path);

const entries = computed(() => {
  if (!allEntries.value) return [];
  const keys = cited.value;
  if (!keys.length) return [];
  return keys
    .map((key, idx) => {
      const entry = allEntries.value!.find((e) => e.key === key);
      if (!entry) return null;
      const num = idx + 1;
      const label =
        csl.value === "ieee" || csl.value === "vancouver"
          ? `[${num}]`
          : `[${entry.key}]`;
      return { entry, num, label };
    })
    .filter((x): x is NonNullable<typeof x> => x !== null);
});
</script>

<style scoped>
.bib-error {
  color: var(--ui-color-error-500, #c2410c);
  font-style: italic;
}
.bibliography {
  margin-top: 2rem;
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
  /* Same quaternary accent as inline DocyardCite links, so the entry a
   * citation points at is recognizably part of the same system. */
  color: var(--ui-quaternary);
}
</style>
