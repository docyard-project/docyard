<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { adoptSelfChildIcon, withDefaultNavIcon } from "../utils/navIcon";
import { withoutLegalSection } from "../utils/legalNav";
import { fitMenuSlots } from "../utils/menuFit";
import {
  flattenNavigation,
  navItemContainsRoute,
} from "../utils/sidebarSections";

const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const navigationWithExtras = useExtendedNavigation(navigation);
const route = useRoute();

// Read through a computed so options switched at runtime (updateAppConfig)
// re-render the header.
const appConfig = useAppConfig();
const header = computed(() => appConfig.header);

// Logo paths are root-relative to public/; a site served from a subpath
// (such as a project page) needs its base URL in front of them.
const appBaseURL = useRuntimeConfig().app.baseURL || "/";
function withAppBase(path: string): string {
  if (!path.startsWith("/") || path.startsWith("//")) return path;
  return `${appBaseURL.replace(/\/$/, "")}${path}`;
}
const logoLight = computed(() =>
  withAppBase(header.value?.logo?.light || header.value?.logo?.dark || ""),
);
const logoDark = computed(() =>
  withAppBase(header.value?.logo?.dark || header.value?.logo?.light || ""),
);
const logoName = useLogoName();
const { backend } = useSearchBackend();

// Top-level sections shown as primary navigation in the header. Directory
// groups without their own index page (page === false) link to their first
// child so the link always resolves; this also seeds the prerender crawler
// from every page, including a link-free landing. `children` is carried
// through (one level) so UNavigationMenu opens a dropdown of second-level
// items instead of only linking to the section's own page.
//
// icon comes through from the content item (queryCollectionNavigation
// surfaces frontmatter `navigation.icon` automatically) or an extraLinks
// entry's own `icon`. adoptSelfChildIcon runs first, on the raw content
// tree (it matches on `path`, before that's renamed to `to` below) --
// generateNavigationTree only merges an index page's own navigation fields
// onto its section for *nested* directories, so a top-level section (like
// a "Docs" umbrella with no page of its own) would otherwise keep whatever
// icon its own index page set stuck on the unused self-child instead.
// withDefaultNavIcon then fills in header.defaultIcon wherever nothing
// resolved, including inside children.
//
// `active` marks the entry whose section holds the current page, at any
// depth (/blog/post marks Blog): the menu renders it with its active style
// and emits data-active and aria-current="page" on that link. With
// header.menuDropdowns false, entries are plain links without children.
const navLinks = computed(() => {
  const withIcons = adoptSelfChildIcon(
    withoutLegalSection(navigation?.value ?? []),
  );
  const dropdowns = header.value?.menuDropdowns !== false;
  return withDefaultNavIcon(
    [
      ...withIcons.map((item) => ({
        label: item.title,
        icon: item.icon as string | undefined,
        to:
          item.page === false
            ? (item.children?.[0]?.path ?? item.path)
            : item.path,
        active: navItemContainsRoute(item, route.path) || undefined,
        children:
          dropdowns && item.children?.length
            ? item.children.map((child) => ({
                label: child.title,
                icon: child.icon as string | undefined,
                to:
                  child.page === false
                    ? (child.children?.[0]?.path ?? child.path)
                    : child.path,
                description: child.description as string | undefined,
              }))
            : undefined,
      })),
      ...(header.value?.extraLinks ?? []).map((link) => ({
        ...link,
        active:
          (!!link.to && navItemContainsRoute({ path: link.to }, route.path)) ||
          undefined,
      })),
    ],
    header.value?.defaultIcon || "i-lucide-file",
  );
});

