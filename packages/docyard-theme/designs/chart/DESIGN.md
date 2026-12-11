---
name: Chart
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 28
    hex: "#c41c1c"
  secondary:
    docyardHue: 286
    hex: "#71717b"
  tertiary:
    docyardHue: 75
  quaternary:
    docyardHue: 0
  status:
    info:
      docyardHue: 245
    success:
      docyardHue: 155
    warning:
      docyardHue: 80
    error:
      docyardHue: 28
  surface:
    light: "#f7f7f7"
    dark: "#0f0f0f"
    slate: "#161616"
  chromaScale: 1
typography:
  fonts:
    display: '"Recursive", ui-sans-serif, system-ui, -apple-system, sans-serif'
    body: '"Manrope", ui-sans-serif, system-ui, -apple-system, sans-serif'
    mono: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  link: "https://fonts.googleapis.com/css2?family=Manrope:wght@200..800&family=Recursive:wght@300..1000&family=JetBrains+Mono:ital,wght@0,100..800;1,100..800&display=swap"
ui:
  text-dimmed:
    light: "oklch(53% 0.015 286.067)"
    dark: "oklch(66% 0.016 285.938)"
  text-muted:
    light: "oklch(51% 0.016 285.938)"
    dark: "oklch(72% 0.015 286.067)"
  text-toned:
    light: "oklch(44.2% 0.017 285.786)"
    dark: "oklch(87.1% 0.006 286.286)"
  text:
    light: "oklch(37% 0.013 285.805)"
    dark: "oklch(92% 0.004 286.32)"
  text-highlighted:
    light: "oklch(21% 0.006 285.885)"
    dark: "#ffffff"
  bg:
    light: "oklch(97.6% 0 333)"
    dark: "oklch(17% 0 333)"
  bg-muted:
    light: "oklch(95.8% 0 333)"
    dark: "oklch(20% 0 333)"
  bg-elevated:
    light: "oklch(94.6% 0 333)"
    dark: "oklch(22.5% 0 333)"
  bg-accented:
    light: "oklch(92.2% 0 333)"
    dark: "oklch(26% 0 333)"
  border:
    light: "oklch(89.2% 0 333)"
    dark: "oklch(28% 0 333)"
  border-muted:
    light: "oklch(91.2% 0 333)"
    dark: "oklch(25% 0 333)"
  border-accented:
    light: "oklch(84.8% 0 333)"
    dark: "oklch(33% 0 333)"
  radius: "0.125rem"
  container: "100%"
  header-height: "4rem"
  primary:
    light: "oklch(50% 0.21 28)"
    dark: "oklch(67% 0.21 28)"
---

# Chart

A technical sheet on a grid-paper ground.

## Ground and color

Surfaces are a neutral light gray (`oklch(97.6% 0 333)`).
Everything that carries text is a solid panel:
the header, the navigation, the sheet behind the article,
the "On this page" panel, and the footer.
The open canvas between and around those panels, visible on wide screens,
is grid paper: fine lines every 8px, stronger lines every 40px.
Dark mode uses near-black surfaces (`oklch(17% 0 333)`) and a fainter grid.
Text is a cool dark gray (`oklch(37% 0.013 286)`),
headings are near black (`oklch(21% 0.006 286)`),
and running paragraphs and list items use a mid gray (`oklch(51% 0.016 286)`).
One red is used sparingly
(`oklch(50% 0.21 28)` in light mode, `oklch(67% 0.21 28)` in dark mode):
the filled primary button, links, the active page and heading, the focus ring,
the short bar above each section heading, the `§` mark of the hero eyebrow,
and terminal prompt marks.

## Type

Manrope sets body text and interface labels.
Recursive sets the page title (weight 700, tight tracking)
and section headings (weight 700 and 600).
JetBrains Mono sets the landing title (weight 800), code,
and small uppercase tracked labels (11px, weight 600).

## Rules and surfaces

Every rule is a 1px hairline in the border color:
under the translucent header, beside the navigation,
under the page header, under each section heading, and above the footer.
Corners are near square (2px),
except on the "On this page" panel,
which floats on the grid with a rounder corner (8px) and a soft shadow.
The grid never runs behind text.

## Layout

The layout fills the viewport.
The header and footer run edge to edge,
the navigation is a flat column on the left edge,
with its group labels on the same left edge as the rows below them,
and the article column is centered in the space left of the outline.
The "On this page" list is a separate floating panel at the right,
starting level with the title, with grid paper on every side,
so it does not read as a second navigation column.
A page without that list keeps its space as open canvas,
so the sheet stays in one place from page to page.

`colors.chromaScale` is `1`.
