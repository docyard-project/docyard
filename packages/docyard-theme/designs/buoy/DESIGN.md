---
name: Buoy
extends: base
version: "2.0.0"
colors:
  primary:
    docyardHue: 70
    hex: "#221c15"
  secondary:
    docyardHue: 95
    hex: "#f0b100"
  tertiary:
    docyardHue: 60
  quaternary:
    docyardHue: 200
  status:
    info:
      docyardHue: 235
    success:
      docyardHue: 160
    warning:
      docyardHue: 70
    error:
      docyardHue: 27
  surface:
    light: "#fbf6ec"
    dark: "#1d1a16"
    slate: "#24201b"
  chromaScale: 0.15
typography:
  fonts:
    display: '"Roboto Flex", "Inter", ui-sans-serif, system-ui, sans-serif'
    body: '"Inter", ui-sans-serif, system-ui, sans-serif'
    mono: '"JetBrains Mono", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,opsz,wght@0,14..32,100..900;1,14..32,100..900&family=JetBrains+Mono:ital,wght@0,100..800;1,100..800&family=Roboto+Flex:opsz,wght@8..144,100..1000&display=swap"
ui:
  text-dimmed:
    light: "#6a5e4e"
    dark: "#a39783"
  text-muted:
    light: "#5c5143"
    dark: "#b9ad9a"
  text-toned:
    light: "#40372c"
    dark: "#d3c8b5"
  text:
    light: "#2e261d"
    dark: "#e6dccb"
  text-highlighted:
    light: "#221c15"
    dark: "#f6efe2"
  bg:
    light: "#fbf6ec"
    dark: "#1d1a16"
  bg-muted:
    light: "#f5eddd"
    dark: "#24201b"
  bg-elevated:
    light: "#eee3cf"
    dark: "#2d2822"
  bg-accented:
    light: "#e3d6be"
    dark: "#3a342c"
  border:
    light: "#dccfb7"
    dark: "#4a4238"
  border-muted:
    light: "#e9dfcb"
    dark: "#38322a"
  border-accented:
    light: "#221c15"
    dark: "#efe6d6"
  radius: "0.625rem"
  header-height: "4rem"
  primary:
    light: "#221c15"
    dark: "#f6efe2"
  success:
    light: "oklch(40% 0.1 160)"
    dark: "oklch(80% 0.12 160)"
  info:
    light: "oklch(42% 0.11 235)"
    dark: "oklch(80% 0.1 220)"
  warning:
    light: "oklch(42% 0.1 70)"
    dark: "oklch(82% 0.13 80)"
  error:
    light: "oklch(44% 0.16 27)"
    dark: "oklch(78% 0.13 27)"
---

# Buoy

Warm paper, rounded ink frames, flat offset shadows,
and one honey-yellow accent (`#f0b100`).
Buttons, previous/next cards, and listing cards lift on hover
and press down on click;
keycaps and the copy button carry a thicker bottom edge.

The page fills the viewport as two rounded paper panels
on a slightly darker ground.
The sidebar is one panel, fixed below the header;
the page is the other and takes all remaining width.
Both carry an outline and a flat offset shadow,
fainter than the ink frames of the blocks inside them.
The header lies on the ground without a rule under it,
with a centered search field
that shares one height, radius, and outline with the other controls,
and the footer is a plain band on the same ground.
Inside the page panel,
the "On this page" list sits at the right edge
and the text column is centered in the space left of it,
growing with the window up to about 85 characters per line.
A page without that list keeps its space empty,
so the column stays in one place from page to page.
The landing hero is a tinted panel across the page panel.
Above 2200px the whole interface scales up one step.
Blog and paper listings lay their entries out as cards in the text column.

Headings are sentence case in Roboto Flex,
and a section heading carries a highlighter stroke under its words.
The current sidebar page is a yellow key with an ink frame;
the current "On this page" entry sits on a soft yellow tab.
Callouts are tinted cards whose shadow takes the type's color,
procedural steps are numbered yellow tokens joined by a guide line,
and tables are rounded cards with a tinted header row.
Labels use the body face in sentence case;
monospace is reserved for code and keycaps.

Hover and focus follow one rule set.
Paper controls (sidebar rows, tabs, header controls, pagination, tags, the copy key)
tint soft yellow on hover;
cards and buttons lift onto a yellow shadow;
links fill with yellow.
Keyboard focus is a 3px ring in the accent's line color
(the color of link underlines),
or in ink on yellow fills.
Radii come from one scale, in steps of `ui.radius`
(0.875rem cards, 0.625rem controls, 0.375rem keys, pills),
and every ink outline is 1.5px.

Dark mode keeps the same frames in cream ink on warm near-black panels,
with a lighter slab color for the offset shadows
and a darker ground behind the panels.

`colors.chromaScale` is `0.15` so the neutral ramps stay near-monochrome.
The surfaces, the text and border colors, and the status colors
are set in the `ui:` block above;
the accent, the raised paper, and the shadow color
are set in the token block at the top of `extra.css`.
