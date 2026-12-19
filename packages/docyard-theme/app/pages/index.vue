<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import type { DocyardHeroLink } from "~/components/DocyardHero.global.vue";
import { resolvePageType } from "~/utils/pageType";
import { isAutoDerivedDescription } from "~/utils/leadParagraph";
import { unlistedHead } from "~/utils/unlisted";
import { firstNavigationPath } from "~/utils/siteNavigation";
import type { Paper } from "~/components/DocyardTemplatePaper.vue";

const { data: page } = await useAsyncData("index", () =>
  queryCollection("content").path("/").first(),
);
if (!page.value) {
  throw createError({
    statusCode: 404,
    statusMessage: "Page not found",
    fatal: true,
  });
}

// Prefetch the cross-reference index inside the page's Suspense boundary so any
// Markdown float/reference components in the body resolve it synchronously
// during render rather than triggering a late async fetch that mismatches on
// hydration (see the note in pages/[...slug].vue).
await prefetchCrossrefs();
providePageBibliography(() => page.value?.body?.value);

const appConfig = useAppConfig();
const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");

// In "sidebar" nav mode the default layout wraps this page in the docs
// layout's left nav (see layouts/default.vue). The landing then sits in the
// docs content column, so it drops its own container gutters (the column
// already has them) and tightens the gap between the hero and the body.
const { sidebarMode: inColumn } = useNavigation();

const title = page.value.seo?.title || page.value.title;
const description = page.value.seo?.description || page.value.description;

// Optional `hero` / `features` frontmatter drives the landing. Everything is
// optional with sensible fallbacks, so a zero-config site still gets a
// composed, polished page rather than a raw markdown dump. The hero itself
// (layout variants, figure, badge, …) lives in DocyardHero; this page only
// maps frontmatter onto its props.
type Feature = { name?: string; description?: string };
type Hero = {
  variant?: string;
  eyebrow?: string;
  lead?: string;
  badge?: string | { label: string; to?: string };
  specs?: string[];
  links?: DocyardHeroLink[];
  image?: { src: string; alt?: string; dark?: string };
  terminal?: string;
  background?: "none" | "network";
};

// `hero` and `features` are non-schema frontmatter, which @nuxt/content routes
// into `page.meta` — usePageFrontmatter merges that back to the top level.
const frontmatter = usePageFrontmatter<{
  hero?: Hero;
  features?: Feature[];
  type?: string;
  paper?: Paper;
  design?: string;
  class?: string | Record<string, boolean> | string[];
  unlisted?: unknown;
}>(page);
const hero = computed<Hero>(() => frontmatter.value.hero ?? ({} as Hero));
const features = computed<Feature[]>(() => frontmatter.value.features ?? []);
const pageType = computed(() =>
  resolvePageType("/", frontmatter.value.type, appConfig.docyard?.pages),
);

const eyebrow = computed(
  () => hero.value.eyebrow || appConfig.docyard?.name || "",
);
const visibleDescription = computed(() =>
  isAutoDerivedDescription(page.value?.body, description)
    ? undefined
    : description,
);
const lead = computed(() => hero.value.lead || visibleDescription.value);
const specs = computed(() => hero.value.specs ?? []);

// Default CTAs: "Get started" → the first navigation section, "GitHub" → the
// configured repo. The injected navigation already excludes the root and the
// past site versions (currentSiteNavigation); the landing page's Markdown
// takes the same entry.
const fallbackLinks = computed<DocyardHeroLink[]>(() => {
  const links: DocyardHeroLink[] = [];
  const firstPath = firstNavigationPath(navigation?.value ?? []);
  if (firstPath) {
    links.push({
      label: "Get started",
      to: firstPath,
      trailingIcon: "i-lucide-arrow-right",
    });
  }
  const repo = appConfig.docyard?.repoUrl;
  if (repo) {
    links.push({
      label: "GitHub",
      to: repo,
      target: "_blank",
      icon: "i-simple-icons-github",
      color: "neutral",
      variant: "outline",
    });
  }
  return links;
});

const actions = computed<DocyardHeroLink[]>(() =>
  hero.value.links?.length ? hero.value.links : fallbackLinks.value,
);

const pad = (n: number) => String(n).padStart(2, "0");

// "On this page" rail in sidebar mode, configured like the docs pages' rail
// (app config `toc`): its title, plus the optional edit link and extra links
// shown under it on wide screens, as on docs pages (pages/[...slug].vue).
// The landing never shows breadcrumbs, so a "header" placement falls back
// to the article footer here.
const tocLinks = useTocBottomLinks(page);
const bottomPlacement = useTocBottomPlacement(false);
const showRail = useTocRail();
const hasToc = computed(() => Boolean(page.value?.body?.toc?.links?.length));
publishPageToc(
  () => (inColumn.value ? page.value?.body?.toc?.links : []),
  () => (inColumn.value ? tocLinks.value : []),
);

// The landing page is the site root; suppress the global "· siteName"
// suffix so its title is just the page title.
useHead({ titleTemplate: null });
// `unlisted: true` in the front matter asks search engines not to list the page.
useHead(() => unlistedHead(frontmatter.value));
useSeoMeta({
  title,
  ogTitle: title,
  description,
  ogDescription: description,
});

useDocyardOgImage(title, description);

// The Markdown of the page and its page actions (after the 404 check above).
const { markdownHref, showActions } = usePageMarkdown("/", frontmatter);
</script>

