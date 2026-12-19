export type NavLink = {
  label?: string;
  icon?: string;
  to?: string;
  href?: string;
  target?: string;
  "aria-label"?: string;
};

export type FooterColumn = {
  title: string;
  links: { label: string; to: string }[];
};

const hooks = (kind: string, names: string[]) =>
  Object.fromEntries(names.map((name) => [name, `dy-${kind}-${name}`]));
const VARIANT_HOOKS = {
  variant: hooks("variant", [
    "solid",
    "outline",
    "soft",
    "subtle",
    "ghost",
    "link",
  ]),
  color: hooks("color", [
    "primary",
    "secondary",
    "tertiary",
    "quaternary",
    "success",
    "info",
    "warning",
    "error",
    "neutral",
  ]),
};
// An alert's outer element is its `root` slot, which a plain variant class
// does not reach, so its hooks are added as compound variants.
const ROOT_HOOKS = [
  ...["solid", "outline", "soft", "subtle"].map((variant) => ({
    variant: variant as "solid",
    class: { root: `dy-variant-${variant}` },
  })),
  ...Object.keys(VARIANT_HOOKS.color).map((color) => ({
    color: color as "primary",
    class: { root: `dy-color-${color}` },
  })),
];

export default defineAppConfig({
  // Nuxt UI palette. `primary`/`secondary`/`tertiary`/`quaternary` and the
  // status aliases (`info`/`success`/`warning`/`error`) point at the matching
  // --color-*-* ramps defined in main.css (see also nuxt.config.ts's
  // ui.theme.colors, which registers tertiary/quaternary as real component
  // color variants) — without the status entries Nuxt UI falls back to stock
  // Tailwind blue/green/yellow/red, which are far more saturated than the
  // editorial ramps. `neutral: "stone"` is a warm gray that harmonizes with
  // the serif aesthetic. Consumers can override any of these in their own
  // app.config.
  ui: {
    colors: {
      primary: "primary",
      secondary: "secondary",
      tertiary: "tertiary",
      quaternary: "quaternary",
      info: "info",
      success: "success",
      warning: "warning",
      error: "error",
      neutral: "stone",
    },
    // Stable hooks for a component's variant and color. Nuxt UI marks them
    // only with utility classes (bg-primary and the like), which a design's
    // stylesheet should not depend on, so each variant and color also adds
    // one class of its own: .dy-variant-<variant> and .dy-color-<color>.
    button: { variants: VARIANT_HOOKS },
    badge: { variants: VARIANT_HOOKS },
    alert: { compoundVariants: ROOT_HOOKS },
    // Cancel Nuxt UI's default sticky-footer min-height (pins <main> to fill
    // the viewport below the header). Across a multi-page docs site, content
    // length varies a lot page to page; stretching short pages to full
    // viewport height leaves a large, awkward gap before the footer instead
    // of the footer following content directly.
    main: {
      base: "min-h-0",
    },
    // Neither UHeader's content row nor UFooter's bottom row cap their own
    // width by default (only padding) -- on a wide viewport the header/
    // footer edges drift apart from the main content area, which docs.vue
    // caps at the same --ui-container width. Capping+centering both here
    // keeps every horizontal band (header, main content, footer) aligned to
    // one consistent page width instead of three different ones.
    header: {
      slots: { header: "max-w-(--ui-container) mx-auto" },
    },
    footer: {
      slots: { container: "max-w-(--ui-container) mx-auto" },
    },
    // Extra breathing room between top-level sidebar entries. Only the
    // top-level <ul> uses the `list` slot -- nested sections render their
    // own `root` (see docs.vue's aside border comment), so this leaves
    // sub-item spacing untouched. Merged with (not replacing) the default
    // list classes via Nuxt UI's twMerge.
    contentNavigation: {
      slots: {
        list: "space-y-1",
      },
    },
  },
  // Project identity. Sites override these (`docyard` generates the managed
  // application's app.config.ts from docyard.toml).
  docyard: {
    name: "Docs",
    repoUrl: "",
    description: "",
    // public/-relative path to a favicon image, served via site.assets like
    // header.logo. The default is the neutral book icon the theme ships in
    // its own public/ directory; a site's own public/favicon.svg replaces
    // it. Empty adds no icon link.
    favicon: "/favicon.svg",
    ogImage: {
      enabled: true,
      template: "DocyardCard",
    },
    // Search backend selection. "content" (the default) keeps Nuxt Content's
    // built-in SQLite search — no build step, but it ships the full DB to the
    // client and needs the Nuxt runtime. "pagefind" builds a static index at
    // build time (zero server, ideal for fully static deploys); "algolia" uses
    // a hosted DocSearch index (free for OSS, requires credentials below).
    search: {
      backend: "content" as "content" | "pagefind" | "algolia",
      algolia: {
        appId: "",
        apiKey: "",
        indexName: "",
      },
    },
    // Citation style. Built-in: "apa" | "chicago" | "ieee" | "vancouver" | "mla".
    // null (the default) renders citations as [key].
    csl: null as "apa" | "chicago" | "ieee" | "vancouver" | "mla" | null,
    // Where `@key` citations link. Empty (the default) links to `#ref-<key>`
    // on the current page when that page renders its own `::bibliography`
    // or `::full-bibliography`, and shows the citation without a link
    // otherwise. Set it to a dedicated references page (e.g. "/references")
    // when citations are spread across pages and the bibliography lives on
    // its own.
    bibliographyPath: "",
    // Explicit path -> page-type overrides, checked after frontmatter `type:`
    // and before path-convention matching (see app/utils/pageType.ts).
    pages: {} as Record<
      string,
      | "homepage"
      | "docs"
      | "about"
      | "contact"
      | "legal"
      | "blog-post"
      | "paper"
    >,
    // Shared author registry so a byline can reference `author: "jane"`
    // instead of repeating { name, avatar } on every post.
    authors: {} as Record<string, { name: string; avatar?: string }>,
    blog: {
      postsPerPage: 10,
      feed: { title: "", description: "" },
    },
    // Resolved version slots populated by the docyard-versions Nuxt module when
    // DOCYARD_VERSIONS is set. Empty in single-version mode.
    versions: [] as Array<{ slug: string; tag: string }>,
    // Breadcrumb trail built from the navigation tree. "inline": in the page
    // header, in place of the section eyebrow. "bar": a full-width band
    // under the site header. "none" (default): no trail.
    breadcrumbs: "none" as "none" | "inline" | "bar",
    // Color mode. "auto" follows the reader's preference and shows the
    // toggle; "light" or "dark" forces that mode and hides the toggle.
    colorMode: "auto" as "auto" | "light" | "dark",
    // The family this site belongs to, written by docyard from the family
    // root's docyard.toml: the sites it lists. Null: the site has no family.
    // On a member (not a design preview), sitesJson is the root's
    // /sites.json and refresh says what the browser replaces from it after
    // the page has hydrated: the bar links (bar) and the menu of sites (menu)
    // (see plugins/family-refresh.client.ts).
    family: null as {
      sites: Array<{
        label: string;
        to: string;
        description?: string;
        icon?: string;
      }>;
      sitesJson?: string;
      refresh?: { bar: boolean; menu: boolean };
    } | null,
  },
  seo: {
    siteName: "",
  },
  header: {
    to: "/",
    title: "",
    // A bar above the header, set by [family.bar] in the family root's
    // docyard.toml (see AppNetworkBar.vue). Null: no bar.
    network: null as {
      mark?: string;
      label?: string;
      url?: string;
      links?: Array<{ label: string; to: string }>;
    } | null,
    // The sites of the family, set by [[family.sites]] and the switcher in the
    // family root's docyard.toml (see AppSiteSwitcher.vue). The site title in
    // the header becomes a menu of them. Null: the title is plain.
    sites: null as Array<{
      label: string;
      to: string;
      description?: string;
      icon?: string;
    }> | null,
    search: true,
    colorMode: true,
    // How the site navigates. "sidebar" (default): the docs layout's left nav
    // is the only navigation, present on every page including the landing
    // page (see layouts/default.vue), with top-level sections as fixed
    // headings; the header carries no navigation, and below lg its menu
    // button opens the same tree. "tabs": the sidebar's sections become a row
    // of tabs in the header (a page in no labeled section gets a tab of its
    // own), and the sidebar lists only the active tab's pages; the mobile
    // drawer keeps the whole site, and the sidebar is hidden on a tab of one
    // page and on the landing page. "header": the header shows a
    // UNavigationMenu of top-level sections and the sidebar shows only the
    // active section's subtree.
    navigation: "sidebar" as "sidebar" | "tabs" | "header",
    // Maximum top-level entries shown directly in the header menu; the rest
    // fold into a trailing "More" dropdown. The menu is centered absolutely,
    // so without a cap a wide site tree overflows onto the logo and the
    // right-side controls instead of wrapping.
    maxNavItems: 6,
    // The site logo image for each color mode, shown before the title; empty
    // shows the title alone. `text` false hides the title beside an image.
    logo: {
      light: "",
      dark: "",
      alt: "",
      text: true,
    },
    // Fallback icon (any Nuxt Icon name, e.g. an "i-lucide-*" collection
    // entry) applied to a nav item -- header menu, mobile drawer, or docs
    // sidebar -- that has no icon of its own. A page sets its own via
    // frontmatter (`navigation: { icon: "i-lucide-rocket" }`); extraLinks
    // and header.links set `icon` directly on the entry. See
    // app/utils/navIcon.ts.
    defaultIcon: "i-lucide-file",
    // Flat top-level entries appended after the generated docs tree, in both
    // the header menu and the docs sidebar. For destinations outside the
    // content collection's own nav -- a blog listing page (excluded from
    // queryCollectionNavigation so its posts don't nest under a doc
    // section), a changelog, external discussions -- that the generated
    // tree has no way to represent.
    extraLinks: [] as NavLink[],
    // Opt-in sidebar sections for the sidebar modes (navigation "sidebar" or "tabs"): each entry is
    // { label?: string; paths: string[] } listing top-level navigation paths
    // in display order, rendered under a small heading. The path "/" adds a
    // Home entry. Unlisted pages follow in a trailing unlabeled section.
    // Empty keeps the single ungrouped list. Keep the default empty: a site
    // list merges with this default, so a non-empty default would leak in.
    sidebarSections: [] as Array<{ label?: string; paths: string[] }>,
    // How the search trigger renders. "field": an input-styled field with
    // placeholder text. "button": the compact icon button. "auto" (default):
    // a field in sidebar mode, a button in top mode.
    searchStyle: "auto" as "auto" | "field" | "button",
    // Where search (and the version picker) sit on large screens: in the
    // header strip, or at the top of the docs sidebar.
    searchPlacement: "header" as "header" | "sidebar",
    // Title shown at the top of the sidebar. "section" (or true): the active
    // top-level section's title, falling back to the site name. "site":
    // always the site name. false (default): no title.
    sidebarTitle: false as boolean | "section" | "site",
    // Show a filter input at the top of the sidebar that narrows the
    // navigation list to entries whose title matches the typed text. It shows
    // only where the sidebar lists one section (navigation "tabs" or
    // "header"); in "sidebar" navigation the header search covers the whole
    // site, so the filter never shows.
    sidebarFilter: true,
    // Whether header menu entries (navigation "header") open a dropdown of their
    // children. false renders flat links that go straight to the section.
    menuDropdowns: true,
    // Side of the header on which the mobile menu button sits.
    toggleSide: "right" as "left" | "right",
    links: [] as NavLink[],
  },
  footer: {
    credits: "",
    // Link target for `credits` (e.g. the author's personal site or org
    // homepage). Left empty, the credits render as plain text.
    authorUrl: "",
    colorMode: false,
    links: [] as NavLink[],
    // Attribution link back to the Docyard project in the sub-footer.
    // Consumers can set this to false or override the label to remove/adjust it.
    poweredBy: true as boolean | string,
    // Explicit footer columns. Empty (the default) falls back to deriving
    // two columns from the nav tree: top-level content links, and API
    // reference links (see AppFooter.vue).
    columns: [] as FooterColumn[],
  },
  toc: {
    title: "On this page",
    // Where the page's own headings are listed. "rail": the right-hand
    // "On this page" rail. "sidebar": nested under the active page in the
    // left sidebar, with no rail.
    placement: "rail" as "rail" | "sidebar",
    bottom: {
      // Where the edit link and extra links render: under the rail, in a
      // footer row after the article, or at the end of the breadcrumb row
      // (which needs docyard.breadcrumbs other than "none").
      placement: "rail" as "rail" | "article" | "header",
      title: "",
      edit: "",
      links: [] as NavLink[],
    },
  },
});
