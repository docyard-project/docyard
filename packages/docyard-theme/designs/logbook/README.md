# Logbook

A design for long-form reading.
Running text is set in a serif at a reading size,
the interface in a sans-serif,
and the accents in emerald.

## Layout

The page uses the full width of the window from 1024px up.

- The header and footer run edge to edge:
  the site name sits at the left edge and the controls at the right.
- The navigation column is attached to the left edge
  and the "On this page" rail to the right edge.
- The reading column is centered in the space between them.
  Its width and the size of the running text grow together with the window,
  so a line holds roughly 65 characters at 1024px and 80 to 95 from 1280px up.
- Code listings, tables, figures, and callouts all end on the column's edge.
- Pages without a rail (listings, posts, about, legal)
  center the same column in the area right of the navigation.
- On the landing page the hero starts on the column's left edge
  and runs to the right gutter.

Below 1024px the navigation moves into the drawer
and the column fills the screen with the theme's standard gutters.

## Character

- Source Serif 4 for titles, headings, and running text;
  DM Sans for navigation, callouts, and tables;
  JetBrains Mono for code.
- One hairline under the site header.
- Page titles are followed by an italic standfirst
  and closed by a hairline that opens with a short emerald segment.
- Each second-level heading sits under a short emerald rule.
- Tables are ruled like printed tables: no box and no column rules.
- The navigation is a contents list without icons.
- Previous and next links form a running foot under a heavy rule.
- Blog articles open with a drop cap.

## Dark mode

Dark mode reads as the printed page inverted:
warm off-white ink on a neutral near-black ground, with hairline rules.
The only color is a muted sage,
used for links, focus rings, and the short rules above headings and under page titles.
The current navigation and outline entry is ink text marked by a thin sage bar.
Table rules, quote bars, the drop cap, and the primary button are ink.
Callouts, alerts, and badges are neutral panels;
a callout's status shows only in its thin left bar and icon.
Code uses a low-chroma palette.

## Consistency rules

- Article links, citations, cross-references, the current navigation and outline entry,
  focus rings, and the short heading rules all use one green
  (emerald in light mode, sage in dark mode).
- Every interactive element has a hover state and the same 2px focus ring.
- The four header controls share one height, one corner radius, and one hairline outline.
- Boxes (code, callouts, cards, tabs, diagrams, buttons) use a 0.125rem corner radius;
  inline chips (inline code, keys, badges) use two thirds of it.
- Code is one size in listings, tabs, notebook cells, and the hero terminal.
- Mermaid diagrams are drawn in page colors with hairline outlines in both modes.

## Tokens

See [DESIGN.md](DESIGN.md) for the full token specification.
