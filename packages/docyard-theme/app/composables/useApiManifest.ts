import { manifest as built } from "#build/docyard-api-manifest.mjs";
import { apiCatalog, type ApiManifest } from "../utils/apiFile";

const manifest = built as ApiManifest;
const catalog = apiCatalog(manifest);

/**
 * The extracted APIs the build found (see modules/module.ts): the current site
 * version's APIs with their versions, each past site version's APIs, and the
 * route-parsing view of both.
 */
export function useApiManifest() {
  return { manifest, catalog };
}
