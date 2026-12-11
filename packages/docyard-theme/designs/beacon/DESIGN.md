---
name: Beacon
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 303
    hex: "#d0b6f6"
  secondary:
    docyardHue: 303
  tertiary:
    docyardHue: 303
  quaternary:
    docyardHue: 303
  status:
    info:
      docyardHue: 258
    success:
      docyardHue: 150
    warning:
      docyardHue: 75
    error:
      docyardHue: 27
  surface:
    light: "#f4f3f8"
    dark: "#080808"
    slate: "#131313"
  chromaScale: 1
typography:
  fonts:
    display: '"Inter", ui-sans-serif, system-ui, sans-serif'
    body: '"Inter", ui-sans-serif, system-ui, sans-serif'
    mono: '"Roboto Mono", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,wght@0,400..700;1,400..700&family=Roboto+Mono:ital,wght@0,400..700;1,400&display=swap"
ui:
  text-dimmed:
    light: "#646172"
    dark: "rgb(255 255 255 / 0.6)"
  text-muted:
    light: "#595667"
    dark: "rgb(255 255 255 / 0.68)"
  text-toned:
    light: "#2f2c3a"
    dark: "rgb(255 255 255 / 0.85)"
  text:
    light: "#3a3746"
    dark: "rgb(255 255 255 / 0.78)"
  text-highlighted:
    light: "#14121c"
    dark: "#ffffff"
  text-inverted:
    light: "#ffffff"
    dark: "#131313"
  bg:
    light: "#f4f3f8"
    dark: "#080808"
  bg-muted:
    light: "#efedf6"
    dark: "#1c1c1c"
  bg-elevated:
    light: "#f1eff7"
    dark: "#1e1e1e"
  bg-accented:
    light: "#e6e3f0"
    dark: "#252525"
  bg-inverted:
    light: "#14121c"
    dark: "#ffffff"
  border:
    light: "rgb(20 16 40 / 0.1)"
    dark: "rgb(255 255 255 / 0.08)"
  border-muted:
    light: "rgb(20 16 40 / 0.08)"
    dark: "rgb(255 255 255 / 0.06)"
  border-accented:
    light: "rgb(20 16 40 / 0.2)"
    dark: "rgb(255 255 255 / 0.15)"
  border-inverted:
    light: "#14121c"
    dark: "#ffffff"
  radius: "0.375rem"
  container: "100%"
  header-height: "56px"
  primary:
    light: "#6a3fd0"
    dark: "#d0b6f6"
  secondary: "var(--ui-primary)"
  tertiary: "var(--ui-primary)"
  quaternary: "var(--ui-primary)"
layout:
  navigation: sidebar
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
    toggleSide: right
  syntax: variables
---

# Beacon

A dark-first documentation shell:
a near-black canvas,
a slim black header,
a narrow flush-left sidebar whose links share one hairline rail,
and the page itself in a single rounded charcoal panel
topped by a breadcrumb bar.
The article column is centered between the sidebar and the "on this page" rail,
and type, column, and side columns step up together on wide windows,
so the page fills the screen at every width.
Search and the version picker sit in the top bar.
Inter sets all text at a 14px body size,
and Roboto Mono sets code.
One lavender accent marks links, active markers, inline code,
the current crumb, and focus rings.
Code blocks use pink, green, yellow, and violet token colors on a slate ground;
callouts are a thin bar, a colored title, and a faint fill
in the color of their type;
tables are framed grids with a tinted header row.

Dark mode is the primary look.
The light mode keeps the same structure
on a pale lavender-gray canvas with a white panel,
and darkens the accent to a violet
so links and labels keep a 4.5:1 contrast.

`colors.chromaScale` is `1`.
