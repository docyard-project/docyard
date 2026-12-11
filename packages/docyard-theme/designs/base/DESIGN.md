---
name: Base
version: "1.0.0"
colors:
  surface:
    light: "#ffffff"
    dark: "#18181b"
    slate: "#27272a"
  chromaScale: 1
# Every Nuxt UI theme variable, by its name without the `--ui-` prefix.
# A preset or a site restates only the ones it changes.
ui:
  primary:
    light: "color-mix(in oklab, var(--ui-color-primary-600), black calc(70% * var(--dy-mono)))"
    dark: "color-mix(in oklab, var(--ui-color-primary-400), white calc(75% * var(--dy-mono)))"
  secondary:
    light: "var(--ui-color-secondary-600)"
    dark: "var(--ui-color-secondary-400)"
  tertiary:
    light: "var(--ui-color-tertiary-600)"
    dark: "var(--ui-color-tertiary-400)"
  quaternary:
    light: "var(--ui-color-quaternary-600)"
    dark: "var(--ui-color-quaternary-400)"
  success:
    light: "var(--ui-color-success-600)"
    dark: "var(--ui-color-success-400)"
  info:
    light: "var(--ui-color-info-600)"
    dark: "var(--ui-color-info-400)"
  warning:
    light: "var(--ui-color-warning-600)"
    dark: "var(--ui-color-warning-400)"
  error:
    light: "var(--ui-color-error-600)"
    dark: "var(--ui-color-error-400)"
  text-dimmed:
    light: "var(--ui-color-neutral-400)"
    dark: "var(--ui-color-neutral-500)"
  text-muted:
    light: "var(--ui-color-neutral-500)"
    dark: "var(--ui-color-neutral-400)"
  text-toned:
    light: "var(--ui-color-neutral-600)"
    dark: "var(--ui-color-neutral-300)"
  text:
    light: "var(--ui-color-neutral-700)"
    dark: "var(--ui-color-neutral-200)"
  text-highlighted:
    light: "var(--ui-color-neutral-900)"
    dark: "#ffffff"
  text-inverted:
    light: "#ffffff"
    dark: "var(--ui-color-neutral-900)"
  bg:
    light: "var(--color-surface-light, oklch(97.6% 0 0))"
    dark: "var(--color-surface-dark, oklch(17% 0 0))"
  bg-muted:
    light: "oklch(95.8% 0 0)"
    dark: "var(--color-surface-slate, oklch(20% 0 0))"
  bg-elevated:
    light: "oklch(94.6% 0 0)"
    dark: "oklch(22.5% 0 0)"
  bg-accented:
    light: "oklch(92.2% 0 0)"
    dark: "oklch(26% 0 0)"
  bg-inverted:
    light: "var(--ui-color-neutral-900)"
    dark: "#ffffff"
  border:
    light: "oklch(89.2% 0 0)"
    dark: "oklch(28% 0 0)"
  border-muted:
    light: "oklch(91.2% 0 0)"
    dark: "oklch(25% 0 0)"
  border-accented:
    light: "oklch(84.8% 0 0)"
    dark: "oklch(33% 0 0)"
  border-inverted:
    light: "var(--ui-color-neutral-900)"
    dark: "#ffffff"
  radius: "0.375rem"
  container: "100%"
  header-height: "4rem"
layout:
  colorMode: auto
  search:
    placement: header
---

# Base

The foundation every other preset extends.
It has no look of its own.
A site that selects it directly shows the theme's default appearance
with the shared rules below applied.

## What every preset inherits

Typography.

- **Type sizes.**
  One scale for every preset: headings, labels, navigation, code,
  captions, and tables have the same sizes everywhere.
  `--dy-text-size` (1.06rem) is the size of running text,
  and the only size a preset changes,
  when its body face needs it to read well.
- **Line spacing.**
  Running text uses one line spacing, `--dy-leading`,
  set to 1.45 (the comfortable range is 120 to 145 percent of the type size).
- **Line length.**
  Paragraphs, list items, and block quotes are capped at `--dy-line-length`.
  Each preset sets it in `em` so a line holds about 85 characters
  of its own body font (the comfortable range is 45 to 90).
  Code blocks, tables, and figures may use the full column.
  The lead paragraph under a page title takes `--dy-lead-measure`.
- **Capitals.**
  Capitalized labels (sidebar group titles, the outline title,
  previous and next labels, callout titles, table column heads,
  keyboard hints)
  stay shorter than one line
  and take 5 to 12 percent letter-spacing.
  Lowercase text carries no added letter-spacing.
  Headings keep their normal letter-spacing; no preset tightens it.
  One set of variables, `--dy-label-*`, styles the three navigation labels;
  the outline title and the previous and next label
  take their own overrides (`--dy-toc-title-*`, `--dy-surround-label-*`).
- **Block quotes.**
  Slightly smaller than the running text, upright,
  and indented by at least two ems.
