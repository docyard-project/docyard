<script setup lang="ts">
import { idNames } from "../utils/apiId";
import { qualifiedName } from "../utils/apiLabels";
import { apiLinkHref } from "../utils/apiRoute";

// A link to a documented item of the same API, labeled with its qualified
// name below the root unless a label is given.
const props = defineProps<{
  id: string;
  label?: string;
}>();

const context = useApiContext();
const text = computed(() => {
  if (props.label) return props.label;
  const names = idNames(props.id);
  return qualifiedName(
    context.value,
    names.length > 1 ? names.slice(1) : names,
  );
});
</script>

<template>
  <NuxtLink :to="apiLinkHref(context.mount, id)" class="api-item-link">
    <code>{{ text }}</code>
  </NuxtLink>
</template>

<style scoped>
.api-item-link {
  color: var(--ui-primary);
  text-decoration: underline;
  text-decoration-thickness: 1px;
  text-decoration-color: color-mix(in oklab, currentColor 40%, transparent);
  text-underline-offset: 0.2em;
  overflow-wrap: anywhere;
}
.api-item-link:hover {
  text-decoration-color: currentColor;
}
.api-item-link code {
  font-family: var(--font-mono);
  font-size: 0.88em;
  color: inherit;
  background: transparent;
  border: 0;
  padding: 0;
}
</style>
