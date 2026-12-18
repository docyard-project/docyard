<template>
  <span class="cite">
    <template v-for="(key, i) in keys" :key="key">
      <span v-if="i > 0">, </span>
      <NuxtLink :to="href(key)" class="cite-link">{{ label(key, i) }}</NuxtLink>
    </template>
  </span>
</template>

<script setup lang="ts">
import {
  citationHref,
  DEFAULT_BIBLIOGRAPHY_PATH,
  formatInlineCite,
} from "~/utils/csl";

const props = defineProps<{ bib: string }>();

const keys = computed(() => props.bib.split(/[\s,]+/).filter(Boolean));

const { register, cited } = useCitations();
onMounted(() => register(keys.value));
if (import.meta.server) register(keys.value);

const appConfig = useAppConfig();
const csl = computed(() => appConfig.docyard.csl ?? null);
const bibliographyPath = computed(
  () => appConfig.docyard.bibliographyPath ?? "",
);

function href(key: string): string {
  return citationHref(bibliographyPath.value, key);
}

const { data: entries } = await useBibliography(DEFAULT_BIBLIOGRAPHY_PATH);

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
.cite-link {
  color: var(--ui-quaternary, currentColor);
  text-decoration: none;
}
.cite-link:hover {
  text-decoration: underline;
}
</style>
