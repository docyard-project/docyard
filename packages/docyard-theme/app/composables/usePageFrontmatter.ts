import type { ComputedRef, Ref } from "vue";

/**
 * Merge a content page's frontmatter into one flat record.
 *
 * @nuxt/content v3's default `page` collection keeps schema fields (title,
 * description, body, seo, …) at the top level but routes any *non-schema*
 * frontmatter (e.g. our `hero`, `features`, `links`) into `page.meta`. This
 * merges `meta` over the top level so a field is readable regardless of which
 * bucket it lands in — and regardless of whether a consumer later adds a
 * collection schema. Centralizes a cast that was duplicated (and wrong, in
 * `[...slug].vue`) across pages.
 */
export function usePageFrontmatter<T extends Record<string, unknown>>(
  page: Ref<unknown>,
): ComputedRef<Partial<T>> {
  return computed(() => {
    const value = (page.value ?? {}) as Record<string, unknown> & {
      meta?: Record<string, unknown>;
    };
    return { ...value, ...(value.meta ?? {}) } as Partial<T>;
  });
}
