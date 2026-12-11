/**
 * Prefix root-relative asset paths with the app's base URL so content like
 * `![](/diagram.svg)` works on subpath deploys (e.g. GitHub Pages project
 * sites). External and relative URLs pass through unchanged.
 */
export function resolveAssetPath(src?: string): string | undefined {
  if (!src || !src.startsWith("/") || src.startsWith("//")) return src;
  const base = useRuntimeConfig().app.baseURL || "/";
  if (base === "/") return src;
  const normalizedBase = base.endsWith("/") ? base : base + "/";
  if (src.startsWith(normalizedBase)) return src;
  return normalizedBase.replace(/\/$/, "") + src;
}
