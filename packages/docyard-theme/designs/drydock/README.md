# Drydock

A technical-drawing design
that sets each page as a drawing sheet on a hatched ground.

## Character

Inter for text, Geist Mono for annotations, an amber accent,
warm cream surfaces in light mode and warm graphite in dark mode.
Corners are cut to 2px.

## Layout

The page uses the full viewport at every width.

- The header spans edge to edge.
  The logo sits in a cell as wide as the navigation panel,
  and the controls sit at the right edge.
- The navigation panel is attached to the left viewport edge
  and the page index ("On this page") to the right one.
  Both run from header to footer.
- The text sits on a sheet centered between the two panels,
  on a canvas hatched with fine diagonal lines
  under a faint amber glow at the top.
  The text column grows to 49rem (about 95 characters of body text),
  and code, tables, and figures use the same full column.
- Pages without a page index (listings, posts, papers) center the sheet
  between the navigation and the right edge.
- The landing page hero is a solid band across the whole canvas.
- Above 2200px every size grows one step.
- Below 1024px the panels give way to a single column,
  and the page itself carries the hatch.
- The footer is a full-width strip of ruled cells.

## Elements

- Navigation section labels are numbered (01, 02, 03) with a rule to the panel edge.
- The page index title and its entries share one left edge;
  entries in view carry an amber tick in the panel margin.
- Each section heading opens with a full-width rule that starts in amber.
- Listings carry a language label, corner marks,
  and line numbers once they reach three lines.
- Tables are fully ruled, with monospace column heads and tabular numerals.
- Callouts are framed notes with a bar in their status color and a monospace label.
- Framed controls and previous/next links show corner marks on hover.

## Files

See [DESIGN.md](DESIGN.md) for the tokens
and [extra.css](extra.css) for the layout and element rules.
