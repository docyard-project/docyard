<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { sidebarFilterShown } from "../utils/sidebarFilter";
import { activeTopLevelTitle } from "../utils/sidebarSections";

// Region above the sidebar navigation, in this order: the active top-level
// section's title (header.sidebarTitle), the search field and version
// picker (header.searchPlacement "sidebar", desktop sidebar only), and the
// filter input (header.sidebarFilter, only where the sidebar lists one
// section). Renders nothing when all are off.
// `navigation` is the full site tree the title is looked up in; the filter
// text is bound with v-model:filter.
const props = withDefaults(
  defineProps<{
    navigation: ContentNavigationItem[];
    // The mobile drawer passes false: the header keeps its own search
    // button and version picker there.
    withSearch?: boolean;
    // The drawer lists the whole site, so a section title there would only
    // repeat one of its headings.
    withTitle?: boolean;
  }>(),
  { withSearch: true, withTitle: true },
);
const filter = defineModel<string>("filter", { default: "" });

const appConfig = useAppConfig();
const route = useRoute();
const { backend } = useSearchBackend();

const showTitle = computed(
  () => props.withTitle && !!appConfig.header?.sidebarTitle,
);
// DocSearch (algolia) binds its own global shortcut per instance, so it
// stays in the header rather than mounting a second copy here.
const showSearch = computed(
  () =>
    props.withSearch &&
    appConfig.header?.searchPlacement === "sidebar" &&
    (backend.value === "content" || backend.value === "pagefind"),
);
const showFilter = computed(() => sidebarFilterShown(appConfig.header));
const visible = computed(
  () => showTitle.value || showSearch.value || showFilter.value,
);

// header.sidebarTitle true or "section": the active section's title (the
// active tab's label with header.navigation "tabs"), falling back to the
// site name. "site": always the site name, linked to the header's home
// target.
const siteTitle = computed(() => {
  const mode = appConfig.header?.sidebarTitle as boolean | string | undefined;
  return mode === "site";
});
const siteName = computed(
  () => appConfig.header?.title || appConfig.docyard?.name || "",
);
const { enabled: tabbed, active: activeTab } = useSectionTabs(
  toRef(props, "navigation"),
);
const sectionTitle = computed(() =>
  tabbed.value
    ? activeTab.value?.label
    : activeTopLevelTitle(props.navigation, route.path),
);
const title = computed(() =>
  siteTitle.value ? siteName.value : sectionTitle.value || siteName.value,
);
</script>

<template>
  <div v-if="visible" class="dy-sidebar-top">
    <template v-if="showTitle && !!title">
      <NuxtLink
        v-if="siteTitle"
        :to="appConfig.header?.to || '/'"
        class="dy-sidebar-title"
      >
        {{ title }}
      </NuxtLink>
      <p v-else class="dy-sidebar-title">{{ title }}</p>
    </template>
    <div v-if="showSearch" class="dy-sidebar-search">
      <template v-if="appConfig.header?.search">
        <UContentSearchButton
          v-if="backend === 'content'"
          :collapsed="false"
          class="dy-search-field"
        />
        <AppPagefindSearchButton v-else field class="dy-search-field" />
      </template>
      <AppVersionPicker full-width />
    </div>
    <input
      v-if="showFilter"
      v-model="filter"
      type="search"
      class="dy-sidebar-filter"
      placeholder="Filter pages"
      aria-label="Filter navigation"
      autocomplete="off"
      spellcheck="false"
    />
  </div>
</template>

<style>
.dy-sidebar-top {
  display: flex;
  flex-direction: column;
  gap: 0.625rem;
  padding-bottom: 0.25rem;
}

.dy-sidebar-title {
  font-weight: 600;
  font-size: 0.9375rem;
  color: var(--ui-text-highlighted);
  overflow-wrap: anywhere;
}

.dy-sidebar-search {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.dy-sidebar-search:empty {
  display: none;
}
.dy-sidebar-search .dy-search-field {
  width: 100%;
  justify-content: flex-start;
  font-weight: 400;
  color: var(--ui-text-muted);
}
.dy-sidebar-search .dy-search-field [data-slot="trailing"] {
  margin-inline-start: auto;
}

.dy-sidebar-filter {
  width: 100%;
  padding: 0.375rem 0.625rem;
  font-size: 0.875rem;
  color: var(--ui-text);
  background: var(--ui-bg);
  border: 1px solid var(--ui-border-accented);
  border-radius: calc(var(--ui-radius) * 1.5);
  outline: none;
}
.dy-sidebar-filter::placeholder {
  color: var(--ui-text-dimmed);
}
.dy-sidebar-filter:focus-visible {
  border-color: var(--ui-primary);
  box-shadow: 0 0 0 1px var(--ui-primary);
}
</style>
