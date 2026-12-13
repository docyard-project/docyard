<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { inSearchIndex } from "./utils/apiFile";
import { entryDescription } from "./utils/apiSearch";
import { MAIN_CONTENT_ID } from "./utils/landmarks";
import { SEARCH_TEXT } from "./utils/searchStrings";
import {
  buildSearchNavigation,
  demoteRepeatedTitleSections,
} from "./utils/sidebarSections";

const appConfig = useAppConfig();
const siteName =
  appConfig.seo?.siteName || appConfig.docyard?.name || "Documentation";

// Read before the first await, which loses Nuxt's context on a Worker.
const route = useRoute();
const { manifest: apiManifest } = useApiManifest();

const navigationItems = await useSiteNavigation();
const { backend } = useSearchBackend();

// Only the default "content" backend needs the section index shipped to the
// client; the others query their own backend (Pagefind index / Algolia).
const { data: files } = useLazyAsyncData(
  "search",
  () =>
    backend.value === "content"
      ? queryCollectionSearchSections("content")
      : Promise.resolve([]),
  { server: false },
);

// The search palette's default listing follows the sidebar when it is
// grouped into sections (sidebar mode with header.sidebarSections): Home and
// the top-level pages under their section labels, then the nested groups,
// all in sidebar order. Otherwise the palette gets the navigation as is.
const sidebarSections = useSidebarSections(navigationItems);
const searchNavigation = computed(() => {
  const sections = sidebarSections.value;
  const grouped = sections.length > 1 || !!sections[0]?.label;
  return grouped
    ? (buildSearchNavigation(sections) as ContentNavigationItem[])
    : navigationItems.value;
});

const searchFiles = computed(() =>
  demoteRepeatedTitleSections(files.value ?? []),
);

// API symbols join the palette as one more group. They are built in the
// browser the first time the palette opens, and listed only once something
// is typed, so they do not bury the default listing.
const { entries: apiEntries, ensureLoaded: loadApiSearch } = useApiSearch();
const { open: searchOpen } = useContentSearch();
watch(searchOpen, (isOpen) => isOpen && loadApiSearch());
const searchGroups = computed(() =>
  apiEntries.value.length
    ? [
        {
          id: "api-symbols",
          label: SEARCH_TEXT.apiGroup,
          items: apiEntries.value.map((entry) => ({
            label: entry.qualified,
            suffix: entryDescription(entry),
            to: entry.href,
            icon: "i-lucide-braces",
            level: 2,
          })),
          postFilter: (query: string, items: unknown[]) => (query ? items : []),
        },
      ]
    : [],
);

// A root-relative asset path under the site's base URL (sites served from a
// subpath, such as a project page, need the prefix).
const appBaseURL = useRuntimeConfig().app.baseURL || "/";
function withAppBase(path: string): string {
  if (!path.startsWith("/") || path.startsWith("//")) return path;
  return `${appBaseURL.replace(/\/$/, "")}${path}`;
}

useHead({
  htmlAttrs: { lang: "en" },
  titleTemplate: (title) => (title ? `${title} · ${siteName}` : siteName),
  link: appConfig.docyard?.favicon
    ? [
        {
          rel: "icon",
          type: "image/svg+xml",
          href: withAppBase(appConfig.docyard.favicon),
        },
      ]
    : [],
});
useSeoMeta({
  ogSiteName: siteName,
  twitterCard: "summary_large_image",
});

// The static search index (Pagefind) reads only pages whose body is marked,
// once any page is. Every page is marked except the API pages that repeat
// another's: other versions than an API's latest, and past site versions'
// APIs.
useHead(() =>
  inSearchIndex(route.path, apiManifest)
    ? { bodyAttrs: { "data-pagefind-body": "" } }
    : {},
);

provide("navigation", navigationItems);
</script>

<template>
  <UApp>
    <AppSkipLink />
    <NuxtLoadingIndicator color="var(--ui-primary)" />

    <AppNetworkBar />

    <AppHeader />

    <!-- Shown on archived-version pages only; no-op in single-version mode. -->
    <AppArchivedBanner />

    <!-- The page's one main landmark; layouts and pages add none. It takes
         focus when the skip link is used. -->
    <UMain :id="MAIN_CONTENT_ID" tabindex="-1">
      <NuxtLayout>
        <NuxtPage />
      </NuxtLayout>
    </UMain>

    <AppFooter />

    <ClientOnly>
      <LazyUContentSearch
        v-if="backend === 'content'"
        :files="searchFiles"
        :navigation="searchNavigation"
        :groups="searchGroups"
        :title="SEARCH_TEXT.title"
        :description="SEARCH_TEXT.description"
      />
      <AppPagefindSearch v-else-if="backend === 'pagefind'" />
    </ClientOnly>
  </UApp>
</template>
