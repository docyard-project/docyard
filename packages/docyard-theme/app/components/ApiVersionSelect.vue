<script setup lang="ts">
import {
  versionLabel,
  versionSwitchPath,
  type ApiMount,
  type ApiVersions,
} from "../utils/apiRoute";

// The version selector of a versioned API's pages, built like the header's
// site version picker. Switching opens the current item in the target
// version; the target's page leads to its index when it lacks the item, so
// the selector reads no file.
const props = defineProps<{
  mount: ApiMount;
  versions: ApiVersions;
  /** The current item's id; null on the index. */
  id: string | null;
}>();

const route = useRoute();

const items = computed(() =>
  props.versions.versions.map((version) => ({
    ...versionLabel(version),
    value: version.slug,
  })),
);

async function navigate(value: unknown) {
  const target = String(value);
  if (target === props.mount.version) return;
  const path = versionSwitchPath(props.mount, target, props.id);
  await navigateTo({ path, query: route.query });
}
</script>

<template>
  <USelectMenu
    :model-value="mount.version ?? undefined"
    :items="items"
    value-key="value"
    size="sm"
    :search-input="false"
    aria-label="API version"
    class="w-40"
    @update:model-value="navigate"
  />
</template>
