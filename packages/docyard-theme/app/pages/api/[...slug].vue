<script setup lang="ts">
import type { ContentNavigationItem, TocLink } from "@nuxt/content";
import type { ContentSurroundLink } from "@nuxt/ui";
import { joinURL } from "ufo";
import "~/assets/css/api.css";
import { pageDescription, pageTitle } from "~/utils/apiLabels";
import { collectProse } from "~/utils/apiProse";
import {
  parseProse,
  type MdcNode,
  type ProseHighlighter,
} from "~/utils/apiMarkdown";
import {
  apiContentPath,
  apiFileUrl,
  apiRedirect,
  canonicalUrl,
  middlewarePath,
  missingItemRedirect,
  parseApiRoute,
  showsContentPage,
  versionCanonicalPath,
} from "~/utils/apiRoute";
import { nestedModules, pageBlocks, pageOutline } from "~/utils/apiSections";
import { siblingSurround } from "~/utils/apiSurround";
import { openApiProse } from "~/utils/openApiSummary";
import {
  apiPageMarkdown,
  contentPathsOf,
  storedPageAt,
} from "~/utils/pageMarkdown";

// The pages of every API: /api/<name>/… (an unversioned API),
// /api/<name>/<version>/… (a versioned one), and /<site>/api/<name>/… (an
// API of a past site version; module.ts adds those routes).
//
// Every URL form of a page redirects to its canonical path (no trailing
// slash on an item, a slash on a version's index, no dotted segments,
// upper-case escapes) before anything renders. A versioned API's own path
// leads to its latest version, and so does a version the API does not have
// (see apiRedirect). The target is a router path: the router, and on the
// server navigateTo, put the site's base path before it.
// The server reads the path as the request spells it (see middlewarePath).
definePageMeta({
  layout: "docs",
  middleware: (to) => {
    const path = middlewarePath(
      to,
      import.meta.server ? useRequestEvent()?.node.req.url : undefined,
      useRuntimeConfig().app.baseURL,
    );
    const redirect = apiRedirect(path, useApiManifest().catalog);
    if (redirect) {
      return navigateTo(
        {
          path: redirect.path,
          query: to.query,
          hash: redirect.hash ?? to.hash,
        },
        { redirectCode: redirect.status, replace: true },
      );
    }
  },
});

const route = useRoute();
const appConfig = useAppConfig();
const { catalog } = useApiManifest();
const apiRoute = computed(() => parseApiRoute(route.path, catalog));
// Data keys follow the normalized path: the server and the browser can spell a
// reserved character differently in `route.path`, and a key that differs
// makes the browser discard what the server rendered.
const pageKey = apiRoute.value?.path ?? route.path;
const mount = computed(() => apiRoute.value?.mount ?? null);
const slug = computed(() => apiRoute.value?.slug ?? []);
// The versions of a versioned API; null for any other.
const versions = computed(() => {
  const m = mount.value;
  return m?.version ? (catalog.versions[m.name] ?? null) : null;
});

const { loadApiView, loadOpenApiOverview, hasItem } = useDocyardApi();
const siteConfig = useSiteConfig();
const showRail = useTocRail();

// What the page renders, computed on the server: the file itself never
// reaches the payload. The bare /api route has no current API.
const { data: view } = await useAsyncData(`api-view:${pageKey}`, () =>
  mount.value ? loadApiView(mount.value, slug.value) : Promise.resolve(null),
);
const generated = computed(() => !!view.value && !view.value.notFound);

// Whether the latest version has the page's item, for the canonical link of
// another version's page. Only the latest is read: reading every version
// for every page would multiply a build's file reads by the version count.
const itemId = computed(() =>
  generated.value ? (view.value?.item?.id ?? null) : null,
);
const { data: inLatest } = await useAsyncData(
  `api-in-latest:${pageKey}`,
  () => {
    const m = mount.value;
    const latest = versions.value?.latest;
    return m && latest && latest !== m.version && itemId.value
      ? hasItem({ ...m, version: latest }, itemId.value)
      : Promise.resolve(false);
  },
);

