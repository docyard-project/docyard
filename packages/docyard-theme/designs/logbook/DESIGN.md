---
name: Logbook
extends: base
version: "1.0.0"
colors:
  primary:
    docyardHue: 155
    hex: "#10b981"
  secondary:
    docyardHue: 225
    hex: "#6c7278"
  tertiary:
    docyardHue: 75
  quaternary:
    docyardHue: 333
  status:
    info:
      docyardHue: 245
    success:
      docyardHue: 170
    warning:
      docyardHue: 80
    error:
      docyardHue: 25
  surface:
    light: "#f8fafc"
    dark: "#121211"
    slate: "#191918"
  chromaScale: 1
typography:
  fonts:
    display: '"Source Serif 4", Georgia, "Times New Roman", serif'
    body: '"DM Sans", ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif'
    mono: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  link: "https://fonts.googleapis.com/css2?family=DM+Sans:ital,opsz,wght@0,9..40,100..1000;1,9..40,100..1000&family=JetBrains+Mono:ital,wght@0,100..800;1,100..800&family=Source+Serif+4:ital,opsz,wght@0,8..60,200..900;1,8..60,200..900&display=swap"
ui:
  text-dimmed:
    light: "#6b645e"
    dark: "#9d968f"
  text-muted:
    light: "#5c554f"
    dark: "#b3aca6"
  text-toned:
    light: "var(--ui-color-neutral-600)"
    dark: "#cbc5ba"
  text:
    light: "var(--ui-color-neutral-700)"
    dark: "#ddd7cc"
  text-highlighted:
    light: "var(--ui-color-neutral-900)"
    dark: "#f2ede3"
  bg:
    light: "#f8fafc"
    dark: "#121211"
  bg-muted:
    light: "#f1f5f9"
    dark: "#191918"
  bg-elevated:
    light: "#e2e8f0"
    dark: "#1f1e1d"
  bg-accented:
    light: "#cbd5e1"
    dark: "#2b2a28"
  border:
    light: "#cbd5e1"
    dark: "#34322f"
  border-muted:
    light: "#e2e8f0"
    dark: "#262523"
  border-accented:
    light: "#94a3b8"
    dark: "#4d4a45"
  radius: "0.125rem"
  primary:
    light: "color-mix(in oklab, var(--ui-color-primary-600), black calc(70% * var(--dy-mono)))"
    dark: "oklch(68% 0.062 155)"
  secondary: "var(--lb-accent-ink)"
  tertiary: "var(--lb-accent-ink)"
  quaternary: "var(--lb-accent-ink)"
  success:
    light: "var(--ui-color-success-600)"
    dark: "oklch(68% 0.062 170)"
  info:
    light: "var(--ui-color-info-600)"
    dark: "oklch(68% 0.062 245)"
  warning:
    light: "var(--ui-color-warning-600)"
    dark: "oklch(68% 0.062 80)"
  error:
    light: "var(--ui-color-error-600)"
    dark: "oklch(68% 0.062 25)"
---

# Logbook

A design for long-form reading.
Titles, headings, and running text are set in a serif;
navigation, callouts, and tables use a sans-serif;
links, rules, and drop caps take a green accent.

The page fills the window:
the header and footer run edge to edge,
the navigation is attached to the left edge
and the "On this page" rail to the right,
and the reading column is centered between them.
The running text grows with the window, together with the column.

The serif body face is set larger than the theme's default,
17px on a laptop up to 22px on a very large monitor,
because Source Serif reads small next to a sans-serif at the same size.
Headings, the lead, captions, listing titles, and code inside an article
are sized in step with it.
Navigation, controls, labels, tables, and callout titles
keep the base sizes.
Headings carry no letter-spacing,
and size and weight, not color, set the hierarchy.

The page ground has a fine paper grain,
generated in the stylesheet and drawn at a few percent,
which shows in the margins, the sidebar, and the header.
Code, callouts, and other filled blocks sit flat on top of it.
One hairline closes the header.
Blocks carry no shadows,
and a thin rule and an indent mark block quotes in place of a panel.

The hero lead and each page's description are serif italic standfirsts,
green serif drop caps open blog articles,
code sits on white panels in light mode,
tables are ruled without a box,
and a 2px emerald rule closes the footer.

Dark mode is the same page printed in reverse:
warm off-white ink on a neutral near-black ground,
with hairline rules in place of the emerald marks.
The only color is a muted sage for links, focus rings, and the short heading rules.
Callouts, alerts, badges, and tables are neutral,
and code uses a low-chroma palette.

One accent serves the whole page.
The preset's stylesheet points the secondary, tertiary, and quaternary roles
(cross-references, citations) at the same green as ordinary links,
so the hues listed for those roles above apply only to a site that drops the stylesheet.
Corners are nearly square:
boxes use a 0.125rem corner radius, matching `ui.radius`,
and every other radius follows from it.

`colors.chromaScale` is `1`, so the full color ramp is active.
The token is one value for both modes;
for dark mode the preset's stylesheet sets its own muted values
for the primary green and the four status colors.
