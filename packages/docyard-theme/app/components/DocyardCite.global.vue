<template>
  <span class="cite">
    <template v-for="(key, i) in keys" :key="key">
      <span v-if="i > 0">, </span>
      <NuxtLink v-if="href(key)" :to="href(key)!" class="cite-link">{{
        label(key, i)
      }}</NuxtLink>
      <span v-else class="cite-label">{{ label(key, i) }}</span>
    </template>
  </span>
</template>

<script setup lang="ts">
import {
  citationHref,
  DEFAULT_BIBLIOGRAPHY_PATH,
  formatInlineCite,
  listedCitationKeys,
} from "~/utils/csl";

const props = defineProps<{ bib: string }>();

const keys = computed(() => props.bib.split(/[\s,]+/).filter(Boolean));

const { register, cited, blockPaths } = useCitations();
onMounted(() => register(keys.value));
if (import.meta.server) register(keys.value);

const appConfig = useAppConfig();
const csl = computed(() => appConfig.docyard.csl ?? null);
const bibliographyPath = computed(
  () => appConfig.docyard.bibliographyPath ?? "",
);

// The default bibliography, for the labels, and the files the page's
// bibliography blocks read (the same requests as the blocks themselves),
// for the keys they list. Every request starts before the only await, so
// each useBibliography runs in the component's context.
const [{ data: entries }, ...blocks] = await Promise.all([
  useBibliography(DEFAULT_BIBLIOGRAPHY_PATH),
  ...blockPaths.value.map((path) => useBibliography(path)),
]);
const listed = computed(() =>
  listedCitationKeys(blocks.map((block) => block.data.value)),
);

// No link when nothing lists the entry: no references page, and no
// bibliography block on this page that holds the key.
function href(key: string): string | null {
  return citationHref(bibliographyPath.value, key, listed.value.has(key));
}

function label(key: string, _i: number): string {
  if (!csl.value) return `[${key}]`;
  const entry = entries.value?.find((e) => e.key === key);
  if (!entry) return `[${key}]`;
  const num = cited.value.indexOf(key) + 1;
  return formatInlineCite(entry, csl.value, num);
}
</script>

<style scoped>
.cite {
  font-size: 0.85em;
  vertical-align: super;
  line-height: 0;
}
/* Citations wear the quaternary accent, the bibliography's ramp (see the
 * ramp-role map in main.css). */
.cite-link,
.cite-label {
  color: var(--ui-quaternary, currentColor);
  text-decoration: none;
}
.cite-link:hover {
  text-decoration: underline;
}
</style>