// A hand-authored page shows above an API's index (an overview with links
// into the reference): at /api, at an unversioned API's /api/<name>, and at
// a versioned API's /api/<name>/<version>, whose index route keeps a slash
// that content paths never have. A versioned API's own /api/<name> always
// redirects to its latest version, so a page there never shows, and so does
// a path that names a version the API lacks (see apiRedirect). A page also
// shows at any path of an unversioned API whose file cannot be read, and at
// any path below /api that names none of the site's APIs.
const { data: contentPage } = await useAsyncData(
  `api-content:${pageKey}`,
  () =>
    showsContentPage(apiRoute.value, view.value)
      ? queryCollection("content").path(apiContentPath(route.path)).first()
      : Promise.resolve(null),
);

// A hand-written page at the address of an API page that does not show it
// can still turn the page's Markdown off (`markdown: false`), as the
// Markdown server reads it; only its front matter is read. The page is
// found as the server finds it, by its path as written or decoded.
const { data: hiddenPage } = await useAsyncData(
  `api-markdown:${pageKey}`,
  async () => {
    if (!mount.value || showsContentPage(apiRoute.value, view.value))
      return null;
    const path = apiContentPath(pageKey);
    const rows = await queryCollection("content")
      .where("path", "IN", contentPathsOf(path))
      .select("path", "meta")
      .all();
    return storedPageAt(path, rows);
  },
);

// Nothing to show: no content page, and the API or the item does not exist.
// A version without the item (a link from another version, such as the
// version selector's) leads to that version's index; elsewhere the page is
// missing.
if (!generated.value && !contentPage.value) {
  const index =
    view.value && mount.value ? missingItemRedirect(mount.value) : null;
  if (index) {
    await navigateTo(
      { path: index, query: route.query },
      { redirectCode: 302, replace: true },
    );
  } else {
    throw createError({
      statusCode: 404,
      statusMessage: view.value ? "API item not found" : "API page not found",
      fatal: true,
    });
  }
}

// An OpenAPI file's index is one page of its own (summary and interactive
// viewer); its other items render like any item.
const openApiIndex = computed(() => {
  const v = view.value;
  return (
    !!v &&
    generated.value &&
    v.file.language === "openapi" &&
    !v.item &&
    !!v.file.spec
  );
});
const baseURL = useRuntimeConfig().app.baseURL;
const openApiSpecUrl = computed(() =>
  view.value?.file.spec && mount.value
    ? joinURL(baseURL, apiFileUrl(mount.value, view.value.file.spec))
    : "",
);

// The description and operations of an OpenAPI file's index; only that page
// shows them. Its prose is parsed with the rest of the page's prose below.
const { data: overview } = await useAsyncData(`api-overview:${pageKey}`, () =>
  openApiIndex.value && mount.value
    ? loadOpenApiOverview(mount.value)
    : Promise.resolve(null),
);

// Code in prose is colored by the Markdown parser's own highlighter, called
// in this process: its default asks a server route that static sites lack.
const highlighter: ProseHighlighter = async (code, lang, theme, options) => {
  try {
    const { default: highlight } = await import("#mdc-highlighter");
    return await highlight(code, lang, theme as never, options as never);
  } catch {
    return { tree: [{ type: "text", value: code }], className: "", style: "" };
  }
};

// All prose of the page is parsed in one pass, reduced to a fixed set of tags,
// and drawn by the Markdown components (see utils/apiMarkdown.ts).
const { data: prose } = await useAsyncData(`api-prose:${pageKey}`, async () => {
  const v = view.value;
  if (!v || v.notFound) return {};
  const texts = openApiIndex.value
    ? openApiProse(overview.value ?? null, v.file.securitySchemes)
    : collectProse(
        v.item ?? v.root,
        v.members,
        v.derived,
        v.aliases,
        v.item ? [] : v.index,
      );
  return parseProse(
    texts,
    mount.value!,
    (text, options) =>
      parseMarkdown(text, options as never) as Promise<{ body: MdcNode }>,
    highlighter,
  );
});

