<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { resolvePageType } from "../utils/pageType";

const appConfig = useAppConfig();
const { footer, header, docyard } = appConfig;
// docyard.colorMode "light" or "dark" forces the mode, so the toggle hides.
const showColorToggle = computed(
  () =>
    !!appConfig.footer?.colorMode &&
    (appConfig.docyard?.colorMode ?? "auto") === "auto",
);
const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const logoName = useLogoName();

// Explicit footer.columns (Nix `site.footer.columns`, or a direct
// app.config override) keeps the multi-column sitemap layout for consumers
// who set it. The default -- nothing configured -- is a flat row of
// top-level section links instead: a lightweight cross-link row, not a
// full sitemap. A multi-column grid reads as a marketing-site footer
// bolted onto a docs page; the docs sites Docyard is closest in spirit to
// (VitePress, shadcn/ui) keep every page's footer this minimal.
const navLinks = computed(() => {
  const items = navigation?.value ?? [];
  return items
    .map((item) => ({
      label: item.title,
      to:
        item.page === false
          ? (item.children?.[0]?.path ?? item.path)
          : item.path,
    }))
    .filter((link): link is { label: string; to: string } => Boolean(link.to));
});

// In sidebar mode the left nav already lists every section on every page,
// so repeating it in the footer adds nothing. The footer instead keeps only
// site-level destinations: the contact page, legal pages, and the source
// repository. Contact and legal pages are found in the nav tree by the same
// rules that pick their page templates (the /contact and /legal/ path
// conventions plus any docyard.pages overrides), so no footer configuration
// is needed.
const { sidebarMode } = useNavigation();

interface MetaLink {
  label: string;
  to: string;
  external?: boolean;
}

function repoLabel(url: string): string {
  if (/github\.com/i.test(url)) return "GitHub";
  if (/gitlab\./i.test(url)) return "GitLab";
  if (/codeberg\.org/i.test(url)) return "Codeberg";
  return "Source";
}

const metaLinks = computed<MetaLink[]>(() => {
  const pageMap = docyard?.pages as
    | Parameters<typeof resolvePageType>[2]
    | undefined;
  const contact: MetaLink[] = [];
  const legal: MetaLink[] = [];
  const walk = (items: ContentNavigationItem[]) => {
    for (const item of items) {
      if (item.page !== false && item.path) {
        const type = resolvePageType(item.path, undefined, pageMap);
        if (type === "contact")
          contact.push({ label: item.title, to: item.path });
        else if (type === "legal")
          legal.push({ label: item.title, to: item.path });
      }
      if (item.children?.length) walk(item.children);
    }
  };
  walk(navigation?.value ?? []);
  const links = [...contact, ...legal];
  if (docyard?.repoUrl) {
    links.push({
      label: repoLabel(docyard.repoUrl),
      to: docyard.repoUrl,
      external: true,
    });
  }
  return links;
});

// Sidebar mode renders the compact one-row band unless the site configured
// explicit footer columns, which keep the full sitemap footer.
const compact = computed(() => sidebarMode.value && !footer?.columns?.length);

const topLinks = computed<MetaLink[]>(() =>
  sidebarMode.value ? metaLinks.value : navLinks.value,
);

const poweredByLabel = computed(() =>
  typeof footer?.poweredBy === "string"
    ? footer.poweredBy
    : "Powered by Docyard",
);
</script>

