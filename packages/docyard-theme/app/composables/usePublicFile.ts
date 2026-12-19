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
    if (import.meta.server) {
      // The public directory on disk where the server's own fetch does not
      // reach the files. The import stays in this branch, which the
      // browser's build leaves out, with the Node modules it reads.
      const readDisk =
        import.meta.dev || import.meta.prerender
          ? (await import("../../modules/runtime/server/publicDir"))
              .readPublicDir
          : undefined;
      return readPublicFile(event, path, baseURL, readDisk);
    }
    return (await $fetch(path, { baseURL, responseType: "text" })) as string;
  };
}
