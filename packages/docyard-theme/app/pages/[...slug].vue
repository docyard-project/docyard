<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { resolvePageType } from "~/utils/pageType";
import type { Hero } from "~/components/DocyardTemplateAbout.vue";
import type { TeamMember } from "~/components/DocyardTeamGrid.vue";
import type { Milestone } from "~/components/DocyardTimeline.vue";
import type { Contact } from "~/components/DocyardContactCard.vue";
import type { Paper } from "~/components/DocyardTemplatePaper.vue";
import type { InlineAuthor } from "~/components/DocyardAuthorByline.vue";
import { isAutoDerivedDescription } from "~/utils/leadParagraph";
import { unlistedHead } from "~/utils/unlisted";

definePageMeta({
  layout: "docs",
  // This route also catches the site's files, such as `/references.bib`. A
  // link to one leaves the router: the browser opens or downloads it.
  middleware: async (to) => {
    if (import.meta.server || useNuxtApp().isHydrating) return;
    if (!isFilePath(to.path)) return;
    const href = useRouter().resolve(to.fullPath).href;
    const page = await queryCollection("content").path(to.path).first();
    if (page) return;
    window.location.href = href;
    return false;
  },
});

const route = useRoute();
const appConfig = useAppConfig();

const { data: page } = await useAsyncData(route.path, () =>
  queryCollection("content").path(route.path).first(),
);
if (!page.value) {
  throw createError({
    statusCode: 404,
    statusMessage: "Page not found",
    fatal: true,
  });
}

const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const surround = useDocsSurround(
  navigation,
  computed(() => route.path),
);

// Prefetch the cross-reference index inside the page's Suspense boundary so the
// Markdown float/reference components (DocyardFigure / DocyardCrossRef /
// DocyardEquation) read it synchronously during render. Without this, the first
// such component triggers a late async `useAsyncData` fetch while hydrating,
// which suspends the subtree and produces a hydration mismatch.
await prefetchCrossrefs();
providePageBibliography(() => page.value?.body?.value);

const title = page.value.seo?.title || page.value.title;
const description = page.value.seo?.description || page.value.description;

useSeoMeta({
  title,
  ogTitle: title,
  description,
  ogDescription: description,
});

// @nuxt/content auto-fills `description` from the body's first paragraph
// when frontmatter omits one. <meta description>/OG tags aren't visibly
// duplicated by that, but re-showing the same text as the header subtitle
// would repeat the page's opening line verbatim — suppress the subtitle
// (only) when the two are identical.
const visibleDescription = computed(() =>
  isAutoDerivedDescription(page.value?.body, description)
    ? undefined
    : description,
);

// Eyebrow above the page title: the parent path segment, e.g.
// /docs/authoring/callouts → "Authoring", /docs/cli → "Docs".
const section = computed(() => {
  const segments = route.path.split("/").filter(Boolean);
  if (segments.length < 2) return "";
  const parent = segments[segments.length - 2]!;
  return parent.charAt(0).toUpperCase() + parent.slice(1);
});

// Optional page-level action buttons from frontmatter. @nuxt/content routes
// non-schema frontmatter into page.meta, so read it via usePageFrontmatter.
const frontmatter = usePageFrontmatter<{
  links?: Record<string, unknown>[];
  notebook?: boolean;
  type?: string;
  hero?: Hero;
  team?: TeamMember[];
  timeline?: Milestone[];
  contact?: Contact;
  lastUpdated?: string;
  paper?: Paper;
  date?: string;
  author?: string | InlineAuthor;
  tags?: string[];
  design?: string;
  class?: string;
  badge?: string;
  unlisted?: unknown;
}>(page);
// `unlisted: true` in the front matter asks search engines not to list the page.
useHead(() => unlistedHead(frontmatter.value));
const pageLinks = computed(() => frontmatter.value.links ?? []);
const pageType = computed(() =>
  resolvePageType(route.path, frontmatter.value.type, appConfig.docyard?.pages),
);

// Notebook-sourced pages (flagged by the ipynb module) render only the
// notebook: its first cell already supplies the title and intro, so the
// generated DocsPageHeader would duplicate them.
const isNotebook = computed(() => frontmatter.value.notebook === true);

// Edit link and extra links, shown on generic docs pages only (not on the
// typed templates), at the configured toc.bottom.placement.
const links = useTocBottomLinks(page);
const bottomPlacement = useTocBottomPlacement();
const showRail = useTocRail();

// The generic docs branch of the template below (every page type without a
// template of its own, and papers without `paper` frontmatter).
const isDocsBranch = computed(() => {
  const type = pageType.value;
  if (type === "paper") return !frontmatter.value.paper;
  return !["blog-post", "legal", "contact", "about"].includes(type);
});

// The page types that show the rail also publish their headings for the
// sidebar (toc.placement "sidebar") and their bottom links for the
// breadcrumb bar.
publishPageToc(
  () =>
    isDocsBranch.value || ["blog-post", "legal"].includes(pageType.value)
      ? page.value?.body?.toc?.links
      : [],
  () => (isDocsBranch.value ? links.value : []),
);

useDocyardOgImage(title, description, section.value || undefined);

// The Markdown of the page and its page actions (after the 404 check above).
const { markdownHref, showActions } = usePageMarkdown(
  page.value.path,
  frontmatter,
);
</script>

