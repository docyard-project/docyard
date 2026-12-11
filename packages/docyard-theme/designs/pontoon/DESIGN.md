---
name: Pontoon
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 168
  secondary:
    docyardHue: 168
  tertiary:
    docyardHue: 208
  quaternary:
    docyardHue: 248
  status:
    info:
      docyardHue: 278
    success:
      docyardHue: 168
    warning:
      docyardHue: 114
    error:
      docyardHue: 32
  surface:
    light: "#ffffff"
    dark: "#131a1c"
    slate: "#1a2426"
  chromaScale: 1
typography:
  fonts:
    display: '"Inter", ui-sans-serif, system-ui, sans-serif'
    body: '"Inter", ui-sans-serif, system-ui, sans-serif'
    mono: '"JetBrains Mono", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Inter:ital,wght@0,400;0,500;0,600;0,700;1,400&family=JetBrains+Mono:wght@400;500;600;700&display=swap"
ui:
  text-dimmed:
    light: "#646b73"
    dark: "#939da1"
  text-muted:
    light: "#5c636b"
    dark: "#a1aaad"
  text-toned:
    light: "#3d4145"
    dark: "#d3d7d9"
  text:
    light: "#3d4145"
    dark: "#d3d7d9"
  text-highlighted:
    light: "#1a1c1e"
    dark: "#f2f5f5"
  bg:
    light: "#ffffff"
    dark: "#131a1c"
  bg-muted:
    light: "#f3f4f6"
    dark: "#1a2426"
  bg-elevated:
    light: "#f3f4f6"
    dark: "#1f2a2d"
  bg-accented:
    light: "#e6e8eb"
    dark: "#2b383b"
  border:
    light: "#d5d8dc"
    dark: "#2a3b3f"
  border-muted:
    light: "#e4e6e9"
    dark: "#1f2d30"
  border-accented:
    light: "#b5bac0"
    dark: "#3c5a60"
  radius: "0.5rem"
  header-height: "52px"
  primary:
    light: "#006e52"
    dark: "#58d3ae"
layout:
  navigation: tabs
  breadcrumbs: none
  search:
    style: field
  sidebar:
    title: true
  toc:
    placement: rail
    bottomPlacement: rail
  header:
    toggleSide: right
---

# Pontoon

A card-based design:
a light gray canvas with the navigation in a floating white card
and the content in one white card that fills the rest of the viewport.
Inter sets all text at 15/24 and JetBrains Mono sets code at 13/20.
The grays are cool and near neutral,
and a single green accent marks links, the focus ring, the primary button,
and the "you are here" markers.

The navigation card has small uppercase group labels
and a gray pill with a short green bar for the current page.
The "on this page" rail sits at the right edge of the content card,
and the reading column is centered between the two.
Code sits in a dark teal card in both color modes.
Callouts are tinted boxes with a faint outline
(gray notes, purple tips, olive cautions, red critical notices).
Tables, listing cards, and previous/next links share one rounded, bordered white surface.

Corners follow one scale derived from the radius
(6px chips, 8px controls, 10px boxes, 12px cards),
and every rule is one pixel.

Dark mode moves to a blue-green near-black canvas with slightly lighter cards
and a lighter tone of the same green.
