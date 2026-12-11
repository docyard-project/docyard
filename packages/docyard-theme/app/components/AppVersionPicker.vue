<script setup lang="ts">
import { siteSwitchPath } from "../utils/apiFile";

// fullWidth: the mobile drawer instance (see AppHeader.vue's #body slot)
// wants the full row width instead of the header's compact fixed size --
// a prop instead of letting a caller-supplied class fight the w-28 below,
// since two same-specificity utility classes on one element resolve by
// source order, not by which one the caller wrote last.
const { fullWidth = false } = defineProps<{ fullWidth?: boolean }>();

const { versions, currentSlug, isLatest, basePath } = useVersion();
const router = useRouter();
const route = useRoute();

// "latest" sentinel represents the unversioned working-tree docs.
const selected = computed(() =>
  isLatest.value ? "latest" : (currentSlug.value ?? "latest"),
);

const items = computed(() => [
  { label: "Latest", value: "latest" },
  ...versions.value.map((v) => ({ label: v.slug, value: v.slug })),
]);

// An API page leads to its API's index in the target site version, since
// the same item often does not exist there (see siteSwitchPath).
const { manifest } = useApiManifest();

function navigate(value: string | number | Record<string, unknown>) {
  const slug = String(value);
  const path =
    siteSwitchPath(route.path, slug === "latest" ? null : slug, manifest) ??
    (slug === "latest"
      ? basePath.value
      : `/${slug}${basePath.value === "/" ? "" : basePath.value}`);
  router.push({ path, query: route.query, hash: route.hash });
}
</script>

<template>
  <USelectMenu
    v-if="versions.length > 0"
    :model-value="selected"
    :items="items"
    value-key="value"
    size="sm"
    :class="fullWidth ? 'w-full' : 'w-28'"
    @update:model-value="navigate"
  />
</template>