<template>
  <div
    class="dy-page-design-scope"
    :data-design="frontmatter.design"
    :class="frontmatter.class"
  >
    <DocyardTemplatePaper
      v-if="pageType === 'paper' && frontmatter.paper"
      :page="page"
      :paper="frontmatter.paper"
    >
      <template v-if="showActions" #actions>
        <DocsPageActions :markdown-href="markdownHref" />
      </template>
    </DocyardTemplatePaper>
    <div v-else class="dy-landing" :class="{ 'dy-landing--column': inColumn }">
      <UContainer>
        <!-- Without a hero the title shows as on a docs page. -->
        <DocsPageHeader v-if="hero.variant === 'none'" :title="title" />
        <DocyardHero
          v-else
          :variant="hero.variant"
          :title="title"
          :eyebrow="eyebrow"
          :lead="lead"
          :badge="hero.badge"
          :specs="specs"
          :links="actions"
          :image="hero.image"
          :terminal="hero.terminal"
          :background="hero.background"
        />

        <!-- Features as a numbered specimen list. One <h2> labels the section;
           items are a <dl> (term/description), so feature names don't pollute
           the document outline. In sidebar mode the list moves into the
           text column below (see the dy-article block). -->
        <section v-if="features.length && !inColumn" class="specimens">
          <Eyebrow as="h2" label="Capabilities" class="specimens-head" />
          <dl class="spec-list">
            <div v-for="(feature, index) in features" :key="index" class="spec">
              <span class="spec-index" aria-hidden="true">{{
                pad(index + 1)
              }}</span>
              <dt class="spec-name">{{ feature.name }}</dt>
              <dd class="spec-desc">{{ feature.description }}</dd>
            </div>
          </dl>
        </section>
      </UContainer>

      <!-- Sidebar mode: below the hero, the features and the markdown body
           share the docs pages' text column, with the same "On this page"
           rail beside them when the body has headings. -->
      <UPage v-if="inColumn" class="dy-article quickstart">
        <div class="dy-column">
          <section v-if="features.length" class="specimens">
            <Eyebrow as="h2" label="Capabilities" class="specimens-head" />
            <dl class="spec-list">
              <div
                v-for="(feature, index) in features"
                :key="index"
                class="spec"
              >
                <span class="spec-index" aria-hidden="true">{{
                  pad(index + 1)
                }}</span>
                <dt class="spec-name">{{ feature.name }}</dt>
                <dd class="spec-desc">{{ feature.description }}</dd>
              </div>
            </dl>
          </section>

          <UPageBody class="docs-prose">
            <Suspense>
              <ContentRenderer v-if="page" :value="page" />
            </Suspense>

            <DocsArticleFooter
              v-if="bottomPlacement === 'article'"
              :links="tocLinks"
            />

            <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />
          </UPageBody>
        </div>

        <!-- A body without headings gets no rail, so it is centered instead of
             leaving an empty column beside it. -->
        <template v-if="showRail && hasToc" #right>
          <DocsToc
            class="dy-toc"
            aria-label="On this page"
            highlight
            :title="appConfig.toc?.title"
            :links="page?.body?.toc?.links ?? []"
            :bottom-links="bottomPlacement === 'rail' ? tocLinks : []"
            :bottom-title="appConfig.toc?.bottom?.title"
          />
        </template>
      </UPage>

      <!-- Remaining prose (e.g. Quick start) from the markdown body. -->
      <UContainer v-else class="quickstart">
        <UPageBody class="docs-prose">
          <!-- Suspense gives MDCRenderer's async setup (component pre-loading) a
             boundary to wait behind, preventing hydration mismatches and the
             "Property X not defined on instance" Vue warnings in dev mode. -->
          <Suspense>
            <ContentRenderer v-if="page" :value="page" />
          </Suspense>

          <DocsPageActions v-if="showActions" :markdown-href="markdownHref" />
        </UPageBody>
      </UContainer>
    </div>
  </div>
</template>

<style scoped>
/* Specimen feature list ------------------------------------------------ */
.specimens {
  padding-bottom: var(--space-xl);
}
.specimens-head {
  margin-bottom: var(--space-md);
}
.spec-list {
  list-style: none;
  margin: 0;
  padding: 0;
  border-top: 1px solid var(--ui-border);
}
.spec {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.4rem 0;
  padding-block: var(--space-sm);
  border-bottom: 1px solid var(--ui-border);
}
@media (min-width: 820px) {
  .spec {
    grid-template-columns: 2.25rem minmax(9rem, 14rem) minmax(0, 60ch);
    align-items: baseline;
    column-gap: 1.5rem;
  }
}
.spec-index {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.8rem;
  color: var(--ui-primary);
  font-variant-numeric: tabular-nums;
}
.spec-name {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.15rem;
  line-height: 1.25;
  color: var(--ui-text-highlighted);
  font-variation-settings: var(--fvs-heading);
}
.spec-desc {
  margin: 0;
  font-family: var(--font-sans);
  font-size: 0.98rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
  text-wrap: pretty;
}

/* Quick start (markdown body) ------------------------------------------ */
.quickstart {
  padding-bottom: clamp(4rem, 10vw, 7rem);
}
.quickstart:not(.dy-article) :deep(.docs-prose) {
  max-width: 44rem;
}

/* Sidebar nav mode: the docs column already provides the gutters, so both
 * containers go flush with it (the hero then lines up with docs page titles),
 * and the body follows the hero closely enough to start above the fold. */
.dy-landing--column > * {
  padding-inline: 0;
}
.dy-landing--column .specimens {
  padding-bottom: var(--space-md);
}
.dy-landing--column .quickstart :deep(.docs-prose) {
  margin-top: 0;
}
</style>
