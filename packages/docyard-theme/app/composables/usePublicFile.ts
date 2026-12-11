import { joinURL } from "ufo";

// Cloudflare's binding for a site's static files.
interface AssetBinding {
  fetch(url: URL): Promise<Response>;
}

/**
 * Returns a reader for the site's own public files, such as the extracted API
 * JSON or a bibliography, for use while rendering and in the browser.
 *
 * Call it before the first `await`: it reads the request, and Cloudflare
 * Workers lose Nuxt's context after one.
 */
export function usePublicFile(): (path: string) => Promise<string> {
  const origin = import.meta.server ? useRequestURL().origin : undefined;
  // Where the files are served, under the site's base path.
  const baseURL = joinURL(origin ?? "", useRuntimeConfig().app.baseURL);
  const assets = import.meta.server
    ? (
        useRequestEvent()?.context as
          | { cloudflare?: { env?: { ASSETS?: AssetBinding } } }
          | undefined
      )?.cloudflare?.env?.ASSETS
    : undefined;

  return async (path) => {
    if (import.meta.server) {
      // A Worker has no files to read and cannot fetch its own address.
      if (assets) {
        const response = await assets.fetch(new URL(path, origin));
        if (response.ok) return await response.text();
      }
      // During prerendering, public/ assets are not served through the
      // internal fetch chain, so read them from the public directory:
      // `process.cwd()/public` is the site root while prerendering and
      // `.output/public` in a Node server.
      try {
        const { readFile } = await import("node:fs/promises");
        const { join } = await import("node:path");
        return await readFile(join(process.cwd(), "public", path), "utf8");
      } catch {
        // Not on disk: fetch it from this request's origin.
      }
    }
    return (await $fetch(path, {
      baseURL,
      responseType: "text",
    })) as string;
  };
}