// UHeader centers the menu absolutely, so a menu wider than the space
// between the logo and the right-side controls overlaps both instead of
// wrapping — and a site can have arbitrarily many top-level sections. Fold
// everything past header.maxNavItems into a trailing "More" dropdown.
// Folded entries drop their own children (the dropdown doesn't nest), but
// each entry already links to the section page or its first child, so no
// destination becomes unreachable.
type MenuLink = {
  label?: string;
  to?: string;
  icon?: string;
  active?: boolean;
  children?: MenuLink[];
  [key: string]: unknown;
};
// The count also follows the width: the menu shows as many entries as fit
// between the logo and the controls (see measureMenu), at most maxNavItems.
const fitSlots = ref<number | null>(null);
// While true every entry is rendered, so their widths can be measured.
const measuring = ref(false);
function foldLinks(links: MenuLink[]): MenuLink[] {
  const cap = header.value?.maxNavItems ?? 6;
  const max = measuring.value ? Infinity : Math.min(cap, fitSlots.value ?? cap);
  if (links.length <= max) return links;
  const folded = links.slice(max - 1);
  return [
    ...links.slice(0, max - 1),
    {
      label: max <= 1 ? "Menu" : "More",
      icon: "i-lucide-ellipsis",
      active: folded.some((link) => link.active) || undefined,
      children: folded.map(({ label, to, icon }) => ({ label, to, icon })),
    },
  ];
}
// header.navigation "tabs": the sidebar's sections as header tabs
// (see useSectionTabs), each linking to its first page and marked active
// while the current page is inside it. The sidebar then lists that tab's
// pages only.
const { tabs, active: activeTab } = useSectionTabs(navigationWithExtras);
const tabLinks = computed(() =>
  tabs.value.flatMap((tab) => {
    const first = flattenNavigation(tab.members)[0];
    if (!first) return [];
    return [
      {
        label: tab.label,
        to: first.path,
        active: tab === activeTab.value || undefined,
      },
    ];
  }),
);
const { mode: navigationMode } = useNavigation();
// "sidebar" has no header menu: the sidebar is the whole navigation.
const allMenuLinks = computed<MenuLink[]>(() =>
  navigationMode.value === "header"
    ? navLinks.value
    : navigationMode.value === "tabs"
      ? tabLinks.value
      : [],
);
const menuItems = computed(() => foldLinks(allMenuLinks.value));

// Measures the menu's entries and the room for them, then folds what does not
// fit into "More". The entries are rendered once without folding to read
// their widths; this happens before the browser paints. The room is the
// menu's cell, which is as wide as the space between the logo and the
// controls whenever the full menu is wider than that. Below lg the menu is
// hidden and the count stays at its cap.
const MORE_WIDTH = 100;
// The menu component's root is not a single element, so it is found by its
// class instead of a template ref.
function menuElement(): HTMLElement | null {
  return document.querySelector<HTMLElement>("header .dy-header-nav");
}
let measureQueued = false;
async function measureMenu() {
  const nav = menuElement();
  const cell = nav?.parentElement;
  if (!nav || !cell || !cell.clientWidth) {
    fitSlots.value = null;
    return;
  }
  measuring.value = true;
  await nextTick();
  const list = nav.querySelector<HTMLElement>('[data-slot="list"]');
  const widths = [...(list?.children ?? [])].map(
    (item) => (item as HTMLElement).getBoundingClientRect().width,
  );
  const gap = list ? parseFloat(getComputedStyle(list).columnGap) || 0 : 0;
  fitSlots.value = fitMenuSlots(widths, cell.clientWidth, {
    gap,
    moreWidth: MORE_WIDTH,
  });
  measuring.value = false;
}
function queueMeasure() {
  if (measureQueued) return;
  measureQueued = true;
  requestAnimationFrame(() => {
    measureQueued = false;
    void measureMenu();
  });
}
let headerObserver: ResizeObserver | undefined;
onMounted(() => {
  void measureMenu();
  void document.fonts?.ready.then(queueMeasure);
  // The header's own width changes only with the window, so observing it
  // does not react to the folding itself.
  const root = menuElement()?.closest("header") ?? null;
  if (root) {
    headerObserver = new ResizeObserver(queueMeasure);
    headerObserver.observe(root);
  }
});
onBeforeUnmount(() => headerObserver?.disconnect());
watch(
  () => allMenuLinks.value.map((link) => link.label).join("|"),
  () => nextTick(queueMeasure),
);

// docyard.colorMode "light" or "dark" forces the mode, so the toggle hides.
const showColorToggle = computed(
  () =>
    !!header.value?.colorMode &&
    (appConfig.docyard?.colorMode ?? "auto") === "auto",
);

const drawerFilter = ref("");