<template>
  <!-- Sidebar mode without explicit columns: one compact band holding the
       brand, the site-level links, then the credits and any actions. On
       phones the brand and actions share the first row and the links and
       credits wrap below them. -->
  <footer v-if="compact" class="dy-footer-band">
    <UContainer class="dy-footer-band-inner">
      <NuxtLink to="/" class="dy-footer-band-brand">
        <UColorModeImage
          v-if="header?.logo?.dark || header?.logo?.light"
          :light="header?.logo?.light || header?.logo?.dark || ''"
          :dark="header?.logo?.dark || header?.logo?.light || ''"
          :alt="logoName"
          class="h-6 w-auto shrink-0"
        />
        <AppLogo v-else />
      </NuxtLink>

      <nav
        v-if="metaLinks.length"
        aria-label="Footer"
        class="dy-footer-band-nav"
      >
        <NuxtLink
          v-for="link in metaLinks"
          :key="link.to"
          :to="link.to"
          :target="link.external ? '_blank' : undefined"
          :rel="link.external ? 'noopener' : undefined"
          class="dy-footer-nav-link"
        >
          {{ link.label }}
          <UIcon
            v-if="link.external"
            name="i-lucide-arrow-up-right"
            class="dy-footer-nav-external"
            aria-hidden="true"
          />
        </NuxtLink>
      </nav>

      <span
        v-if="footer?.credits || footer?.poweredBy"
        class="dy-footer-credits dy-footer-band-credits"
      >
        <a
          v-if="footer?.credits && footer?.authorUrl"
          class="dy-footer-project"
          :href="footer.authorUrl"
          target="_blank"
          rel="noopener"
          >{{ footer.credits }}</a
        >
        <span v-else-if="footer?.credits" class="dy-footer-project">{{
          footer.credits
        }}</span>
        <template v-if="footer?.credits && footer?.poweredBy"> · </template>
        <a
          v-if="footer?.poweredBy"
          class="dy-footer-poweredby"
          href="https://docyard-project.github.io"
          target="_blank"
          rel="noopener"
          >{{ poweredByLabel }}</a
        >
      </span>

      <div class="dy-footer-band-actions">
        <UColorModeButton v-if="showColorToggle" />
        <slot name="actions" />
        <template v-if="footer?.links">
          <UButton
            v-for="(link, index) of footer?.links"
            :key="index"
            v-bind="{ color: 'neutral', variant: 'ghost', ...link }"
          />
        </template>
      </div>
    </UContainer>
  </footer>

  <UFooter v-else>
    <template #top>
      <!-- UFooter renders the #top slot full-bleed (only the bottom row gets
           a container). Wrap in UContainer so the logo/links align with the
           header and the credits row below. -->
      <UContainer>
        <UFooterColumns
          v-if="footer?.columns?.length"
          :columns="
            (footer?.columns ?? []).map((col) => ({
              label: col.title,
              children: col.links,
            }))
          "
        >
          <template #left>
            <UColorModeImage
              v-if="header?.logo?.dark || header?.logo?.light"
              :light="header?.logo?.light || header?.logo?.dark || ''"
              :dark="header?.logo?.dark || header?.logo?.light || ''"
              :alt="logoName"
              class="h-6 w-auto shrink-0"
            />
            <AppLogo v-else />
            <p v-if="docyard?.description" class="dy-footer-description">
              {{ docyard.description }}
            </p>
          </template>
        </UFooterColumns>

        <div v-else class="dy-footer-top">
          <div class="dy-footer-brand">
            <UColorModeImage
              v-if="header?.logo?.dark || header?.logo?.light"
              :light="header?.logo?.light || header?.logo?.dark || ''"
              :dark="header?.logo?.dark || header?.logo?.light || ''"
              :alt="logoName"
              class="h-6 w-auto shrink-0"
            />
            <AppLogo v-else />
            <p v-if="docyard?.description" class="dy-footer-description">
              {{ docyard.description }}
            </p>
          </div>

          <nav
            v-if="topLinks.length"
            aria-label="Footer"
            class="dy-footer-nav"
            :class="{ 'dy-footer-nav--meta': sidebarMode }"
          >
            <NuxtLink
              v-for="link in topLinks"
              :key="link.to"
              :to="link.to"
              :target="link.external ? '_blank' : undefined"
              :rel="link.external ? 'noopener' : undefined"
              class="dy-footer-nav-link"
            >
              {{ link.label }}
              <UIcon
                v-if="link.external"
                name="i-lucide-arrow-up-right"
                class="dy-footer-nav-external"
                aria-hidden="true"
              />
            </NuxtLink>
          </nav>
        </div>
      </UContainer>
    </template>

    <template #left>
      <span class="dy-footer-credits">
        <a
          v-if="footer?.authorUrl"
          class="dy-footer-project"
          :href="footer.authorUrl"
          target="_blank"
          rel="noopener"
          >{{ footer?.credits }}</a
        >
        <span v-else class="dy-footer-project">{{ footer?.credits }}</span>
        <template v-if="footer?.credits && footer?.poweredBy"> · </template>
        <a
          v-if="footer?.poweredBy"
          class="dy-footer-poweredby"
          href="https://docyard-project.github.io"
          target="_blank"
          rel="noopener"
          >{{ poweredByLabel }}</a
        >
      </span>
    </template>

    <template #right>
      <UColorModeButton v-if="showColorToggle" />

      <!-- Extra controls a site adds to the bottom row (for example a theme
           switcher) render in normal flow here, so they never cover footer
           content the way a fixed-position overlay would. -->
      <slot name="actions" />

      <template v-if="footer?.links">
        <UButton
          v-for="(link, index) of footer?.links"
          :key="index"
          v-bind="{ color: 'neutral', variant: 'ghost', ...link }"
        />
      </template>
    </template>
  </UFooter>
