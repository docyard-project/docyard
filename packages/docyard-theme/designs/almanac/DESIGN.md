---
name: Almanac
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 255
    hex: "#044c9f"
  secondary:
    docyardHue: 255
  tertiary:
    docyardHue: 150
  quaternary:
    docyardHue: 255
  status:
    info:
      docyardHue: 255
    success:
      docyardHue: 150
    warning:
      docyardHue: 20
    error:
      docyardHue: 20
  surface:
    light: "#ffffff"
    dark: "#18191b"
    slate: "#212426"
  chromaScale: 1
typography:
  fonts:
    display: '"Inter", ui-sans-serif, system-ui, sans-serif'
    body: '"Inter", ui-sans-serif, system-ui, sans-serif'
    mono: '"JetBrains Mono", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,wght@0,400;0,500;0,600;0,700;1,400;1,600;1,700&family=JetBrains+Mono:ital,wght@0,400;0,500;0,600;0,700;1,400&display=swap"
ui:
  text-dimmed:
    light: "#51565d"
    dark: "#c3c7cb"
  text-muted:
    light: "#51565d"
    dark: "#c3c7cb"
  text-toned:
    light: "#51565d"
    dark: "#c3c7cb"
  text:
    light: "#000000"
    dark: "#ffffff"
  text-highlighted:
    light: "#000000"
    dark: "#ffffff"
  bg:
    light: "#ffffff"
    dark: "#18191b"
  bg-muted:
    light: "#f7f7f8"
    dark: "#212426"
  bg-elevated:
    light: "#edeef0"
    dark: "#2d3034"
  bg-accented:
    light: "#c3c7cb"
    dark: "#51565d"
  bg-inverted:
    light: "#000000"
    dark: "#ffffff"
  border:
    light: "#c3c7cb"
    dark: "#51565d"
  border-muted:
    light: "#edeef0"
    dark: "#2d3034"
  border-accented:
    light: "#c3c7cb"
    dark: "#51565d"
  border-inverted:
    light: "#51565d"
    dark: "#c3c7cb"
  radius: "0rem"
  container: "100%"
  header-height: "3.5rem"
  primary:
    light: "#044c9f"
    dark: "#a4cefe"
  secondary: "var(--ui-primary)"
  success:
    light: "#065b29"
    dark: "#70eba3"
  info: "var(--ui-primary)"
  warning: "var(--ui-error)"
  error:
    light: "#b7102c"
    dark: "#fc7d92"
layout:
  navigation: tabs
  breadcrumbs: bar
  search:
    style: button
  sidebar:
    title: true
  toc:
    placement: rail
    bottomPlacement: article
    title: "In this article"
  header:
    toggleSide: right
  syntax: variables
---

# Almanac

A flat, dense design:
a white page (near-black in dark mode) with light gray bands
for the breadcrumb bar, footer, and article footer,
pure black or white text,
underlined links,
and a single deep blue (pale blue in dark mode)
for links, active entries, and the focus outline.
Inter sets all text, with compact semibold headings,
and JetBrains Mono sets code.
Corners are square, rules are 1px gray, and nothing casts a shadow.

The shell spans the viewport as three panes divided by hairlines:
a navigation sidebar at the left edge with a filter field and the section title,
a centered content column of at most 52rem,
and an "In this article" rail at the right edge
whose links form one continuous gray line,
with the active entry filled pale blue behind a blue bar.
Nested outline entries stay on that line and indent their text only.
Sidebar groups keep a small muted chevron at the end of the row,
so every title in a list starts on the same edge,
and nested rows take a plain indent without a guide line.
The outline pane touches the article pane,
so a page without an outline reserves exactly the pane's width
and its column sits where a page with an outline puts it.
Notes, warnings, and tips are tinted boxes
with a thin colored left bar and an inline bold label.
Code samples sit in a bordered box
with a slim strip carrying the uppercase language name and a copy button.
Tables have a filled header row, bordered cells, and zebra rows.
