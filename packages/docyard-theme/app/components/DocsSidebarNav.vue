<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import {
  filterNavigation,
  foldCodeSections,
  markActiveLink,
  markOpenGroups,
  openAllGroups,
  openGroupSignature,
  type SidebarSection,
} from "../utils/sidebarSections";
import { searchApiEntries } from "../utils/apiSearch";

// Site navigation for the docs sidebar and the mobile drawer. Without
// configured sections this renders the same single UContentNavigation as
// before; with header.sidebarSections set (sidebar mode), each section gets
// its own UContentNavigation under a small non-interactive heading, all
// inside one <nav> landmark. Attributes other than the props below
// (highlight, ...) pass through to every UContentNavigation.
//
// Both places use one rule for collapsible groups: a group starts open when
// it contains the current page and collapsed otherwise. The rule is applied
// here, through each group's own defaultOpen flag, so a caller's
// default-open setting is accepted but has no effect. The accordion reads
// its open state only when it mounts, and the desktop sidebar stays mounted
// across client-side navigation, so each list is keyed on the set of groups
// holding the current page: moving into another group reopens the list with
// that group expanded, while moving within one group keeps any groups the
// reader opened by hand.
//
// `scoped` means `navigation` is already one section tab's pages, so it is
// listed as it is: grouping it again would add section headings that repeat
// the header, and the configured Home entry.
//
// `filter` (the sidebar filter input) narrows the tree to entries whose
// title matches, keeping their ancestors, with every remaining group open.
// The filter also finds API symbols of every generated API (not only the
// current one, whose entries are in the tree): matches not already listed
// are shown as links below the tree.
// The link to the current page carries aria-current="page".
//
// With toc.placement "sidebar", the current page's headings (usePageToc)
// render as a list inside the active page's <li>. The navigation component
// offers no slot after a page link, so the list is teleported into that
// <li> once it is in the DOM; it therefore appears after hydration rather
// than in the server render.
defineOptions({ inheritAttrs: false });

const props = defineProps<{
  navigation: ContentNavigationItem[];
  ariaLabel?: string;
  defaultOpen?: boolean;
  filter?: string;
  scoped?: boolean;
}>();

const route = useRoute();
const appConfig = useAppConfig();
const query = computed(() => (props.filter ?? "").trim());
const navigation = computed(() =>
  filterNavigation(props.navigation, query.value),
);
const siteSections = useSidebarSections(navigation);
const allSections = computed<SidebarSection<ContentNavigationItem>[]>(() =>
  props.scoped ? [{ items: navigation.value }] : siteSections.value,
);
// The modules of an API are groups like any other but for the current one,
// which stays a section; a filtered list shows the matches of all of them.
const sections = computed(() =>
  query.value
    ? allSections.value
    : foldCodeSections(allSections.value, route.path, route.hash),
);
const grouped = computed(
  () => sections.value.length > 1 || !!sections.value[0]?.label,
);

function prepare(items: ContentNavigationItem[]) {
  const opened = query.value
    ? openAllGroups(items)
    : markOpenGroups(items, route.path, route.hash);
  return markActiveLink(opened, route.path, route.hash);
}
// Remount a list when its open groups change, and on every change of the
// filter text, since the accordion reads defaultOpen only on mount. It knows
// its groups by their position, so a list whose groups change (the modules
// around the current one, see foldCodeSections) is remounted as well.
function listKey(items: ContentNavigationItem[]) {
  const open = openGroupSignature(items, route.path, route.hash);
  const groups = items.filter((item) => item.children?.length);
  const key = [open, ...groups.map((item) => item.path)].join("|");
  return query.value ? `${key}?${query.value}` : key;
}

// Sections are filtered again after grouping: configured sections can add
// a Home entry that is not part of the filtered tree.
const openSections = computed(() =>
  sections.value
    .map((section) => ({
      label: section.label,
      code: section.code,
      items: filterNavigation(section.items, query.value),
    }))
    .filter((section) => section.items.length)
    .map((section) => ({
      label: section.label,
      code: section.code,
      items: prepare(section.items),
      key: listKey(section.items),
    })),
);
const openNavigation = computed(() => prepare(navigation.value));
const openKey = computed(() => listKey(navigation.value));
const { entries: apiEntries, ensureLoaded: loadApiSearch } = useApiSearch();
watch(
  query,
  (text) => {
    if (text) loadApiSearch();
  },
  { immediate: true },
);
function listedPaths(items: ContentNavigationItem[], into = new Set<string>()) {
  for (const item of items) {
    if (item.path) into.add(item.path);
    if (item.children) listedPaths(item.children, into);
  }
  return into;
}
const apiMatches = computed(() => {
  if (!query.value) return [];
  const listed = listedPaths(navigation.value);
  return searchApiEntries(apiEntries.value, query.value, 24)
    .filter((entry) => !listed.has(entry.href))
    .slice(0, 12);
});
const id = useId();

const pageToc = usePageToc();
const tocInSidebar = computed(
  () => appConfig.toc?.placement === "sidebar" && pageToc.value.length > 0,
);
const root = ref<HTMLElement | null>(null);
const tocTarget = ref<HTMLElement | null>(null);
function findTocTarget() {
  const link = tocInSidebar.value
    ? root.value?.querySelector('a[aria-current="page"]')
    : null;
  tocTarget.value = (link?.closest("li") as HTMLElement | null) ?? null;
}
onMounted(findTocTarget);
watch(
  [() => route.path, () => route.hash, openKey, openSections, tocInSidebar],
  findTocTarget,
  {
    flush: "post",
  },
);
</script>