</template>

<style scoped>
/* Default (no explicit footer.columns) minimal footer: brand block on one
 * side, a flat row of top-level section links on the other -- wraps to a
 * stacked layout on narrow viewports rather than a multi-column grid. */
.dy-footer-top {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1.5rem 3rem;
  padding-block: 1.75rem;
  /* Separates the brand/nav block from the credits row below with an
   * intentional line rather than bare whitespace -- otherwise the gap reads
   * as unfinished rather than deliberate. */
  border-bottom: 1px solid var(--ui-border);
}
.dy-footer-brand {
  max-width: 22rem;
}
.dy-footer-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.75rem;
  /* Centers the link text on the logo's own vertical center (24px tall)
   * rather than the taller brand block's top edge -- measured against the
   * rendered boxes, not eyeballed. */
  padding-top: 0.05rem;
}
.dy-footer-nav-link {
  font-size: 0.92rem;
  font-weight: 500;
  color: var(--ui-text-muted);
  transition: color 0.15s ease;
}
.dy-footer-nav-link:hover {
  color: var(--ui-primary);
}
/* Sidebar-mode meta links: a short row of site-level destinations, set a
 * step quieter than the section links they replace. */
.dy-footer-nav--meta {
  gap: 0.5rem 1.5rem;
}
.dy-footer-nav--meta .dy-footer-nav-link {
  display: inline-flex;
  align-items: center;
  gap: 0.15rem;
  font-size: 0.875rem;
}
.dy-footer-nav-external {
  width: 0.85em;
  height: 0.85em;
  opacity: 0.7;
}
.dy-footer-description {
  margin-top: 0.75rem;
  max-width: 24rem;
  font-size: 0.92rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
}
.dy-footer-credits {
  font-size: 0.85rem;
}
.dy-footer-project {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.dy-footer-poweredby {
  color: var(--ui-text-muted);
}
.dy-footer-credits a {
  text-decoration: none;
  transition: color 0.15s ease;
}
.dy-footer-credits a:hover {
  color: var(--ui-primary);
  text-decoration: underline;
}

/* Compact sidebar-mode band ------------------------------------------- */
.dy-footer-band-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.75rem;
  padding-block: 1.125rem;
}
.dy-footer-band-brand {
  display: inline-flex;
  align-items: center;
  min-width: 0;
  flex: 0 1 auto;
}
.dy-footer-band-nav {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 1.25rem;
  margin-inline-start: auto;
}
.dy-footer-band-nav .dy-footer-nav-link {
  display: inline-flex;
  align-items: center;
  gap: 0.15rem;
  font-size: 0.875rem;
}
.dy-footer-band-credits {
  color: var(--ui-text-muted);
  font-size: 0.8125rem;
}
.dy-footer-band-actions {
  display: flex;
  align-items: center;
  gap: 0.375rem;
}
.dy-footer-band-actions:empty {
  display: none;
}
/* Phones and narrow tablets: brand and actions on the first row, the links
 * and the credits on the rows below, all left-aligned. */
@media (max-width: 767.98px) {
  .dy-footer-band-inner {
    gap: 0.625rem 1.25rem;
  }
  .dy-footer-band-actions {
    order: 2;
    margin-inline-start: auto;
  }
  .dy-footer-band-nav {
    order: 3;
    flex-basis: 100%;
    margin-inline-start: 0;
    column-gap: 1rem;
  }
  .dy-footer-band-credits {
    order: 4;
  }
}
</style>

<style>
/* Same hairline treatment as the header's bottom edge and the sidebar's
 * right edge (see AppHeader.vue / docs.vue) -- one continuous border. */
footer {
  box-shadow: 0 -1px 0 0 var(--ui-border);
}

/* Column headings read as decorative labels by default (Nuxt UI's own
 * footer-columns theme); bump them so they clearly read as headings. */
footer [data-slot="label"] {
  font-size: 0.85rem !important;
  font-weight: 700 !important;
}

/* Link columns pack against the right edge of the footer, mirroring the
 * brand column on the left. Nuxt UI's auto-cols-fr stretches each column
 * across the remaining grid span instead, which left the lists floating
 * mid-footer. Scoped to the breakpoint where the columns render as a grid
 * (below it they stack vertically and stay left-aligned). */
@media (min-width: 1024px) {
  footer [class*="grid-flow-col"] {
    grid-auto-columns: max-content;
    justify-content: end;
    column-gap: clamp(3rem, 8vw, 6rem);
  }
}
</style>