- **Tables.**
  No vertical cell borders, no top border or corner radius on cells
  (only the table's edge and rule variables draw lines),
  digits that line up in columns,
  and Markdown column alignment that a preset's own text alignment cannot undo.
  `--dy-table-size` sets the font size of the table and of its cells.
- **Emphasis.**
  Bold or italic, never both.

Technical features.
These work in every preset without any preset CSS,
and each is tuned through variables set on `:root`.

- **Keyboard focus.**
  Every link, button, summary, tab, menu item, and focusable element
  shows one ring (`--dy-focus-color`, `--dy-focus-width`, `--dy-focus-offset`).
  Inside the sidebar, the outline, the drawer, the breadcrumb bar,
  and code tab strips, which clip an outer ring,
  the ring is drawn inside the element (`--dy-focus-inset`).
  A card that is one stretched link rings the whole card.
- **Reduced motion.**
  A reader who asks for less motion gets no animation,
  no smooth scrolling, and no hover shifts.
  Ordinary changes of color and border share one duration and easing
  (`--dy-duration`, `--dy-ease`),
  which also retime Nuxt UI's own transitions.
- **Forced colors and increased contrast.**
  In forced colors, the current sidebar row, header tab, outline entry,
  and code tab keep a visible mark
  even though shadows and fills are dropped,
  and framed blocks keep a system-color border.
  Under increased contrast, borders and muted text step up one level
  and the focus ring and link underline thicken.
- **Print.**
  A printed page carries the article only.
  The header, sidebar, outline, footer, and copy buttons are dropped,
  blocks do not split across pages, long code wraps,
  external link targets are printed after the link,
  and dark mode prints dark ink on white.
- **Overflow containment.**
  Code tab strips scroll sideways,
  long words and URLs break instead of widening the column,
  and grid tracks may shrink below their widest child.
- **Anchors and sticky regions.**
  Headings and every id in the body (figures, tables, equations)
  land below the sticky header and the breadcrumb bar,
  whatever the header's height (`--dy-anchor-gap`).
  The sidebar and the outline stick at the same offset
  (`--dy-sticky-gap` adds room), derived from `--ui-header-height`.
- **Tabular numerals.**
  Tables, times, outputs, keyboard hints, and the outline use digits of one width.
- **Selection, scrollbars, and native controls.**
  Text selection, scrollbars, and checkboxes, radios, and range inputs
  follow the accent (`--dy-selection-bg`, `--dy-scrollbar-color`,
  `--dy-accent`).
- **Dark mode.**
  Every variable defaults to a mode-aware `--ui-*` token or to `light-dark()`,
  so a preset states a color pair once
  (for example `light-dark(white, black)` in a variable value)
  instead of repeating a `.dark` block.

Structure.
The same markup is styled the same way everywhere,
and a preset reshapes it through variables.

- **Role tokens.**
  `--dy-accent`, `--dy-rule`, `--dy-rule-strong`, `--dy-radius`
  (with `-sm`, `-lg`, and `-pill`),
  and `--dy-edge` (the page gutter) are the roots.
  Every family variable below defaults to one of them,
  so setting a role token retunes the whole page.
  The radius steps follow `--ui-radius`,
  so a design's `ui.radius` squares or rounds every box.
- **Page chrome.**
  The header, footer, breadcrumb bar, and the start of the sidebar
  share one gutter, `--dy-edge`.
  The header fill, backdrop, and edge (`--dy-topbar-*`),
  the footer fill and edge (`--dy-footer-*`,
  which drive the full footer and the compact band alike
  unless a preset scopes them to the band),
  the search, version, color mode, and menu buttons (`--dy-control-*`),
  the sidebar filter (`--dy-filter-*`, defaulting to the control values),
  the search field (`--dy-search-*`),
  the site name (`--dy-logo-*`),
  and the header section tabs (`--dy-nav-*`) are one look each,
  in the header and in the phone drawer.
  Section tabs and the folding "More" menu work in every preset;
  a preset only sets their colors, weights, and marks.
- **Layout.**
  The page container, sidebar column and panel, and the gap before the outline
  (`--dy-shell-*`, `--dy-sidebar-*`, `--dy-rail-gap`)
  are variables.
  The sidebar and the outline rail stick below the chrome
  at offsets that can differ
  (`--dy-sidebar-sticky-gap`, `--dy-toc-sticky-gap`).
  The page header, notebook flag, and breadcrumbs follow `--dy-rail-gap`,
  so a preset never recomputes their offset.
- **Navigation.**
  Sidebar rows (`--dy-sidebar-*`), outline entries (`--dy-toc-*`),
  and previous and next links (`--dy-surround-*`)
  share one structure and one current-item mark,
  keyed on `aria-current="page"`, `data-active`, or `data-current`.
  The outline placed in the sidebar also marks its current heading.
- **Content blocks.**
  Code blocks, code tabs, notebook output, callouts, and tables
  share one frame (`--dy-block-radius`, `--dy-block-border`, `--dy-block-shadow`)
  and one rhythm (`--dy-block-gap`).
  Code tabs, notebook output, callouts, and the code listing's shadow
  default to the shared values,
  and each can override them
  (`--dy-tab-*`, `--dy-output-*`, `--dy-callout-gap`, `--dy-pre-shadow`).
  Code blocks add the filename bar, the copy button,
  optional line numbers, and highlighted lines (`--dy-code-*`, `--dy-copy-*`).
  Callouts take one color per type (`--dy-callout-*`),
  including the types Nuxt UI has no style for;
  a preset whose text is the body color sets `--dy-callout-fg`
  and keeps the type color on the bar and icon
  through `--dy-callout-bar-color` and `--dy-callout-icon-color`.
- **Running text.**
  Links, inline code, headings, lists, block quotes, captions, and the page header
  read `--dy-link-*`, `--dy-code-inline-*`, `--dy-h*`, `--dy-ul-marker`,
  `--dy-quote-*`, `--dy-caption-*`, and `--dy-page-title-*`.

The header of each section in `extra.css` lists its variables,
their defaults, and the specificity a preset rule needs to override it.
Base rules are written in `:where()` or at the specificity of the theme rule
they replace, so a preset's own rule wins whenever it states one.
Many variables are optional hooks;
when one is left unset, Nuxt UI's own value applies.

## Extending it

A preset names the base in its `DESIGN.md` frontmatter:

```yaml
extends: base
```

The base's tokens sit under the preset's own,
and the base's `extra.css` loads before the preset's,
so a preset states only what makes it different.
A site can in turn extend that preset,
which makes the longest chain site, preset, base.
The base itself extends nothing.