// header.searchStyle picks how the search trigger renders on large screens:
// "field" is a wide input-styled field, "button" the compact icon button.
// "auto" uses the field when the middle of the strip is empty (navigation
// "sidebar") and the button when a menu fills it.
const searchAsField = computed(() => {
  const style = header.value?.searchStyle ?? "auto";
  if (style === "auto") return navigationMode.value === "sidebar";
  return style === "field";
});
</script>

<template>
  <!-- The title names the home link: the logo is an image or an icon beside
       text, so the link has no text of its own to read. -->
  <UHeader
    :to="header?.to || '/'"
    :title="logoName"
    :toggle-side="header?.toggleSide || 'right'"
  >
    <!-- "sidebar" mode: navigation lives entirely in the docs layout's left
         nav (present on every page, landing included — see pages/index.vue),
         so the header's own top-level echo of it is redundant. -->
    <!-- Hidden below lg, mirroring the mobile drawer toggle's own lg:hidden
         (see #body below) -- without this the pill nav and the hamburger
         both rendered at once on narrow viewports, each fighting the logo
         for space and clipping the wordmark with no ellipsis. -->
    <!-- Navigation "header": the top-level sections. Navigation "tabs":
         the sidebar's sections as tabs.
         .dy-header-nav is the stable hook for both; the entry holding the
         current page has a[data-active][aria-current="page"]. -->
    <UNavigationMenu
      v-if="menuItems.length"
      aria-label="Main navigation"
      :items="menuItems"
      variant="pill"
      class="dy-header-nav hidden lg:flex"
    />

    <template #title>
      <UColorModeImage
        v-if="header?.logo?.dark || header?.logo?.light"
        :light="logoLight"
        :dark="logoDark"
        :alt="logoName"
        class="h-6 w-auto shrink-0"
      />
      <AppLogo v-else />
    </template>

    <template #right>
      <!-- Sidebar mode leaves the middle of the strip empty, so search
           becomes a visible input-styled field (placeholder text plus the
           shortcut hint) from lg up, placed first so it sits left of the
           version picker and toggles. Below lg it stays the icon-only
           button. Top-menu mode keeps the compact trigger, since the menu
           already fills the middle. -->
      <!-- dy-header-desktop-search marks the large-screen search trigger
           and version picker. When header.searchPlacement is "sidebar" and
           the docs sidebar actually shows its own copy, CSS below hides
           these from lg up; pages without that sidebar keep them. -->
      <template v-if="header?.search && searchAsField">
        <template v-if="backend === 'content'">
          <UContentSearchButton
            :collapsed="false"
            class="dy-search-field dy-header-desktop-search hidden lg:flex"
            :class="{
              'dy-search-field--compact': navigationMode !== 'sidebar',
            }"
          />
          <UContentSearchButton class="lg:hidden" />
        </template>
        <template v-else-if="backend === 'pagefind'">
          <AppPagefindSearchButton
            field
            class="dy-search-field dy-header-desktop-search hidden lg:flex"
            :class="{
              'dy-search-field--compact': navigationMode !== 'sidebar',
            }"
          />
          <AppPagefindSearchButton collapsed class="lg:hidden" />
        </template>
        <!-- DocSearch mounts one button per instance, so a single instance
             switches between field and icon with its own CSS. -->
        <LazyAppAlgoliaSearch v-else-if="backend === 'algolia'" field />
      </template>

      <!-- Version picker: only rendered in multi-version mode. Hidden below
           lg; at its full ~110px width it pushed the header past the
           viewport on narrow screens. Archived versions stay reachable
           from the mobile drawer (see #body below). -->
      <AppVersionPicker class="dy-header-desktop-search hidden lg:block" />

      <template v-if="header?.search && !searchAsField">
        <UContentSearchButton
          v-if="backend === 'content'"
          class="dy-header-desktop-search"
        />
        <AppPagefindSearchButton
          v-else-if="backend === 'pagefind'"
          class="dy-header-desktop-search"
        />
        <!-- Lazy: the DocSearch JS+CSS chunk loads only for Algolia sites. -->
        <LazyAppAlgoliaSearch v-else-if="backend === 'algolia'" />
      </template>

      <!-- docyard.colorMode "light" or "dark" forces the mode, so the
           toggle hides. -->
      <UColorModeButton v-if="showColorToggle" />

      <template v-if="header?.links">
        <UButton
          v-for="(link, index) of header.links"
          :key="index"
          v-bind="{ color: 'neutral', variant: 'ghost', ...link }"
        />
      </template>

      <!-- Extra controls from a site that wraps this header (shadowing it
           by filename and rendering it with this slot filled). -->
      <slot name="actions" />
    </template>

    <template #body>
      <!-- Mirror of the #right version picker (lg:hidden instead of
           hidden lg:block): reachable from the drawer on mobile instead of
           being dropped entirely -- round-8 feedback confirmed the header
           couldn't fit it, but archived-version readers still need a way
           to switch without knowing the URL. full-width instead of the
           header's compact fixed size. -->
      <AppVersionPicker full-width class="lg:hidden mb-4" />

      <!-- Filter input (header.sidebarFilter) for the drawer's tree. The
           header already holds search, and the drawer lists the whole
           site, so the drawer leaves out the search and section title. -->
      <DocsSidebarTop
        v-model:filter="drawerFilter"
        :navigation="navigationWithExtras"
        :with-search="false"
        :with-title="false"
        class="mb-4"
      />

      <DocsSidebarNav
        aria-label="Mobile navigation"
        highlight
        :navigation="navigationWithExtras"
        :filter="drawerFilter"
      />
    </template>
  </UHeader>

  <!-- Navigation "header": the active section's children, as a second row
       under the header. Renders nothing otherwise. -->
  <DocsSubnav :navigation="navigationWithExtras" />

  <!-- docyard.breadcrumbs "bar": a full-width band stuck directly under the
       header on every page that has a trail. Renders nothing otherwise. -->
  <DocsBreadcrumbsBar />
