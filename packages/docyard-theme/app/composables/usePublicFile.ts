import { readPublicFile } from "../utils/publicFile";

/**
 * Returns a reader for the site's own public files, such as the extracted API
 * JSON or a bibliography, for use while rendering and in the browser. The
 * server reads them as the Markdown server does (readPublicFile); the browser
 * fetches them from the site it shows.
 *
 * Call it before the first `await`: it reads the request, and Cloudflare
 * Workers lose Nuxt's context after one.
 */
export function usePublicFile(): (path: string) => Promise<string> {
  // Where the files are served: the site's base path.
  const baseURL = useRuntimeConfig().app.baseURL;
  const event = import.meta.server ? useRequestEvent() : undefined;
  return async (path) => {
    if (import.meta.server) return readPublicFile(event, path, baseURL);
    return (await $fetch(path, { baseURL, responseType: "text" })) as string;
  };
}
