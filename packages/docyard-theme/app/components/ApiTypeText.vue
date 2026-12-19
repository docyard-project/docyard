<script setup lang="ts">
import type { DocyardRef } from "../types/docyard-api";
import { linkifyTypeText } from "../utils/apiRefs";
import { apiLinkHref } from "../utils/apiRoute";

// A type or signature fragment as plain text, with every name that resolves
// through `refs` linked. The text is never read as markup; angle brackets and
// ampersands show as they are.
const props = defineProps<{
  text: string;
  refs?: DocyardRef[];
}>();

const context = useApiContext();
const parts = computed(() => linkifyTypeText(props.text, props.refs));
</script>

<template>
  <span class="api-type"
    ><template v-for="(part, i) in parts" :key="i"
      ><NuxtLink
        v-if="part.id"
        :to="apiLinkHref(context.mount, part.id)"
        class="api-type-link"
        >{{ part.text }}</NuxtLink
      ><a
        v-else-if="part.url"
        :href="part.url"
        target="_blank"
        rel="noopener noreferrer"
        class="api-type-link"
        >{{ part.text }}</a
      ><template v-else>{{ part.text }}</template></template
    ></span
  >
</template>

<style scoped>
.api-type {
  font-family: var(--font-mono);
  font-size: 0.85em;
  overflow-wrap: anywhere;
}
.api-type-link {
  color: var(--ui-primary);
  text-decoration: underline;
  text-decoration-thickness: 1px;
  text-decoration-color: color-mix(in oklab, currentColor 40%, transparent);
  text-underline-offset: 0.2em;
}
.api-type-link:hover {
  text-decoration-color: currentColor;
}
</style>