</template>

<style>
/* Same hairline treatment as the sidebar's right edge (see docs.vue) and the
 * footer's top edge (see AppFooter.vue), so header/sidebar/footer read as
 * one continuous border rather than three independently-styled edges. */
header {
  box-shadow: 0 1px 0 0 var(--ui-border);
}

/* AppLogo's own ellipsis truncation (see AppLogo.vue's .dy-logo-text) never
 * actually engages without both of these: the classic nested-flexbox
 * min-width:auto trap, two levels deep. Nuxt UI's #title anchor
 * (data-slot="title") ships shrink-0 + min-width: auto, AND its own parent
 * (data-slot="left", the header's left flex-1 track) is *also* a flex item
 * with the same default min-width: auto -- fixing only the anchor still
 * left the wrapper refusing to pass down anything smaller than its content's
 * natural width, so the header kept overflowing with the ellipsis CSS never
 * engaging. Confirmed by forcing a long title in at 390px: fixing only the
 * anchor left the header still overflowing; both levels needed the override
 * before the text actually truncated. */
header [data-slot="left"] {
  min-width: 0;
}
header a[data-slot="title"] {
  flex-shrink: 1;
  min-width: 0;
}

/* Input-styled search trigger used in sidebar mode: a fixed width in the
 * 280 to 360px range, muted placeholder text, and the shortcut hint pushed
 * to the far end like a real input's trailing adornment. It keeps the
 * button's own hover and focus treatment. */
header .dy-search-field {
  width: clamp(17.5rem, 24vw, 22.5rem);
  margin-inline-end: 0.5rem;
  justify-content: flex-start;
  font-weight: 400;
  color: var(--ui-text-muted);
}
header .dy-search-field [data-slot="trailing"] {
  margin-inline-start: auto;
}
/* In top mode the menu fills the middle of the strip, so the field there
 * takes less room. */
header .dy-search-field.dy-search-field--compact {
  width: clamp(10rem, 13vw, 14rem);
}

/* header.searchPlacement "sidebar": the docs sidebar renders the search
 * field and version picker (.dy-sidebar-search). While it is on the page,
 * the header's large-screen copies step aside. Below lg the sidebar is
 * hidden, so the header keeps its compact search button there. */
@media (min-width: 1024px) {
  html:has(.dy-sidebar-search) header .dy-header-desktop-search {
    display: none;
  }
}
</style>