<template>
  <div ref="root" class="contents">
    <nav
      v-if="grouped && openSections.length"
      :aria-label="ariaLabel"
      class="docs-sidebar-nav"
    >
      <div
        v-for="(section, index) in openSections"
        :key="section.label ?? `section-${index}`"
        class="docs-sidebar-section"
        :role="section.label ? 'group' : undefined"
        :aria-labelledby="section.label ? `${id}-${index}` : undefined"
      >
        <p
          v-if="section.label"
          :id="`${id}-${index}`"
          class="docs-sidebar-section-label"
        >
          <code v-if="section.code" class="dy-nav-code">{{
            section.label
          }}</code>
          <template v-else>{{ section.label }}</template>
        </p>
        <UContentNavigation
          :key="section.key"
          v-bind="$attrs"
          as="div"
          :navigation="section.items"
        >
          <!-- A group is a toggle button, which the navigation component gives
               no aria-current of its own; the groups holding the current
               page (marked in the tree) expose it on their title. -->
          <template #link-title="{ link }">
            <span
              :aria-current="
                link['aria-current'] === 'true' ? 'true' : undefined
              "
            >
              <code v-if="link.code" class="dy-nav-code" :title="link.title">{{
                link.title
              }}</code>
              <template v-else>{{ link.title }}</template>
            </span>
          </template>
        </UContentNavigation>
      </div>
    </nav>
    <UContentNavigation
      v-else-if="!grouped && (openNavigation.length || !query)"
      :key="openKey"
      v-bind="$attrs"
      :aria-label="ariaLabel"
      :navigation="openNavigation"
    >
      <!-- A group is a toggle button, which the navigation component gives
             no aria-current of its own; the groups holding the current
             page (marked in the tree) expose it on their title. -->
      <template #link-title="{ link }">
        <span
          :aria-current="link['aria-current'] === 'true' ? 'true' : undefined"
        >
          <code v-if="link.code" class="dy-nav-code" :title="link.title">{{
            link.title
          }}</code>
          <template v-else>{{ link.title }}</template>
        </span>
      </template>
    </UContentNavigation>
    <ul
      v-if="apiMatches.length"
      class="dy-sidebar-api-matches"
      aria-label="Matching API symbols"
    >
      <li v-for="entry in apiMatches" :key="entry.href">
        <NuxtLink :to="entry.href" class="dy-sidebar-api-match">
          <span class="dy-sidebar-api-match-name">{{ entry.qualified }}</span>
          <span class="dy-sidebar-api-match-kind">{{ entry.kind }}</span>
        </NuxtLink>
      </li>
    </ul>
    <p
      v-if="
        query &&
        !apiMatches.length &&
        (grouped ? !openSections.length : !navigation.length)
      "
      class="dy-sidebar-filter-empty"
    >
      No matching pages
    </p>
    <Teleport v-if="tocTarget" :to="tocTarget">
      <DocsSidebarToc :links="pageToc" />
    </Teleport>
  </div>
</template>

<style>
.docs-sidebar-section + .docs-sidebar-section {
  margin-top: 1.25rem;
}

.docs-sidebar-section-label {
  margin: 0 0 0.375rem;
  padding-inline: 0;
  font-size: 0.6875rem;
  font-weight: 700;
  color: var(--ui-text-muted);
  user-select: none;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

/* A code symbol (an API entry) keeps the inline code look of the prose, a
 * little smaller than the row text. A name too long for the row is cut with
 * an ellipsis; its title attribute holds the whole name. */
.docs-sidebar-nav code.dy-nav-code,
nav[aria-label="Section navigation"] code.dy-nav-code,
nav[aria-label="Mobile navigation"] code.dy-nav-code {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  vertical-align: bottom;
  white-space: nowrap;
  font-size: 0.8em;
}

/* Nested entries (blog posts, papers) often have long titles. Let them wrap
 * onto a second line so the title stays readable. */
.docs-sidebar-nav ul ul .truncate {
  white-space: normal;
  overflow: visible;
  text-overflow: clip;
}

.dy-sidebar-filter-empty {
  padding: 0.375rem 0.625rem;
  font-size: 0.875rem;
  color: var(--ui-text-muted);
}

/* The title of a group that holds the current page. */
[data-slot="itemWithChildren"] [aria-current="true"] {
  color: var(--ui-text-highlighted);
}

/* API symbols found by the filter outside the listed tree. */
.dy-sidebar-api-matches {
  margin: 0.5rem 0 0;
  padding: 0;
  list-style: none;
}
.dy-sidebar-api-match {
  display: flex;
  flex-direction: column;
  padding: 0.375rem 0.625rem;
  font-size: 0.875rem;
  color: var(--ui-text-muted);
  border-radius: calc(var(--ui-radius) * 1.5);
  overflow-wrap: anywhere;
}
.dy-sidebar-api-match:hover {
  color: var(--ui-text-highlighted);
}
.dy-sidebar-api-match-kind {
  font-size: 0.75rem;
  color: var(--ui-text-dimmed);
}

/* Page headings under the active sidebar entry: smaller muted links,
 * indented past the page link's own padding, h3 entries one step further
 * with a hairline guide. */
.dy-sidebar-toc,
.dy-sidebar-toc-children {
  margin: 0.125rem 0 0.375rem;
  padding-inline-start: 0.625rem;
  font-size: 0.8125rem;
  line-height: 1.35;
}
.dy-sidebar-toc-children {
  margin: 0;
  margin-inline-start: 0.375rem;
  padding-inline-start: 0.5rem;
  border-inline-start: 1px solid var(--ui-border);
}
.dy-sidebar-toc-link {
  display: block;
  padding: 0.25rem 0.625rem;
  color: var(--ui-text-muted);
  border-radius: calc(var(--ui-radius) * 1.5);
  transition: color 120ms ease;
}
.dy-sidebar-toc-link:hover {
  color: var(--ui-text-highlighted);
}
</style>
