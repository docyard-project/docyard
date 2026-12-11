---
name: Sextant
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 277
    hex: "#533afd"
  secondary:
    docyardHue: 277
    hex: "#533afd"
  tertiary:
    docyardHue: 272
  quaternary:
    docyardHue: 255
  status:
    info:
      docyardHue: 255
    success:
      docyardHue: 165
    warning:
      docyardHue: 41
    error:
      docyardHue: 18
  surface:
    light: "#ffffff"
    dark: "#0a1020"
    slate: "#111a33"
  chromaScale: 1
typography:
  fonts:
    display: '"Hanken Grotesk", ui-sans-serif, system-ui, sans-serif'
    body: '"Hanken Grotesk", ui-sans-serif, system-ui, sans-serif'
    mono: '"Source Code Pro", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Hanken+Grotesk:ital,wght@0,400;0,500;0,600;0,700;1,400&family=Source+Code+Pro:wght@400;500;600;700&display=swap"
ui:
  text-dimmed:
    light: "#687385"
    dark: "#8391aa"
  text-muted:
    light: "#50617a"
    dark: "#9aa7bd"
  text-toned:
    light: "#414552"
    dark: "#c1c9d2"
  text:
    light: "#3c4257"
    dark: "#c7cfdb"
  text-highlighted:
    light: "#1a1f36"
    dark: "#f5fbff"
  bg:
    light: "#ffffff"
    dark: "#0a1020"
  bg-muted:
    light: "#f7fafc"
    dark: "#111a33"
  bg-elevated:
    light: "#f4f7fa"
    dark: "#17213f"
  bg-accented:
    light: "#e3e8ee"
    dark: "#222d4f"
  border:
    light: "#e3e8ee"
    dark: "#222d4f"
  border-muted:
    light: "#ebf0f6"
    dark: "#1a2442"
  border-accented:
    light: "#d4dee9"
    dark: "#334069"
  radius: "0.375rem"
  container: "100%"
  primary:
    light: "#533afd"
    dark: "#a5b0ff"
  secondary: "var(--ui-primary)"
  quaternary: "var(--ui-primary)"
layout:
  navigation: tabs
  breadcrumbs: inline
  search:
    style: field
  sidebar:
    title: false
  toc:
    placement: rail
    bottomPlacement: rail
    title: "On this page"
  header:
    toggleSide: left
    menuDropdowns: false
  syntax: variables
---

# Sextant

A dense layout:
a white page under a pale blue-gray, two-row header
whose second row holds the top-level sections as tabs,
a section sidebar on the left viewport edge with small uppercase group labels,
an "On this page" rail on the right viewport edge,
hairline rules between the three panes,
a single indigo accent for links and active states,
and Hanken Grotesk type with Source Code Pro for code.

The article column is centered between sidebar and rail and grows with the viewport.
Running text keeps a 46rem measure;
code blocks, tables, and figures may use the whole column.

Code blocks stay dark navy in both color modes,
with pastel token colors.
Callouts are a 3px left bar over a faint fill of the bar color,
in five tones: slate notes, indigo important, green tips, amber warnings, and red cautions.
Tables are hairline rows under a tinted row of small uppercase column labels.

Light is the reference mode;
the dark mode is a navy palette built from the code-block color family.
