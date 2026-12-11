# Pontoon

A card-based design preset:
a light gray canvas,
the navigation in a floating card,
teal-dark code blocks,
and small, even type.

## Layout

The page always uses the full viewport width.

- The header spans the viewport on the gray canvas:
  logo at the left,
  section tabs starting where the content card starts,
  and the search field, version switch, color-mode toggle, and design button at the right.
  The four controls share one height (32px), radius, border, and hover.
- The navigation is a white floating card attached to the left edge,
  sticky under the header and as tall as the viewport.
- The content is one white card that takes all remaining width.
- The "on this page" rail sits at the right edge of the content card.
  The page header and the article share one grid whose last track is the rail,
  so the rail starts level with the title.
- The reading column (44rem, 46rem from 1600px, 49rem from 2200px;
  95 to 100 characters per line)
  is centered between the navigation card and the rail.
  Code blocks, tables, and figures use the full column.
- Pages without a rail center the same column in the content card.
  The blog and papers listings use a card grid up to 76rem wide.
- The landing hero spans the full content card.
- The footer is an edge-to-edge band on the canvas.
- The logo, the navigation card's title, filter, and group labels,
  and the footer share one left edge (21px).
- From 2200px the navigation card, the rail, and the column
  each grow one step.
  Below 1280px the card and the rail narrow.
- Below 1024px the navigation moves into a drawer (the same card on the canvas),
  the rail collapses into a bar under the page title,
  and the content card keeps an 8px canvas margin.

## What it covers

- Fonts: Inter (400, 500, 600, 700, and 400 italic) for all text
  and JetBrains Mono (400, 500) for code,
  both open-licensed and loaded from Google Fonts.
- Type scale: 11, 12, 13, 14, 15, 16, 20, and 28px.
  Body is 15/24; headings step 28, 20, 16, 14;
  navigation, rail, and all code are 13px.
- Color: cool grays and one green accent.
  Links, the focus ring, the primary button, the current pagination button,
  and the current-page markers in the navigation and the rail all use it.
- Corners: 6px chips, 8px controls, 10px boxes, 12px cards,
  each a multiple of the `ui.radius` value (0.75, 1, 1.25, and 1.5 times).
  Rules are 1px.
- Sidebar: title and filter field at the top,
  small uppercase group labels,
  no icons,
  disclosure chevrons on the left,
  and the current page as a gray pill with a short green bar.
- Every h2 section opens after a full-width hairline.
- Code: a dark teal card in both color modes,
  with a title bar (filename, or the language when there is none),
  a copy button,
  line numbers,
  and one token palette set through the syntax token variables.
  Code tabs are pill tabs above the card.
  The landing hero's terminal sample uses the same card.
- Callouts: tinted boxes with a faint outline in the type's color,
  body aligned with the title
  (note gray, tip purple, warning and caution olive, important red).
- Steps: numbered round markers joined by a vertical line.
- Tables: a rounded white card with a gray header row and row hover;
  wide tables scroll inside the card.
- Previous and next links: two cards at the end of the article.
- Listing pages: blog posts and papers as cards, tags as chips, numbered pagination buttons.
- Search dialog and dropdown menus: white panels with the card border and shadow.
- Hover and keyboard focus: every interactive element has a hover state
  and the same 2px accent focus ring.
- Dark mode: a blue-green near-black canvas with slightly lighter cards
  and a lighter tone of the green.

## Layout block

The `layout:` block shows the sidebar's sections as header tabs (`navigation: tabs`),
lists the active tab's pages in the sidebar under its title and filter,
renders search as a field in the header (`search.style: field`),
and keeps the table of contents in a rail.

## Notes

- Header tabs are the site's sidebar sections,
  and a page in no section has a tab of its own.
- The footer keeps Docyard's content (links, credits, preset picker).
- Token colors are assigned by token kind through the `--shiki-token-*` variables.
- Custom properties of this preset are prefixed `--pt-`.
  Colors come from the Nuxt UI variables of the `ui:` block;
  the colors the preset adds (canvas, accent fill, callout and code colors)
  are set once, at the top of `extra.css`.
