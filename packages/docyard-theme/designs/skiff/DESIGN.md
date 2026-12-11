---
name: Skiff
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 225
  secondary:
    docyardHue: 275
  tertiary:
    docyardHue: 255
  quaternary:
    docyardHue: 260
  status:
    info:
      docyardHue: 175
    success:
      docyardHue: 175
    warning:
      docyardHue: 60
    error:
      docyardHue: 25
  surface:
    light: "#ffffff"
    dark: "#23272f"
    slate: "#343a46"
  chromaScale: 0.7
typography:
  fonts:
    display: '"Figtree", ui-sans-serif, system-ui, sans-serif'
    body: '"Figtree", ui-sans-serif, system-ui, sans-serif'
    mono: '"Source Code Pro", ui-monospace, monospace'
  link: "https://fonts.googleapis.com/css2?family=Figtree:ital,wght@0,400;0,500;0,600;0,700;0,800;1,400;1,700&family=Source+Code+Pro:ital,wght@0,400;0,700;1,400&display=swap"
ui:
  text-dimmed:
    light: "#5e687e"
    dark: "#a6adbd"
  text-muted:
    light: "#404756"
    dark: "#ebecf0"
  text-toned:
    light: "#404756"
    dark: "#ebecf0"
  text:
    light: "#23272f"
    dark: "#f6f7f9"
  text-highlighted:
    light: "#23272f"
    dark: "#f6f7f9"
  bg:
    light: "#ffffff"
    dark: "#23272f"
  bg-muted:
    light: "#f6f7f9"
    dark: "#343a46"
  bg-elevated:
    light: "#f6f7f9"
    dark: "#343a46"
  bg-accented:
    light: "#ebecf0"
    dark: "#404756"
  border:
    light: "#ebecf0"
    dark: "#343a46"
  border-muted:
    light: "#ebecf0"
    dark: "#343a46"
  border-accented:
    light: "#d0d4dc"
    dark: "#4e5769"
  radius: "1rem"
  header-height: "4rem"
  primary:
    light: "#087ea4"
    dark: "#58c4dc"
  secondary:
    light: "#087ea4"
    dark: "#58c4dc"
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
---

# Skiff

A full-bleed layout:
a translucent header with pill section tabs after the logo
and four filled pill controls of one height at the right
(search field, version switch, color-mode toggle, design button),
a sidebar flush with the left edge whose active item is a light blue band rounded on the right,
an "On this page" rail flush with the right edge,
and a reading column of about 51rem centered between them.
Links are teal without underlines,
bold rounded display headings sit over 17px body text,
code sits in white cards lifted by a shadow,
and large tinted callouts carry titles in their accent color
(green notes and tips, yellow warnings and cautions, red important notes, purple collapsible notes).
The "On this page" rail appears from 1280px.
Listing pages are card grids, and the landing hero is a tinted rounded band.
Dark mode uses a blue-gray ground with cyan links.

`colors.chromaScale` is `0.7`; extra.css pins the exact colors.
