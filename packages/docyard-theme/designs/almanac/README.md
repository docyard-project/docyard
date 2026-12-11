# Almanac

A flat, dense design:
a white page (near-black in dark mode),
light gray bands for the breadcrumb bar and footer,
pure black or white text,
square corners throughout,
underlined links,
and one deep blue (pale blue in dark mode)
for links, active entries, and the focus outline.
Type is compact, rows are tight, and nothing carries ornament or shadow.

## Layout

The page spans the whole viewport at every width.
The header, the breadcrumb bar, and the footer run edge to edge
with a 1rem gutter.
From 1024px up the body is three panes separated by full-height hairlines:
the navigation column at the left edge (14.5rem to 21rem),
the "In this article" column at the right edge (13rem to 19rem),
and the article centered between them in a column of at most 52rem
(about 100 characters per line).
A page without an outline (listings, standalone pages)
centers the same column in the area right of the navigation.
Below 1024px the navigation moves into the header drawer
and the outline collapses to a disclosure above the body.

The logo, the navigation text, the breadcrumbs, and the footer text
share one left edge on the page gutter.

The `layout` block in DESIGN.md selects
the sidebar's sections as tabs in the header,
with the sidebar listing the active tab's pages
(`navigation: tabs`),
a full-width breadcrumb bar under the header,
a compact search button,
a sidebar with the section title and a filter field,
an "In this article" rail,
the edit link in a card after the article,
and syntax colors driven by token variables.

## Typography

Inter for all text with `calt` disabled, JetBrains Mono for code;
both are open-licensed families loaded from Google Fonts
(Inter at 400, 500, 600, and 700; JetBrains Mono at 400 to 700).
The page title is 36px semibold;
second-level headings are 24px semibold over a hairline rule,
third-level 20px, fourth-level 17px.
Body text is 16px at line height 1.65.
Navigation, outline, breadcrumbs, tables, and code are 14px;
small uppercase labels are 12px.

## Components

- Header: search, version switch, color mode, and design picker
  are one row of 32px outlined boxes that fill gray on hover.
  The current section's tab is semibold over a 2px underline.
- Sidebar: no icons, 28px rows, small uppercase section labels,
  chevrons at the end of group headings;
  rows turn blue and underlined on a gray fill on hover,
  and the active page is semibold on a pale blue fill behind a 2px blue bar.
- Table of contents: a small uppercase title;
  links form one continuous 2px gray line,
  with the same hover and active treatment as the sidebar.
- Callouts: tinted square boxes with a 2px left bar,
  the icon in the left margin, and the title as an inline bold label
  (note blue; warning, caution, and important red; tip green).
- Code blocks: a bordered box with a slim gray strip
  holding the uppercase language name (or file name) and a small copy button,
  over a lighter gray body.
  Code tabs carry a 2px blue bar under the active tab.
- Tables: every cell bordered, a filled header row closed by a dark rule,
  zebra rows, and a pale blue row highlight on hover.
- Previous and next: two bordered cells that share an edge,
  each with a small direction label over the underlined page title.
- Listings: entry titles are underlined links;
  page numbers are 32px outlined boxes.
- Focus: a 2px outline in the link color on every control.

## Files

[DESIGN.md](DESIGN.md) holds the tokens and the layout block,
including the page, text, border, link, and status colors under `ui:`,
and [extra.css](extra.css) the component styling
and the few tints beyond those colors.
