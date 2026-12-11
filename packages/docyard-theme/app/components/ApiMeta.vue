<script setup lang="ts">
import type { DocyardFileMeta, DocyardItem } from "../types/docyard-api";
import { kindLabel, sourceRef, visibilityLabel } from "../utils/apiLabels";

// The facts about the page's subject: its kind and modifiers, version,
// feature gates, and where its source lives.
const props = defineProps<{
  file: DocyardFileMeta;
  /** The item the page is about; the API's root on the index. */
  item: DocyardItem;
  /** True on the index page, which also shows the API's version. */
  index?: boolean;
  /** The item is an OpenAPI webhook. */
  webhook?: boolean;
}>();

const source = computed(() => sourceRef(props.item));
const visibility = computed(() => visibilityLabel(props.item.visibility));
</script>

<template>
  <div class="api-meta">
    <ApiBadge
      :label="kindLabel(item.kind, item.subkind, webhook)"
      tone="primary"
    />
    <ApiBadge
      v-if="webhook && item.subkind"
      :label="item.subkind.toUpperCase()"
    />
    <ApiBadge v-if="item.deprecated" label="deprecated" tone="warning" />
    <ApiBadge v-for="m in item.modifiers" :key="m" :label="m" />
    <ApiBadge v-if="visibility" :label="visibility" tone="muted" />
    <ApiBadge v-if="item.synthesized" label="generated" tone="muted" />
    <ApiBadge
      v-for="f in item.features"
      :key="f"
      :label="`feature: ${f}`"
      tone="muted"
    />
    <span v-if="index && file.version" class="api-meta-text">
      Version {{ file.version }}
    </span>
    <span v-if="item.since" class="api-meta-text">Since {{ item.since }}</span>
    <a
      v-if="source?.url"
      :href="source.url"
      class="api-meta-text api-meta-source"
      target="_blank"
      rel="noopener noreferrer"
      >Source: {{ source.label }}</a
    >
    <span v-else-if="source" class="api-meta-text api-meta-source">
      Source: {{ source.label }}
    </span>
  </div>
</template>

<style scoped>
.api-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.6rem;
}
.api-meta-text {
  font-size: 0.82rem;
  color: var(--ui-text-muted);
  overflow-wrap: anywhere;
}
.api-meta-source {
  font-family: var(--font-mono);
  font-size: 0.78rem;
}
a.api-meta-source {
  text-decoration: underline;
  text-decoration-color: color-mix(in oklab, currentColor 40%, transparent);
  text-underline-offset: 0.2em;
}
a.api-meta-source:hover {
  color: var(--ui-primary);
  text-decoration-color: currentColor;
}
</style>
