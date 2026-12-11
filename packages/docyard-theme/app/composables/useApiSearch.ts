import { apiNavLinks } from "../utils/apiFile";
import type { ApiSearchEntry } from "../utils/apiSearch";

let loading: Promise<void> | undefined;

/**
 * Searchable symbols of every generated API of the current site version
 * (name, qualified path, kind, summary, link), each versioned API in its
 * latest version only. The entries are built in the browser from the
 * extracted files on first use, so no page carries them in its payload; call
 * `ensureLoaded` when a search or filter starts.
 */
export function useApiSearch() {
  const entries = useState<ApiSearchEntry[]>("docyard-api-search", () => []);
  const { loadApiSearchEntries } = useDocyardApi();
  const { manifest } = useApiManifest();

  function ensureLoaded(): Promise<void> {
    if (import.meta.server || entries.value.length || loading) {
      return loading ?? Promise.resolve();
    }
    const mounts = apiNavLinks(manifest, null).map((link) => link.mount);
    loading = loadApiSearchEntries(mounts).then((loaded) => {
      entries.value = loaded;
    });
    // A failed load may be retried by the next search.
    loading.catch(() => {
      loading = undefined;
    });
    return loading;
  }

  return { entries, ensureLoaded };
}
