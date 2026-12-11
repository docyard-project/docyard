import type { ApiView, DocyardFile } from "../types/docyard-api";
import { parseApiFile } from "../utils/apiFile";
import { createApiFileCache } from "../utils/apiFileCache";
import { buildApiTreeRows, type ApiTreeRow } from "../utils/apiNav";
import { apiFileUrl, type ApiMount } from "../utils/apiRoute";
import { buildApiSearchEntries, type ApiSearchEntry } from "../utils/apiSearch";
import { buildApiView, indexApiFile, type ApiIndex } from "../utils/apiView";
import {
  buildOpenApiOverview,
  type OpenApiOverview,
} from "../utils/openApiSummary";

/**
 * Parsed files with their lookup tables, keyed by the file's URL (one per API,
 * version, and site version). Rendering every page of an API would otherwise
 * read and parse its file once per page. Only the most recently used files
 * are kept, since a site with many versions has many files; a prerender
 * works through one API version at a time. Outside development an entry is
 * reused without reading the file again; in development only while the
 * file's text is unchanged (see createApiFileCache).
 */
const indexes = createApiFileCache<ApiIndex>({
  dev: import.meta.dev,
  max: 32,
  parse: (text, path) => indexApiFile(parseApiFile(text, path)),
});

/**
 * Reads and interprets the extracted API files (`<name>.docs.json`) of the
 * API at a mount: an API of the current site version, one version of a
 * versioned API, or an API of a past site version.
 *
 * Call it in a component's or composable's setup before the first `await`: it
 * reads the request (see usePublicFile).
 */
export function useDocyardApi() {
  const read = usePublicFile();

  function loadIndex(mount: ApiMount): Promise<ApiIndex | null> {
    return indexes.load(apiFileUrl(mount), read);
  }

  /** The whole file, for building navigation and search entries. */
  async function loadFile(mount: ApiMount): Promise<DocyardFile | null> {
    return (await loadIndex(mount))?.file ?? null;
  }

  /**
   * What the page `<slugSegments>` of the API at `mount` renders. Only this
   * view, never the file, belongs in the page payload, so compute it inside
   * the handler of `useAsyncData` and return it from there.
   *
   * `slugSegments` are the still-encoded path segments after the API's root
   * (taken from the route's path, not from its decoded params). A trailing
   * slash and the dotted form are accepted; the page redirects them to the
   * canonical path using `canonicalSlug`. Null means the API has no readable
   * file.
   */
  async function loadApiView(
    mount: ApiMount,
    slugSegments: string[],
  ): Promise<ApiView | null> {
    const index = await loadIndex(mount);
    return index ? buildApiView(index, slugSegments) : null;
  }

  /**
   * Whether the API at `mount` has the item `id`. The canonical link of a
   * version's page asks it of the latest version.
   */
  async function hasItem(mount: ApiMount, id: string): Promise<boolean> {
    return !!(await loadIndex(mount))?.byId.has(id);
  }

  /** The sidebar rows of the API at `mount` (see buildApiTreeRows). */
  async function loadApiTreeRows(
    mount: ApiMount,
  ): Promise<ApiTreeRow[] | null> {
    const file = await loadFile(mount);
    return file ? buildApiTreeRows(file) : null;
  }

  /** Search entries of the APIs at `mounts`; one that cannot be read is skipped. */
  async function loadApiSearchEntries(
    mounts: readonly ApiMount[],
  ): Promise<ApiSearchEntry[]> {
    const lists = await Promise.all(
      mounts.map(async (mount) => {
        try {
          const file = await loadFile(mount);
          return file ? buildApiSearchEntries(file, mount) : [];
        } catch (err) {
          console.warn(`[docyard] API search skips ${mount.name}:`, err);
          return [];
        }
      }),
    );
    return lists.flat();
  }

  /** The description and operations of the OpenAPI file at `mount`. */
  async function loadOpenApiOverview(
    mount: ApiMount,
  ): Promise<OpenApiOverview | null> {
    const file = await loadFile(mount);
    return file ? buildOpenApiOverview(file, mount) : null;
  }

  return {
    loadFile,
    loadApiView,
    hasItem,
    loadApiTreeRows,
    loadApiSearchEntries,
    loadOpenApiOverview,
  };
}
