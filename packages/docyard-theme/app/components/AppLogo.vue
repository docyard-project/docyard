<script setup lang="ts">
// Default brand mark for sites without a logo image: the neutral book icon
// the theme also ships as its default favicon (public/favicon.svg), beside
// the site title. Drawn inline, so it needs no asset path or base URL.
// Consumers wanting their own logo set an image in `header.logo` instead
// (AppHeader prefers that over this component).
const props = defineProps<{ label?: string }>();

const { docyard, header } = useAppConfig();
const text = computed(
  () => props.label || header?.title || docyard?.name || "Docs",
);
</script>

<template>
  <span class="dy-logo">
    <svg
      class="dy-logo-mark"
      viewBox="0 0 32 32"
      width="22"
      height="22"
      aria-hidden="true"
    >
      <rect width="32" height="32" rx="7" fill="#3d4652" />
      <path
        fill="none"
        stroke="#ffffff"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        d="M16 25.5C12.5 20 8.5 17.5 4 17 M16 25.5C13.5 19 11.5 14 8 11 M16 25.5C15.5 18 15.6 12 16 7 M16 25.5C18.5 19 20.5 14 24 11 M16 25.5C19.5 20 23.5 17.5 28 17"
      />
    </svg>
    <span class="dy-logo-text">{{ text }}</span>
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
