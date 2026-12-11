import type { ContentNavigationItem } from "@nuxt/content";
import { apiMountOfPath, apiNavLinks } from "../utils/apiFile";
import {
  buildApiNavNodes,
  markApiAncestors,
  mergeApiNav as mergeNodes,
  type ApiTreeRow,
} from "../utils/apiNav";
import { API_PREFIX, apiRoot } from "../utils/apiRoute";

/**
 * Sidebar nodes of the generated APIs of the current site version (a past
 * site version lists its own). Each API is one link, a versioned one to its
 * latest version, except the API the current route belongs to: it is nested
 * by module path with its types and their members in the route's own
 * version, and the chain of groups holding the current page is marked with
 * `aria-current`. The nodes are merged into the content navigation tree,
 * since the generated API routes live outside the content collection.
 *
 * Only the current API's tree is loaded (one `useAsyncData` keyed on the API
 * and its version), so the page payload of every other page stays one node
 * per API.
 *
 * Call it before the first `await` of the calling setup, then await the
 * result.
 */
export async function useDocyardApiNav() {
  const route = useRoute();
  const { loadApiTreeRows } = useDocyardApi();
  const { manifest } = useApiManifest();
  const { currentSlug } = useVersion();
  const current = computed(() => apiMountOfPath(route.path, manifest));
  const currentRoot = computed(() =>
    current.value ? apiRoot(current.value) : "",
  );

  // The rows travel with their API's root, so the nodes never nest the tree
  // of the previous API or version while the next one loads.
  const { data: tree } = await useAsyncData<{
    root: string;
    rows: ApiTreeRow[];
  } | null>(
    // One key per API and version: prerendering shares a result between
    // pages by its key, and a fixed key gave every page the first page's
    // (empty) tree.
    () => `api-tree:${currentRoot.value}`,
    async () => {
      const mount = current.value;
      if (!mount) return null;
      try {
        const rows = await loadApiTreeRows(mount);
        return rows ? { root: apiRoot(mount), rows } : null;
      } catch (err) {
        console.warn(`[docyard] no sidebar tree for API ${mount.name}:`, err);
        return null;
      }
    },
  );

  const apiNodes = computed(() => {
    const loaded = tree.value?.root === currentRoot.value ? tree.value : null;
    return markApiAncestors(
      buildApiNavNodes(
        apiNavLinks(manifest, currentSlug.value),
        current.value,
        loaded?.rows ?? null,
      ),
      route.path,
    );
  });

  /**
   * Merge the API nodes into `nav`: below the site version's hand-written
   * `/api` page (`/<site>/api` in a past site version) when it has one.
   */
  function mergeApiNav(
    nav: ContentNavigationItem[],
    nodes: ReturnType<typeof buildApiNavNodes>,
  ): ContentNavigationItem[] {
    const site = currentSlug.value;
    return mergeNodes(
      nav,
      nodes as never,
      site ? `/${site}${API_PREFIX}` : API_PREFIX,
    );
  }

  return { apiNodes, mergeApiNav };
}
