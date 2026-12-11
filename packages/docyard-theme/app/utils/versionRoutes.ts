/**
 * The root route of each version in a DOCYARD_VERSIONS value that brings its
 * own content directory. Pages of past versions are not linked from the current
 * ones, so a static build prerenders them only if the crawler starts there.
 */
export function versionRoutes(raw: string | undefined): string[] {
  if (!raw) return [];
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return [];
  }
  if (!Array.isArray(parsed)) return [];
  return parsed
    .filter(
      (v): v is { slug: string } =>
        typeof v?.slug === "string" &&
        v.slug.length > 0 &&
        typeof v.contentDir === "string",
    )
    .map((v) => `/${v.slug}`);
}

/**
 * The slug of the first version slot in a DOCYARD_VERSIONS value (Markdoc's
 * `$docyard.version`), or "" on a single-version site.
 */
export function firstVersionSlug(raw: string | undefined): string {
  if (!raw) return "";
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return "";
  }
  if (!Array.isArray(parsed)) return "";
  const slug: unknown = parsed[0]?.slug;
  return typeof slug === "string" ? slug : "";
}
