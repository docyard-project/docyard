import type { ComputedRef, MaybeRefOrGetter } from "vue";
import type { MarkdownSettings } from "../../nitro/markdown/settings";
import { prerenderRoute } from "../utils/apiRoute";
import {
  pageMarkdownAddress,
  pageMarkdownLinks,
  showsPageActions,
  type KnownPage,
} from "../utils/pageMarkdown";

/**
 * A page's Markdown: the alternate link in the head and, while prerendering,
 * the `.md` address the prerenderer writes next to the page.
 *
 * `path` is the page's path, or null for a page without Markdown.
 * `frontmatter` decides the page actions (`page_actions`) and, unless
 * `pages` is given, is the page's own: a content page announces by it.
 * `pages` are the content pages the Markdown depends on otherwise: the
 * hand-written page at an API page's address, or the pages a listing lists
 * (see pageMarkdownAddress). Call it after the page's 404 check.
 */
export function usePageMarkdown(
  path: MaybeRefOrGetter<string | null>,
  frontmatter?: MaybeRefOrGetter<Record<string, unknown> | null | undefined>,
  pages?: MaybeRefOrGetter<readonly KnownPage[]>,
): {
  markdownHref: ComputedRef<string | null>;
  showActions: ComputedRef<boolean>;
} {
  const runtime = useRuntimeConfig();
  const settings = runtime.public.docyardMarkdown as MarkdownSettings;
  const base = runtime.app.baseURL;
  const { catalog } = useApiManifest();

  const address = computed(() => {
    const pagePath = toValue(path);
    const known =
      pages === undefined
        ? pagePath === null
          ? []
          : [{ path: pagePath, frontmatter: toValue(frontmatter) ?? {} }]
        : toValue(pages);
    return pageMarkdownAddress(settings, catalog, pagePath, known);
  });
  const links = computed(() =>
    pageMarkdownLinks(address.value, base, settings.origin),
  );

  useHead(() => {
    const href = links.value.alternateHref;
    return href
      ? { link: [{ rel: "alternate", type: "text/markdown", href }] }
      : {};
  });

  // The prerenderer requests every address a page announces (Nuxt appends
  // it to x-nitro-prerender, without the base path), so a static build
  // writes the page's Markdown too. Nothing is announced outside a prerender.
  // Nuxt escapes the path with encodeURIComponent, and Nitro decodes it with
  // decodeURIComponent and then with decodeURI, so a "%25" survives and a
  // comma does not split the header. The path is spelled as the API page
  // routes are (prerenderRoute), and an address no route can carry is not
  // announced.
  const announced = address.value ? prerenderRoute(address.value) : null;
  if (import.meta.prerender && announced && useRequestEvent()) {
    prerenderRoutes(announced);
  }

  return {
    markdownHref: computed(() => links.value.markdownHref),
    showActions: computed(() =>
      showsPageActions(settings, toValue(frontmatter)),
    ),
  };
}