provideApiContext(() => ({
  mount: mount.value ?? { name: "", version: null, site: null },
  language: view.value?.file.language ?? "python",
  prose: prose.value ?? {},
}));

const blocks = computed(() => {
  const v = view.value;
  if (!v || !generated.value) return [];
  return pageBlocks({
    item: v.item,
    root: v.root,
    members: v.members,
    derived: v.derived,
    aliases: v.aliases,
    modules: nestedModules(v.index),
  });
});

// The outline of the generated body; a hand-authored page above it adds its
// own headings first.
const railLinks = computed<TocLink[]>(() => [
  ...(contentPage.value?.body?.toc?.links ?? []),
  ...(openApiIndex.value ? [] : (pageOutline(blocks.value) as TocLink[])),
]);
publishPageToc(() => railLinks.value);

// Metadata: the title in the notation of the page's heading, a plain-text
// description, and a canonical URL.
const subject = computed(() => view.value?.item ?? view.value?.root ?? null);
const title = computed(() =>
  view.value ? pageTitle(view.value.file, view.value.item) : "",
);
const description = computed(() =>
  view.value && generated.value ? pageDescription(view.value) : undefined,
);
const seoTitle = computed(() => contentPage.value?.title || title.value);
const seoDescription = computed(
  () => contentPage.value?.description || description.value,
);
useSeoMeta({
  title: seoTitle,
  ogTitle: seoTitle,
  description: seoDescription,
  ogDescription: seoDescription,
});
// The canonical URL is the item's own path, whatever form was requested. A
// page of a version other than the latest names the same item in the latest
// version, or the latest version's index when the item is not there, so only
// the latest is meant to be found.
const canonicalPath = computed(() => {
  const m = mount.value;
  if (!m || !generated.value) return apiRoute.value?.path ?? route.path;
  return versionCanonicalPath(
    m,
    versions.value,
    itemId.value,
    inLatest.value ?? false,
  );
});
useHead(() => {
  const href = canonicalUrl(siteConfig.url, baseURL, canonicalPath.value);
  return href ? { link: [{ rel: "canonical", href }] } : {};
});
// One social image per API. A card for every item would add hundreds of image
// renders to a build, which cost minutes and gigabytes for link previews of
// pages that are rarely shared one by one.
if (!view.value?.item) {
  useDocyardOgImage(seoTitle.value, seoDescription.value, "API reference");
}

// Previous and next: the item's siblings in its own API on a generated page,
// the navigation tree's neighbors on a hand-authored one.
const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const navSurround = useDocsSurround(
  navigation,
  computed(() => route.path),
);
const surround = computed<ContentSurroundLink[]>(() => {
  if (contentPage.value) return navSurround.value;
  const v = view.value;
  if (!v?.item) return [];
  return siblingSurround(
    mount.value!,
    v.siblings,
    v.item.id,
  ) as unknown as ContentSurroundLink[];
});

// The hand-authored page's cross-reference index must be loaded inside the
// page's Suspense boundary (see pages/[...slug].vue).
if (contentPage.value) await prefetchCrossrefs();
providePageBibliography(() => contentPage.value?.body?.value);

