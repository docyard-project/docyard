# Sextant

A dense layout:
a two-row header with the top-level sections as tabs,
a section sidebar on the left viewport edge,
an "On this page" rail on the right viewport edge,
hairline rules between the three panes,
a single indigo accent,
Hanken Grotesk type,
navy code blocks with pastel tokens,
bar-and-tint callouts in five tones,
and hairline tables under small uppercase column labels.

## Layout

The `layout` block in DESIGN.md selects:
sidebar navigation (the active header tab's pages in the left sidebar),
inline breadcrumbs above the page title,
an input-style search field centered in the header,
the "On this page" rail,
the menu toggle on the left on phones,
light and dark color modes following the reader's choice,
and variable-based syntax colors.

The page always uses the full viewport width.

- The header and the footer span edge to edge on one 1.5rem gutter:
  logo and sidebar text on the left, controls and rail on the right.
- The sidebar is 15rem wide from 1024px, 17.5rem from 1280px, and 20rem from 2200px.
- The rail is 13rem, 15rem, 17.5rem, and 20rem wide at 1024px, 1280px, 1600px, and 2200px.
  A hairline runs down its left side from header to footer.
- The article column is centered in the space between sidebar and rail
  and grows with the viewport (`clamp(46rem, 45vw, 60rem)`).
  Running text stops at a 46rem measure (about 95 characters);
  code blocks, tables, figures, heading rules, and the previous/next row use the whole column.
- A page without a rail (blog and paper listings, short pages)
  centers the same column in the area right of the sidebar.
- The landing page's hero is a tinted band across the whole area right of the sidebar;
  the body below it uses the same column and rail.

The header grows into two rows (3.5rem + 2.75rem) only when it holds a section menu
(`.dy-header-nav`, or the menu in the header's center slot),
which then reads as a row of tabs with an underlined active entry.

## Color modes

Light is the reference mode;
the dark mode is a navy palette built from the code-block color family.
Code blocks stay navy in both modes.
Every text color meets WCAG AA (4.5:1) against the ground it sits on in both modes.

## Hooks used

- Header: `header[data-slot="root"]` and its `container`, `center`, and `right` slots,
  `.dy-search-field`, and the active tab's `data-active` / `aria-current`.
- Sidebar: `[aria-label="Section navigation"]`, `.docs-sidebar-section`, `.docs-sidebar-section-label`,
  and the active link's `aria-current="page"`.
- Page: `.dy-main`, `.dy-page-header` (`.dh-title`, `.dh-description`, `.dh-links`),
  `.dy-breadcrumbs*`, `.dy-article`, `.dy-column`, `.dy-toc` (current link: `data-current`),
  `.dy-notebook-page`, `.dy-notebook-breadcrumbs`, `.dy-notebook-flag`.
- The rail is lifted level with the page title by turning the page header's parent into a two-column grid
  and letting the article grid pass its children through (`display: contents`).
- The rail's hairline is a one-pixel background gradient on `.dy-main`
  (on `.dy-article` for the landing page), so it spans the full page height.
- Code: `.docyard-code-block[data-language]`, `.docyard-code-block__title`, `.docyard-code-block__copy`,
  `.ct`, `.docyard-nb-output-wrap`,
  and the `--shiki-token-*` / `--shiki-background` / `--shiki-foreground` variables.
- Callouts: `.docyard-callout`, `[data-callout-type]`, `[data-dy-severity]`.
- Previous/next: `.dy-surround*`. Footer: `footer` and `.dy-footer-band-actions`.
- Landing page: `.dy-landing`, `.dy-hero*`.

## Fonts

Text and headings use Hanken Grotesk (400, 500, 600, 700, and 400 italic);
code uses Source Code Pro (400 and 500).
Both are open-licensed families loaded from Google Fonts through `typography.link`,
and each stack ends in generic keywords only.
No font files ship with the preset.

## Scales

- Type: 11, 12, 13, 14, 16, 18, 22, and 32px
  (labels, small controls, secondary text, navigation and tables, body, lead and third-level headings,
  second-level headings, page title).
  Code is 13px in blocks, tabs, and notebook cells.
- Corners: 4px for chips, rows, and callouts; 6px for controls, buttons, code blocks, and diagrams.
- Rules: 1px hairlines everywhere; 3px bars on callouts and block quotes; 2px accent markers on tabs and the rail.
- Header controls (search, version switch, color-mode toggle, design button):
  32px tall, 6px corners, one hairline ring that darkens on hover.
- Focus: a 2px accent ring on every control and link (white on the navy code ground).
