export interface VersionSlot {
  slug: string;
  tag: string;
}

/**
 * Returns version context for the current route.
 *
 * In single-version mode (DOCYARD_VERSIONS not set), `versions` is empty and
 * `isMultiVersion` is false. All other properties reflect the "latest" state.
 *
 * In multi-version mode, `currentSlug` is the slug from the route prefix
 * (e.g. "v1.2" for route /v1.2/guide/foo) or null when on the latest docs.
 * `basePath` strips the version prefix so it can be used for cross-version
 * navigation (e.g. navigating from /v1.2/guide/foo to /guide/foo).
 */
export function useVersion() {
  const route = useRoute();
  const appConfig = useAppConfig();

  const versions = computed<VersionSlot[]>(
    () => (appConfig.docyard?.versions as VersionSlot[] | undefined) ?? [],
  );

  const isMultiVersion = computed(() => versions.value.length > 0);

  // The first path segment if it matches a known version slug.
  const currentSlug = computed<string | null>(() => {
    if (!isMultiVersion.value) return null;
    const first = route.path.split("/").filter(Boolean)[0] ?? "";
    return versions.value.some((v) => v.slug === first) ? first : null;
  });

  const isLatest = computed(() => currentSlug.value === null);

  // Route path with the version slug stripped; use this for equivalent-page
  // navigation across versions (falls back to "/" on version root pages).
  const basePath = computed(() => {
    const slug = currentSlug.value;
    if (!slug) return route.path;
    const after = route.path.slice(`/${slug}`.length) || "/";
    return after;
  });

  return { versions, isMultiVersion, currentSlug, isLatest, basePath };
}
