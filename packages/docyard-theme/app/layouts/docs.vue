<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { SIDEBAR_LISTS_PAGE } from "../composables/useTocBottom";
import { sidebarFilterShown } from "../utils/sidebarFilter";
import { navListsPage } from "../utils/sidebarSections";

const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const navigationWithExtras = useExtendedNavigation(navigation);
const sidebarNavigation = useScopedSidebarNavigation(navigationWithExtras);

// Text of the sidebar filter input (header.sidebarFilter, shown only where the
// sidebar lists one section).
const sidebarFilter = ref("");

const appConfig = useAppConfig();
const route = useRoute();
const hasAside = computed(() => sidebarNavigation.value.length > 0);
// With section tabs in the header, the list is one tab's pages.
const { tabbed: scopedToTab } = useNavigation();

// Tells pages whether the sidebar lists the current page as a link, which
// is where toc.placement "sidebar" puts the page's headings. When it does
// not (no aside, or the page is outside the tree) pages keep their rail.
// Based on the tree and the route only, so it is the same on the server.
provide(
  SIDEBAR_LISTS_PAGE,
  computed(
    () => hasAside.value && navListsPage(sidebarNavigation.value, route.path),
  ),
);

// Whether pages on this layout show the "On this page" rail (the same rule
// as useTocRail). On desktop the rail's space is then reserved on every
// page, with or without headings, so the text column sits in the same place
// throughout the site and does not move once the rail is parsed.
const reservesRail = computed(
  () =>
    appConfig.toc?.placement !== "sidebar" ||
    !(hasAside.value && navListsPage(sidebarNavigation.value, route.path)),
);

const showSidebarTop = computed(
  () =>
    hasAside.value &&
    !!(
      appConfig.header?.sidebarTitle ||
      sidebarFilterShown(appConfig.header) ||
      appConfig.header?.searchPlacement === "sidebar"
    ),
);
</script>

<template>
  <!-- The wrapper fills the viewport below the header, so short pages keep
       the footer at the bottom and the sidebar hairline runs full height. -->
  <div
    class="w-full max-w-(--ui-container) mx-auto px-4 sm:px-6 lg:px-8 xl:px-12 flex flex-col min-h-[calc(100vh-var(--ui-header-height)-var(--dy-breadcrumbs-height,0px))]"
  >
    <UPage
      class="dy-shell flex-1"
      :class="{ 'dy-shell--nav': hasAside, 'dy-shell--rail': reservesRail }"
    >
      <!-- Single-page sections resolve to an empty scoped tree (see
      useScopedSidebarNavigation) -- skip the aside so the page gets the
      full content width instead of an empty rail. -->
      <template v-if="hasAside" #left>
        <UPageAside>
          <!-- The aside's top slot stays pinned while the navigation
               scrolls beneath it. -->
          <template v-if="showSidebarTop" #top>
            <DocsSidebarTop
              v-model:filter="sidebarFilter"
              :navigation="navigationWithExtras"
            />
          </template>
          <DocsSidebarNav
            aria-label="Section navigation"
            default-open
            :navigation="sidebarNavigation"
            :filter="sidebarFilter"
            :scoped="scopedToTab"
          />
        </UPageAside>
      </template>

      <div class="dy-main pt-6 sm:pt-8 lg:pt-10">
        <slot />
      </div>
    </UPage>
  </div>
</template>

<style>
/* a11y: prose inline links rendered by MDC also use text-primary.
 * primary-500 (oklch 57%) gives only 4.0:1 on white — below WCAG AA.
 * Override to primary-700 (~6.5:1) in light mode and primary-300 in dark.
 * The ramp steps follow the palette's hue and chroma scale, so a project's
 * DESIGN.md override reaches these too; a fully monochrome palette
 * (--dy-mono 1) uses the monochrome primary instead of a mid gray.
 * Links carry an underline as well as color, so they stay recognizable
 * without color vision; it is faint at rest and full strength on hover.
 * The bottom border Nuxt UI adds on hover is dropped so the two lines do
 * not stack. Placed in SFC style to bypass @tailwindcss/vite which strips
 * .text-primary from main.css selectors. */
.docs-prose a.text-primary {
  color: color-mix(
    in oklab,
    light-dark(var(--color-primary-700), var(--color-primary-300)),
    var(--ui-primary) calc(100% * var(--dy-mono, 0))
  ) !important;
  border-bottom-width: 0;
  text-decoration-line: underline;
  text-decoration-thickness: 1px;
  text-decoration-color: color-mix(in oklab, currentColor 45%, transparent);
  text-underline-offset: 0.2em;
  transition:
    text-decoration-color 120ms ease,
    text-decoration-thickness 120ms ease;

  &:hover {
    text-decoration-thickness: 2px;
    text-decoration-color: currentColor;
  }
}
</style>
