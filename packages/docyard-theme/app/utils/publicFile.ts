import { joinURL } from "ufo";

// Cloudflare's binding for a site's static files.
interface AssetBinding {
  fetch(url: URL): Promise<Response>;
}

// What the reader needs of a request: Cloudflare's bindings, when it runs
// there.
export interface PublicFileEvent {
  context?: unknown;
}

// The binding finds a file by its path alone, but takes a whole address.
// Its origin is this fixed one, never the request's.
const ASSETS_ORIGIN = "https://assets.invalid";

/**
 * The text of one of the site's public files, such as an extracted API file
 * or a bibliography, as the server reads it for the HTML and the Markdown of
 * a page. `path` is below the site's base path `baseURL`.
 *
 * The sources, in order: Cloudflare's static assets; `readDisk`, which the
 * caller passes in development and while prerendering, where the next source
 * does not reach the public files (readPublicDir); and Nitro's fetch of the
 * path within the process, which reaches the static files a Node server
 * serves wherever it was started. None takes an address from the request, so
 * a request whose Host header names another site cannot choose where a file
 * comes from. Throws when no source has it.
 *
 * It imports nothing of Node, so the browser's build of the application,
 * which also holds it, has no Node module to leave out.
 */
export async function readPublicFile(
  event: PublicFileEvent | null | undefined,
  path: string,
  baseURL: string,
  readDisk?: (path: string) => Promise<string>,
): Promise<string> {
  const assets = (
    event?.context as { cloudflare?: { env?: { ASSETS?: AssetBinding } } }
  )?.cloudflare?.env?.ASSETS;
  if (assets) {
    try {
      const response = await assets.fetch(new URL(path, ASSETS_ORIGIN));
      if (response.ok) return await response.text();
    } catch {
      // Not among the static assets: read it below.
    }
  }
  if (readDisk) {
    try {
      return await readDisk(path);
    } catch {
      // Not on disk: ask the server's own static files.
    }
  }
  // A path starting with "/" never leaves the process (Nitro's localFetch).
  const local = joinURL(baseURL, path);
  if (!local.startsWith("/")) {
    throw new Error(`${path} is not a path of the site`);
  }
  return (await $fetch(local, {
    baseURL: "/",
    responseType: "text",
  })) as string;
}
