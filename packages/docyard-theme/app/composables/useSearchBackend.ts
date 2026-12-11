export type SearchBackend = "content" | "pagefind" | "algolia";

export interface AlgoliaConfig {
  appId: string;
  apiKey: string;
  indexName: string;
}

/**
 * Single source of truth for the active search backend.
 *
 * The backend is read from `app.config` (`docyard.search.backend`) so consumers
 * select it without touching component code. "content" is the default and keeps
 * the existing Nuxt Content search untouched. The shared `open` state lets the
 * header trigger and the custom (Pagefind) modal coordinate without prop
 * drilling — the "content" backend instead relies on Nuxt UI's own
 * `UContentSearch` open state, so this ref is only used by the Pagefind path.
 */
export function useSearchBackend() {
  const appConfig = useAppConfig();

  const backend = computed<SearchBackend>(
    () => (appConfig.docyard?.search?.backend as SearchBackend) ?? "content",
  );

  const algolia = computed<AlgoliaConfig | undefined>(
    () => appConfig.docyard?.search?.algolia as AlgoliaConfig | undefined,
  );

  const open = useState<boolean>("docyard-search-open", () => false);

  return { backend, algolia, open };
}
