---
name: Semaphore
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 293
    hex: "#7c3aed"
  secondary:
    docyardHue: 58
    hex: "#d97706"
  tertiary:
    docyardHue: 75
  quaternary:
    docyardHue: 220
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
    light: "#fafaf9"
    dark: "#0e0d0c"
    slate: "#151312"
  chromaScale: 1
typography:
  fonts:
    display: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
    body: '"Inter", ui-sans-serif, system-ui, -apple-system, sans-serif'
    mono: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,opsz,wght@0,14..32,100..900;1,14..32,100..900&family=JetBrains+Mono:ital,wght@0,100..800;1,100..800&display=swap"
ui:
  text-dimmed:
    light: "#6b655f"
    dark: "#9c948d"
  text-muted:
    light: "#57534e"
    dark: "#b5aea8"
  text-toned:
    light: "#44403c"
    dark: "#d6d3d1"
  text:
    light: "#292524"
    dark: "#e7e5e4"
  text-highlighted:
    light: "#1c1917"
    dark: "#fafaf9"
  bg:
    light: "#fafaf9"
    dark: "#0e0d0c"
  bg-muted:
    light: "#f5f5f4"
    dark: "#151312"
  bg-elevated:
    light: "#ededeb"
    dark: "#1c1a18"
  bg-accented:
    light: "#e2e0dc"
    dark: "#262320"
  border:
    light: "#d6d3d1"
    dark: "#34302c"
  border-muted:
    light: "#e5e4e0"
    dark: "#282522"
  border-accented:
    light: "#c4c0bc"
    dark: "#46403a"
  radius: "0.5rem"
  container: "100%"
  header-height: "3.5rem"
  primary:
    light: "#6d28d9"
    dark: "#b9a2fb"
layout:
  breadcrumbs: inline
---

# Semaphore

A design modeled on a code editor and terminal:
Inter for running text,
JetBrains Mono for headings, sidebar labels, and code,
a violet accent,
and a warm stone-toned light surface over a near-black dark ground.

The page is a workspace of three panes divided by hairlines
(navigation, article, page outline) that fills the viewport at every width.
The article column is centered between the side panes;
running text stops at about 90 characters,
while code blocks, tables, and figures use the full column.

Code blocks are warm-black terminal panels in both color modes,
each with a title bar that names the file or the language.
The hero terminal is the same panel with red, amber, and green window buttons.
Sidebar group labels and the outline title follow the base label style
(small bold capitals with 6 percent letter-spacing) in the heading face.
The breadcrumb trail reads as a file path,
callouts as annotated code notes with short uppercase labels,
and the footer as an editor status line.

One violet accent serves links, the active sidebar and outline entries,
the focus ring, and the primary button.
Corners follow one scale: 0.25rem for chips and keys,
0.375rem for controls, callouts, and tables, and 0.5rem for panels and cards.
Every rule is a 1px hairline.

`colors.chromaScale` is `1`.

Letter-spacing departs from the shared rules in one place.
The heading face is monospaced, and its fixed advance reads loose at large sizes,
so the page title is tightened by 2 percent.
Section headings and smaller carry no added letter-spacing.