const headerTitle = computed(() => contentPage.value?.title || title.value);
// The title of an item, or of an API named after its package, is a code
// symbol; a hand-authored page's title is prose.
const headerTitleCode = computed(
  () =>
    generated.value &&
    !contentPage.value &&
    (!!view.value?.item || title.value === mount.value?.name),
);
const trailRoot = computed(
  () => view.value?.file.title || view.value?.file.name || "",
);
// The breadcrumb settings of the site show the item's trail (see
// DocsBreadcrumbs); without them this page draws its own.
const ownTrail = computed(
  () =>
    appConfig.docyard?.breadcrumbs !== "inline" &&
    appConfig.docyard?.breadcrumbs !== "bar",
);
// A versioned API's pages carry its version selector; an unversioned API and
// a past site version's API have none.
const selector = computed(() =>
  mount.value && versions.value && generated.value
    ? { mount: mount.value, versions: versions.value }
    : null,
);
// The Markdown of the page and its page actions. An API page has Markdown
// at its canonical address, which the hand-written page there can turn off;
// a hand-written page below /api that names no API is a content page.
const markdownSource = computed(() =>
  apiPageMarkdown({
    pageKey,
    mounted: !!mount.value,
    generated: generated.value,
    contentPage: contentPage.value && { ...contentPage.value },
    hiddenPage: hiddenPage.value && { ...hiddenPage.value },
  }),
);
const { markdownHref, showActions } = usePageMarkdown(
  () => markdownSource.value.path,
  () => markdownSource.value.frontmatter,
  () => markdownSource.value.pages,
);

const webhook = computed(
  () =>
    !!view.value?.item &&
    view.value.item.kind === "operation" &&
    view.value.ancestors.at(-1)?.subkind === "webhooks",
);
</script>

<template>
  <DocsOpenApi
    v-if="openApiIndex && view"
    :file-meta="view.file"
    :overview="overview ?? null"
    :spec-url="openApiSpecUrl"
  >
    <template v-if="selector" #links>
      <ApiVersionSelect v-bind="selector" :id="itemId" />
    </template>
    <template v-if="showActions" #actions>
      <DocsPageActions :markdown-href="markdownHref" />
    </template>
  </DocsOpenApi>

  <div v-else class="dy-page-design-scope dy-api-page">
    <!-- The summary of a generated page is Markdown, so it sits in the
         header's meta slot, styled as the header's description. -->
    <DocsPageHeader
      :title="headerTitle"
      :title-code="headerTitleCode"
      :description="contentPage?.description"
      section="API reference"
    >
      <template v-if="view && generated && subject && !contentPage" #meta>
        <p v-if="subject.summary" class="dh-description api-lead">
          <ApiMarkdown :text="subject.summary" inline />
        </p>
        <ApiTrail
          v-if="view.item && ownTrail"
          :ancestors="view.ancestors"
          :current="view.item.name"
          :root-label="trailRoot"
        />
        <ApiMeta
          :file="view.file"
          :item="subject"
          :index="!view.item"
          :webhook="webhook"
        />
      </template>
      <template v-if="selector" #links>
        <ApiVersionSelect v-bind="selector" :id="itemId" />
      </template>
    </DocsPageHeader>

    <UPage class="dy-article">
      <div class="dy-column">
        <UPageBody id="api-content" class="docs-prose api-page">
          <!-- A hand-authored page at this route comes first. -->
          <Suspense>
            <ContentRenderer v-if="contentPage" :value="contentPage" />
          </Suspense>
          <USeparator
            v-if="contentPage && generated"
            type="dashed"
            class="my-8"
          />

          <template v-if="view && generated">
            <DocsApiIndex v-if="!view.item" :view="view" :blocks="blocks" />
            <DocsApiItem v-else :view="view" :blocks="blocks" />
          </template>

          <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />

          <USeparator v-if="surround[0] || surround[1]" />
          <DocsSurround :surround="surround" />
        </UPageBody>
      </div>

      <template v-if="showRail" #right>
        <DocsToc
          v-if="railLinks.length"
          class="dy-toc"
          aria-label="On this page"
          highlight
          :title="appConfig.toc?.title"
          :links="railLinks"
        />
        <!-- No headings: the rail's place stays empty, so the column sits
             where it does on every other page. -->
        <div v-else class="dy-toc dy-toc--empty" aria-hidden="true" />
      </template>
    </UPage>
  </div>
</template>
