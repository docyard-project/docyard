# Buoy

Warm paper, rounded ink frames, flat offset shadows, one honey-yellow accent.

## Character

Component frames are rounded ink outlines on a raised paper surface
with a flat offset shadow.
Controls behave like keys:
they lift on hover and press down on click.
Headings are sentence case in Roboto Flex,
with a highlighter stroke under section headings.
The yellow accent (`#f0b100`) is reserved for the current page, primary actions,
step numbers, hovers, focus rings, and selection.

## Layout

The layout uses the full viewport at every width from 1024px to 2560px.
The header and footer span edge to edge,
the sidebar and the content are rounded paper panels on a slightly darker ground,
the "On this page" list sits at the right of the content panel,
and the text column is centered in that panel and grows with the window.
Blog and paper listings are card grids across the whole page area.
Below 1024px the theme's single-column layout applies,
with smaller shadows and header keys.

## Consistency rules

One radius scale: cards 0.875rem, controls 0.625rem, small keys 0.375rem,
and pills for badges and tags.
Every ink outline is 1.5px; inner dividers are 1px hairlines.
Paper controls tint soft yellow on hover,
cards lift onto a yellow shadow,
and keyboard focus is a 3px ring in the accent's line color
(ink on yellow fills).
Framed blocks share one 1.5rem gap, and code is one size everywhere.

## Tokens

See [DESIGN.md](DESIGN.md) for the token specification
and [extra.css](extra.css) for the styling.
