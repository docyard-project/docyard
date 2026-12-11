---
name: Horizon
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 220
    hex: "#0f172a"
  secondary:
    docyardHue: 220
    hex: "#475569"
  tertiary:
    docyardHue: 220
  quaternary:
    docyardHue: 200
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
    light: "#fcfcfc"
    dark: "#0a1520"
    slate: "#111d2a"
  chromaScale: 0.85
typography:
  fonts:
    display: '"Geist", ui-sans-serif, system-ui, -apple-system, sans-serif'
    body: '"Geist", ui-sans-serif, system-ui, -apple-system, sans-serif'
    mono: '"Geist Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  link: "https://fonts.googleapis.com/css2?family=Geist:wght@100..900&family=Geist+Mono:wght@100..900&display=swap"
ui:
  text-dimmed:
    light: "#696c73"
    dark: "#909bab"
  text-muted:
    light: "#5c5f66"
    dark: "#a3adba"
  bg:
    light: "#fcfcfc"
    dark: "#0a1520"
  bg-muted:
    light: "#f6f6f5"
    dark: "#111d2a"
  bg-elevated:
    light: "#f0f0ee"
    dark: "#162230"
  bg-accented:
    light: "#e7e7e4"
    dark: "#1c2a3a"
  border:
    light: "#e2e2df"
    dark: "#263545"
  border-muted:
    light: "#ececea"
    dark: "#1f2e3e"
  border-accented:
    light: "#cfcfcb"
    dark: "#324556"
  radius: "0.25rem"
  container: "100%"
  primary:
    light: "oklch(24% calc(0.09 * var(--chroma-scale)) 250)"
    dark: "oklch(92% calc(0.035 * var(--chroma-scale)) 250)"
  secondary: "var(--ui-primary)"
  quaternary: "var(--ui-primary)"
---

# Horizon

One family, Geist, sets every role,
and weight and space build the hierarchy instead of a serif pairing.
The ground is a neutral near-white and the palette near monochrome,
with almost no chrome.
A single ink color serves links and every accent role,
hairlines replace boxes,
and labels are letterspaced uppercase.

The layout uses the whole viewport.
The header and footer run edge to edge,
the navigation sits at the left edge without a dividing rule,
the "On this page" list sits at the right edge,
and the reading column is centered in the space between them.
Running text stops at about 95 characters;
above 2200px the whole interface scales up one step.

Components carry as little frame as possible:
callouts are a left rule with a status-colored icon,
tables are ruled and unboxed,
code sits on a faint fill with a slate and steel-blue syntax ramp,
and previous/next links are plain text.

Boxes (listings, diagrams, cards, images, buttons, header controls)
share a 0.375rem corner radius;
small chips (inline code, badges, the copy button) use the 0.25rem token.
Header controls share one height and one faint fill.
The logo, the sidebar entries, and the footer brand share one left edge.

`colors.chromaScale` is `0.85`:
enough chroma for the ink primary and the status icons to read clearly
while the ground stays near neutral.