<template>
  <div
    class="dy-page-design-scope"
    :data-design="frontmatter?.design"
    :class="frontmatter?.class"
  >
    <div
      v-if="page && pageType === 'blog-post'"
      :data-badge="frontmatter.badge"
    >
      <DocyardTemplateBlogPost
        :page="page"
        :title="page.title!"
        :date="frontmatter.date"
        :author="frontmatter.author"
        :tags="frontmatter.tags"
      >
        <template v-if="showActions" #actions>
          <DocsPageActions :markdown-href="markdownHref" />
        </template>
      </DocyardTemplateBlogPost>
    </div>
    <div
      v-else-if="page && pageType === 'paper' && frontmatter.paper"
      :data-badge="frontmatter.badge"
    >
      <DocyardTemplatePaper :page="page" :paper="frontmatter.paper">
        <template v-if="showActions" #actions>
          <DocsPageActions :markdown-href="markdownHref" />
        </template>
      </DocyardTemplatePaper>
    </div>
    <div
      v-else-if="page && pageType === 'legal'"
      :data-badge="frontmatter.badge"
    >
      <DocyardTemplateLegal
        :page="page"
        :title="page.title!"
        :last-updated="frontmatter.lastUpdated"
      >
        <template v-if="showActions" #actions>
          <DocsPageActions :markdown-href="markdownHref" />
        </template>
      </DocyardTemplateLegal>
    </div>
    <div
      v-else-if="page && pageType === 'contact'"
      :data-badge="frontmatter.badge"
    >
      <DocyardTemplateContact
        :page="page"
        :title="page.title!"
        :contact="frontmatter.contact"
      >
        <template v-if="showActions" #actions>
          <DocsPageActions :markdown-href="markdownHref" />
        </template>
      </DocyardTemplateContact>
    </div>
    <div
      v-else-if="page && pageType === 'about'"
      :data-badge="frontmatter.badge"
    >
      <DocyardTemplateAbout
        :page="page"
        :title="page.title!"
        :description="visibleDescription"
        :hero="frontmatter.hero"
        :team="frontmatter.team"
        :timeline="frontmatter.timeline"
      >
        <template v-if="showActions" #actions>
          <DocsPageActions :markdown-href="markdownHref" />
        </template>
      </DocyardTemplateAbout>
    </div>
    <div
      v-else-if="page"
      :class="{ 'dy-notebook-page': isNotebook }"
      :data-badge="frontmatter.badge"
    >
      <!-- The header sits above the body/TOC grid so the collapsed TOC bar
           on phones comes after the title and lead paragraph. -->
      <DocsPageHeader
        v-if="!isNotebook"
        :title="page.title!"
        :description="visibleDescription"
        :section="section"
        :actions="bottomPlacement === 'header' ? links : []"
      >
        <template v-if="pageLinks.length" #links>
          <UButton
            v-for="(link, index) in pageLinks"
            :key="index"
            v-bind="link"
          />
        </template>
      </DocsPageHeader>

      <!-- Notebook-sourced pages skip DocsPageHeader (the notebook's own
         first cell supplies the title/intro) but still need a marker so
         readers know they're looking at a rendered notebook, not
         hand-authored prose. -->
      <DocsBreadcrumbs
        v-if="isNotebook && appConfig.docyard?.breadcrumbs === 'inline'"
        class="dy-notebook-breadcrumbs"
        :title="page.title"
        :actions="bottomPlacement === 'header' ? links : []"
      />
      <div v-if="isNotebook" class="dy-notebook-flag">
        <DocyardNotebookBadge />
      </div>

      <UPage class="dy-article">
        <div class="dy-column">
          <UPageBody class="docs-prose">
            <!-- Suspense gives MDCRenderer's async setup a boundary so hydration
               defers until component pre-loading resolves (prevents dev-mode
               "Property X not defined on instance" warnings). -->
            <Suspense>
              <ContentRenderer v-if="page" :value="page" />
            </Suspense>

            <DocsArticleFooter
              v-if="bottomPlacement === 'article'"
              :links="links"
            />

            <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />

            <USeparator v-if="surround[0] || surround[1]" />

            <DocsSurround :surround="surround" />
          </UPageBody>
        </div>

        <template v-if="showRail" #right>
          <DocsToc
            v-if="page.body?.toc?.links?.length"
            class="dy-toc"
            aria-label="On this page"
            highlight
            :title="appConfig.toc?.title"
            :links="page.body.toc.links"
            :bottom-links="bottomPlacement === 'rail' ? links : []"
            :bottom-title="appConfig.toc?.bottom?.title"
          />
          <!-- No headings: the rail's place stays empty, so the column sits
               where it does on every other page. -->
          <div v-else class="dy-toc dy-toc--empty" aria-hidden="true" />
        </template>
      </UPage>
    </div>
  </div>
</template>

<style scoped>
/* Takes the eyebrow row's place (see DocsPageHeader), so the notebook's
 * title lands close to where every other page's title does. The row grows
 * with the badge and keeps a gap below it, so the badge never touches the
 * title. */
.dy-notebook-flag {
  display: flex;
  align-items: center;
  min-height: calc(0.68rem * 1.2);
  margin-bottom: 0.625rem;
}
</style>
