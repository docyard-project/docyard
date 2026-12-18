<script setup lang="ts">
import type { CommandPaletteGroup, CommandPaletteItem } from "@nuxt/ui";
import { pagefindAddress, type PagefindResultData } from "../utils/pagefind";
import { entryDescription, searchApiEntries } from "../utils/apiSearch";
import { SEARCH_TEXT } from "../utils/searchStrings";

// Pagefind search modal. Rendered (in place of UContentSearch) when
// `docyard.search.backend === "pagefind"`. Queries the static Pagefind index
// produced at build time and presents results in the same command-palette UI
// the default search uses, so the two backends look and behave alike.

const { open } = useSearchBackend();
const router = useRouter();

// Local result shape. Kept separate from Nuxt UI's CommandPaletteItem (which is
// deeply recursive and trips TS2589 when used as an assignment target here); we
// cast to it only at the :groups boundary below.
interface SearchItem {
  label: string;
  suffix: string;
  icon: string;
  onSelect: () => void;
}

const searchTerm = ref("");
const loading = ref(false);
const items = ref<SearchItem[]>([]);

// Guards against out-of-order async responses: a slow earlier query must not
// overwrite the results of a later one when the user types quickly.
let seq = 0;

defineShortcuts({
  meta_k: {
    usingInput: true,
    handler: () => {
      open.value = !open.value;
    },
  },
});

// Cached across the many stripHtml() calls per keystroke to avoid re-allocating.
let parser: DOMParser | undefined;

function stripHtml(value: string): string {
  // Pagefind excerpts contain <mark> tags and entities (&amp;, &#39;, …). Parse
  // into an inert document (DOMParser never executes scripts or loads
  // resources) and read textContent, which strips tags and decodes entities in
  // one step. Results only exist client-side, but guard SSR with a regex.
  if (import.meta.server) return value.replace(/<[^>]*>/g, "");
  parser ??= new DOMParser();
  return parser.parseFromString(value, "text/html").body.textContent ?? "";
}

function navigate(url: string) {
  open.value = false;
  // Pagefind names the page's file; the router takes its address.
  let path = pagefindAddress(url).replace(/^https?:\/\/[^/]+/, ""); // drop any origin
  // Pagefind URLs include the site base; strip it so the base-aware Vue Router
  // matches the route on subpath deploys (e.g. GitHub Pages project sites).
  const base = useRuntimeConfig().app.baseURL;
  if (base && base !== "/" && path.startsWith(base)) {
    path = "/" + path.slice(base.length).replace(/^\//, "");
  }
  router.push(path);
}

async function runSearch(term: string) {
  const id = ++seq;

  if (!term.trim()) {
    items.value = [];
    loading.value = false;
    return;
  }

  loading.value = true;
  try {
    const pagefind = await loadPagefind();
    if (!pagefind) {
      if (id === seq) items.value = [];
      return;
    }

    const response = await pagefind.search(term);
    if (id !== seq) return; // bail before the per-result fetches if superseded

    // Each data() call fetches a separate JSON fragment; the palette only shows
    // the top hits, so cap how many we resolve to avoid a request storm. Catch
    // per-result so one failed fragment doesn't sink the whole query.
    const pages = (
      await Promise.all(
        response.results.slice(0, 20).map((result) =>
          result.data().catch((err) => {
            console.error(
              "[docyard/pagefind] Failed to load result data:",
              err,
            );
            return null;
          }),
        ),
      )
    ).filter((page): page is PagefindResultData => page !== null);
    if (id !== seq) return; // a newer query superseded this one

    items.value = pages.flatMap((page) => {
      const top: SearchItem = {
        label: page.meta.title ?? page.url,
        suffix: stripHtml(page.excerpt),
        icon: "i-lucide-file-text",
        onSelect: () => navigate(page.url),
      };
      const sections: SearchItem[] = (page.sub_results ?? [])
        // The first sub_result mirrors the page itself (no anchor); skip it to
        // avoid a duplicate row next to the page-level entry above.
        .filter((sub) => sub.anchor)
        .map((sub) => ({
          label: sub.title,
          suffix: stripHtml(sub.excerpt),
          icon: "i-lucide-hash",
          onSelect: () => navigate(sub.url),
        }));
      return [top, ...sections];
    });
  } catch (err) {
    console.error("[docyard/pagefind] Search failed:", err);
    if (id === seq) items.value = [];
  } finally {
    // Always release the loading state, but only for the most recent query so a
    // stale rejection doesn't clear the spinner of an in-flight newer search.
    if (id === seq) loading.value = false;
  }
}

// API symbols are matched in the browser from the extracted files, so a
// name is found even where the static index has no entry for it (before the
// first build, or for a page the index left out).
const { entries: apiEntries, ensureLoaded: loadApiSearch } = useApiSearch();
const apiItems = computed<SearchItem[]>(() =>
  searchApiEntries(apiEntries.value, searchTerm.value, 8).map((entry) => ({
    label: entry.qualified,
    suffix: entryDescription(entry),
    icon: "i-lucide-braces",
    onSelect: () => navigate(entry.href),
  })),
);

const groups = computed<CommandPaletteGroup<CommandPaletteItem>[]>(() => [
  ...(apiItems.value.length
    ? [
        {
          id: "api-symbols",
          label: SEARCH_TEXT.apiGroup,
          ignoreFilter: true,
          items: apiItems.value as CommandPaletteItem[],
        },
      ]
    : []),
  {
    id: "pagefind",
    label: searchTerm.value ? `Results for "${searchTerm.value}"` : "Results",
    // Results are already ranked/filtered by Pagefind — don't re-filter them.
    ignoreFilter: true,
    items: items.value as CommandPaletteItem[],
  },
]);

let debounce: ReturnType<typeof setTimeout> | undefined;
watch(searchTerm, (term) => {
  if (term.trim()) loadApiSearch();
  clearTimeout(debounce);
  // Clear results immediately when the input is emptied; only debounce real
  // queries so fast typing doesn't fire a search per keystroke.
  if (!term.trim()) {
    runSearch("");
  } else {
    debounce = setTimeout(() => runSearch(term), 150);
  }
});

// Reset when the modal closes so reopening starts from a clean slate.
watch(open, (isOpen) => {
  if (!isOpen) {
    searchTerm.value = "";
    items.value = [];
    loading.value = false;
  }
});

// Clear a pending debounce so its callback can't touch state after unmount.
onBeforeUnmount(() => clearTimeout(debounce));
</script>

<template>
  <UModal
    v-model:open="open"
    :title="SEARCH_TEXT.title"
    :description="SEARCH_TEXT.description"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #content>
      <UCommandPalette
        v-model:search-term="searchTerm"
        :groups="groups"
        :loading="loading"
        placeholder="Search documentation…"
        @update:open="open = $event"
      >
        <template #empty>
          {{ searchTerm ? "No results found." : "Type to search." }}
        </template>
      </UCommandPalette>
    </template>
  </UModal>
</template>
