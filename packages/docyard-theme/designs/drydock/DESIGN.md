---
name: Drydock
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 58
    hex: "#d97706"
  secondary:
    docyardHue: 257
    hex: "#475569"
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
      docyardHue: 27
  surface:
    light: "#fbfaf8"
    dark: "#141311"
    slate: "#1b1916"
  chromaScale: 1
typography:
  fonts:
    display: '"Inter", ui-sans-serif, system-ui, -apple-system, sans-serif'
    body: '"Inter", ui-sans-serif, system-ui, -apple-system, sans-serif'
    mono: '"Geist Mono", "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,opsz,wght@0,14..32,100..900;1,14..32,100..900&family=Geist+Mono:wght@400..700&display=swap"
ui:
  text-dimmed:
    light: "#6e685e"
    dark: "#948d80"
  text-muted:
    light: "#5f5a51"
    dark: "#aaa497"
  text-toned:
    light: "#4a463f"
    dark: "#c4beb2"
  text:
    light: "#33302b"
    dark: "#d8d3c9"
  text-highlighted:
    light: "#1a1815"
    dark: "#f5f2eb"
  bg:
    light: "#fbfaf8"
    dark: "#141311"
  bg-muted:
    light: "#f5f4f0"
    dark: "#1b1916"
  bg-elevated:
    light: "#eceae4"
    dark: "#23201c"
  bg-accented:
    light: "#e0ded6"
    dark: "#2d2923"
  border:
    light: "#d9d5cc"
    dark: "#35302a"
  border-muted:
    light: "#e6e3dc"
    dark: "#26231e"
  border-accented:
    light: "#bdb8ae"
    dark: "#4d463c"
  radius: "0.125rem"
  container: "100%"
  primary:
    light: "oklch(50% 0.15 58)"
    dark: "oklch(80% 0.15 75)"
---

# Drydock

A drawing sheet on a hatched ground.
Three solid panels fill the viewport edge to edge:
the navigation on the left,
the sheet with the text in the middle,
and the page index on the right.
The canvas between them is hatched with fine diagonal lines
under a faint amber glow at the top.
On phones and tablets the panels give way to a single column,
and the page itself carries the hatch.

Inter carries the text and Geist Mono carries every annotation:
numbered section labels in the navigation,
language labels and line numbers on listings,
column heads, caption labels, and the footer's title-block strip.
Measured boxes (terminal, code, hovered controls) carry amber corner marks,
each section opens with a full-width rule that starts in amber,
and construction lines (`hr`, label separators) are dashed.
Surfaces are warm cream in light mode and warm graphite in dark mode,
with corners cut to 2px.

`colors.chromaScale` is `1`.
