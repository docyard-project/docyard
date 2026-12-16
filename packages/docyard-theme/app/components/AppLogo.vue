<script setup lang="ts">
// The brand in the header, the footer, and the site menu: the site title, with
// the site's logo image before it when `header.logo` sets one. A site without a
// logo shows the title alone. `header.logo.text` false drops the title, for a
// logo that already contains the name.
const props = defineProps<{ label?: string }>();

const { docyard, header } = useAppConfig();
const logoName = useLogoName();
const text = computed(
  () => props.label || header?.title || docyard?.name || "Docs",
);

// Logo paths are root-relative to public/; a site served from a subpath
// (such as a project page) needs its base URL in front of them.
const appBaseURL = useRuntimeConfig().app.baseURL || "/";
function withAppBase(path: string): string {
  if (!path.startsWith("/") || path.startsWith("//")) return path;
  return `${appBaseURL.replace(/\/$/, "")}${path}`;
}
const hasImage = computed(() => !!(header?.logo?.light || header?.logo?.dark));
const showText = computed(
  () => !hasImage.value || header?.logo?.text !== false,
);
const light = computed(() =>
  withAppBase(header?.logo?.light || header?.logo?.dark || ""),
);
const dark = computed(() =>
  withAppBase(header?.logo?.dark || header?.logo?.light || ""),
);
</script>

<template>
  <span class="dy-logo">
    <!-- Beside the title the image is decoration; alone it names the site. -->
    <UColorModeImage
      v-if="hasImage"
      :light="light"
      :dark="dark"
      :alt="showText ? '' : logoName"
      class="dy-logo-mark h-6 w-auto shrink-0"
    />
    <span v-if="showText" class="dy-logo-text">{{ text }}</span>
  </span>
</template>

<style scoped>
.dy-logo {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--ui-text-highlighted, inherit);
  /* Let the text truncate instead of the flex row overflowing the header
   * on narrow viewports or long site names. */
  min-width: 0;
}
.dy-logo-mark {
  flex: none;
  display: block;
}
.dy-logo-text {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-weight: 700;
  font-size: 0.98rem;
  /* The ellipsis needs overflow hidden, which clips descenders when the
   * line box is only as tall as the font size. */
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
</style>
