// Markdown that fails to prerender: the prerenderer's answer names the page
// and the cause, and the build fails listing each page (modules/markdown.ts).
// The build modules read this file, so it imports nothing.

// The answer to a request for Markdown that cannot be written: the page and
// the cause, on one line.
export function markdownFailureText(page: string, err: unknown): string {
  const cause = err instanceof Error ? err.message : String(err);
  return `the Markdown of ${page} cannot be written: ${cause.replace(/\s+/g, " ").trim()}\n`;
}

// What the theme reads of a route Nitro's prerenderer generated.
export interface PrerenderedRoute {
  route: string;
  contentType?: string;
  contents?: string;
  error?: { statusCode?: number; message?: string };
}

// The files that hold Markdown: each page's `.md` and the LLM files.
function holdsMarkdown(path: string): boolean {
  return (
    path.endsWith(".md") || path === "/llms.txt" || path === "/llms-full.txt"
  );
}

// The address (without the base path) and the cause of a Markdown file the
// prerenderer failed to write, or null for any other route. Only a server
// error counts: a 404 is a link to a file the site does not have. The cause
// is the plain-text answer (markdownFailureText), or the status.
export function failedMarkdown(
  route: PrerenderedRoute,
  baseURL: string,
): { path: string; cause: string } | null {
  const base = baseURL.replace(/\/+$/, "");
  const path =
    base && route.route.startsWith(`${base}/`)
      ? route.route.slice(base.length)
      : route.route;
  if (!holdsMarkdown(path)) return null;
  if (!route.error || (route.error.statusCode ?? 500) < 500) return null;
  const text = route.contentType?.startsWith("text/plain")
    ? route.contents?.trim()
    : undefined;
  return {
    path,
    cause:
      text ||
      route.error.message ||
      `status ${route.error.statusCode ?? "unknown"}`,
  };
}

// The error of a build in which Markdown failed: each address and its cause.
export function markdownFailuresMessage(
  failures: ReadonlyMap<string, string>,
): string {
  const count = failures.size === 1 ? "1 page" : `${failures.size} pages`;
  return [
    `[docyard:theme] the Markdown of ${count} could not be written:`,
    ...[...failures].map(([path, cause]) => `  ${path}: ${cause}`),
  ].join("\n");
}
