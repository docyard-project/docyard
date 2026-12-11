# Beacon

A dark-first preset with one purple accent,
compact type, and dense rows.
The colors below describe the primary dark mode;
the "Light mode" section lists their light counterparts.

## Look

- A near-black canvas (`#080808`)
  with a slim black header (`#030303`, 56px, no rule).
  The header and the footer span the window edge to edge.
- The search field, the version picker, the color mode toggle, and the design button
  sit at the right end of the top bar.
  All four are 32px high with an 8px radius and a hairline border
  that takes the accent on hover.
- A narrow sidebar flush against the left edge.
  Section labels are small uppercase captions,
  and the links of each list share one faint hairline rail on their left.
  The current page swaps that rail for a 2px lavender bar,
  lavender text, and a faint lavender fill.
  Long titles wrap instead of being cut off.
  The phone navigation drawer uses the same list with larger touch targets.
- The page sits in one rounded charcoal panel
  (`#131313`, 8px radius, 12px inset from the window edge)
  with a breadcrumb strip pinned across its top.
  The panel is at least as tall as the window.
- Inter throughout at a 14px body size, Roboto Mono for code.
  Both are open families loaded from Google Fonts.
  Headings step down 28, 21, 17, 15px; section headings carry a hairline rule.
- One lavender accent (`#d0b6f6`) colors links (underlined only on hover),
  the active navigation markers, inline code chips, the current breadcrumb,
  the primary button, and the keyboard focus ring.
- Code blocks use pink, green, yellow, and violet token colors on a slate ground,
  with the language name and an always-visible "Copy" button in the top right corner.
  Code blocks, code tabs, notebook cells and outputs, and the landing page terminal
  share one code size.
- Callouts are a 2px bar, a colored title, and a faint fill,
  each in the color of its type:
  blue for notes, green for tips, amber for warnings,
  lavender for important, and red for caution.
- Tables sit in a rounded frame with a tinted uppercase header row,
  hairline row and column rules, and a row highlight on hover.
- Previous/next links are compact cards with uppercase labels.
- Blog and papers listings are dense ruled rows;
  tags are mono chips and pagination is a row of small boxed buttons.
- Corners use three radii: 8px for the panel and the top bar controls,
  6px for boxes (code, callouts, tables, cards, images, diagrams),
  and 4px for chips and small buttons.
  Rules are 1px hairlines; accent bars are 2px.

## Layout

The layout uses the full window at every width.

- The sidebar is attached to the left edge
  and the "on this page" rail to the right edge of the panel.
- The article column is centered in the space between them
  by two equal flexible gutters.
- Running text stops at a measure of about 100 characters.
  Code blocks, tables, figures, and diagrams start at that measure
  and grow up to the full column only when their content is wider.
- Pages without a rail (blog, papers, references)
  center the same column in the panel.
  Wide pages that opt out of the column fill the panel.
- Type, measure, column, sidebar, and rail step up together
  at 1680px and again at 2200px,
  so the characters per line stay constant while the page keeps filling the window.
  Between 1024px and 1280px the rail and the panel padding narrow.
- The page scrolls as a whole,
  so the panel's bottom corners show only at the end of a page.

| window | body   | measure | column | sidebar | rail  |
| ------ | ------ | ------- | ------ | ------- | ----- |
| 1024+  | 14px   | 736px   | 880px  | 210px   | 196px |
| 1280+  | 14px   | 736px   | 880px  | 210px   | 236px |
| 1680+  | 15px   | 800px   | 960px  | 232px   | 256px |
| 2200+  | 16.5px | 880px   | 1080px | 272px   | 296px |

## Layout block

```yaml
layout:
  navigation: sidebar
  breadcrumbs: inline
  search: { style: field, placement: header }
  toc: { placement: rail, bottomPlacement: rail }
  colorMode: auto
  syntax: variables
```

The inline breadcrumb trail is restyled
into a 40px strip across the top of the panel,
with a hairline under it spanning the panel.
On wide screens the strip is lifted out of the centered column
and pinned to the panel's top left corner.
The full-width bar mode would also sit above the sidebar
and break the panel shape.

## Light mode

Surfaces, text, borders, and the accent are Nuxt UI variables,
set as light and dark pairs under `ui:` in `DESIGN.md`.
The few colors `extra.css` adds
(header, panel, code grounds, callout and syntax colors)
are `light-dark()` pairs in its token block,
so the two modes share one set of rules.

| part            | dark                  | light                          |
| --------------- | --------------------- | ------------------------------ |
| canvas / header | `#080808` / `#030303` | `#f4f3f8` / `#edebf4`          |
| panel           | `#131313`             | `#ffffff` with a hairline ring |
| accent          | lavender `#d0b6f6`    | violet `#6a3fd0`               |
| body text       | white at 78%          | `#3a3746`                      |
| code ground     | slate `#282a36`       | pale lavender `#f6f4fc`        |
| syntax colors   | bright pastel hues    | the same hues, deepened        |
| callout colors  | pastel                | deepened                       |

Light mode darkens the accent
so links, active markers, and labels keep a 4.5:1 contrast
on the panel, the canvas, and the tinted fills.
