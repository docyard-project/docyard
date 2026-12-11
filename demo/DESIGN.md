---
name: Docyard Editorial Design System
version: "1.0.0"
colors:
  primary:
    50: "oklch(97% 0.012 155)"
    100: "oklch(94% 0.027 155)"
    200: "oklch(87% 0.062 155)"
    300: "oklch(78% 0.11 155)"
    400: "oklch(68% 0.155 155)"
    500: "oklch(57% 0.18 155)"
    600: "oklch(49% 0.17 155)"
    700: "oklch(41% 0.15 155)"
    800: "oklch(34% 0.11 155)"
    900: "oklch(27% 0.08 155)"
    950: "oklch(19% 0.05 155)"
    hex: "#10b981"
    docyardHue: 155
  secondary:
    hex: "#6c7278"
    docyardHue: 225
    description: "Antwerp Blue: neutral slate for cross-reference machinery and UI chrome"
  tertiary:
    docyardHue: 75
    description: "Maple: warm amber for code chrome and language labels"
  quaternary:
    docyardHue: 333
    description: "Lilac: magenta-violet for citations and bibliography keys"
  status:
    info:
      {
        docyardHue: 245,
        description: "Conventional blue ramp for informational callouts",
      }
    success:
      {
        docyardHue: 170,
        description: "Editorial green ramp for success alerts",
      }
    warning: { docyardHue: 80, description: "Ochre ramp for warning notices" }
    error:
      {
        docyardHue: 25,
        description: "Red ramp for error states and destructive actions",
      }
  surface:
    light: "#f8fafc"
    dark: "#0b0f19"
    slate: "#1a1c1e"
typography:
  fonts:
    display: '"Source Serif 4", Georgia, "Times New Roman", serif'
    body: '"DM Sans", ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif'
    mono: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace'
  opticalSizes:
    displayHero: "opsz 60"
    displayHeading: "opsz 36"
    bodyText: "opsz 18"
    uiLabel: "opsz 12"
  size:
    xs: "0.75rem"
    sm: "0.875rem"
    base: "1.0rem"
    lg: "1.125rem"
    xl: "1.25rem"
    2xl: "1.5rem"
    3xl: "2.0rem"
spacing:
  2xs: "0.25rem"
  xs: "0.5rem"
  sm: "0.75rem"
  md: "1.0rem"
  lg: "1.5rem"
  xl: "2.0rem"
  2xl: "3.0rem"
  3xl: "4.0rem"
border:
  radius:
    xs: "2px"
    sm: "4px"
    md: "6px"
    lg: "8px"
    xl: "10px"
    2xl: "12px"
    3xl: "16px"
ui:
  radius: "6px"
elevation:
  2xs: "0 1px 2px rgb(0 0 0 / 0.04)"
  xs: "0 1px 3px rgb(0 0 0 / 0.06), 0 1px 2px rgb(0 0 0 / 0.04)"
  sm: "0 2px 4px rgb(0 0 0 / 0.05), 0 1px 2px rgb(0 0 0 / 0.04)"
  md: "0 4px 8px rgb(0 0 0 / 0.06), 0 2px 4px rgb(0 0 0 / 0.04)"
  lg: "0 8px 16px rgb(0 0 0 / 0.07), 0 4px 8px rgb(0 0 0 / 0.04)"
  xl: "0 16px 24px rgb(0 0 0 / 0.08), 0 8px 12px rgb(0 0 0 / 0.04)"
  2xl: "0 24px 48px rgb(0 0 0 / 0.1), 0 12px 24px rgb(0 0 0 / 0.06)"
---

# Design rationale

Docyard's chrome stays quiet so the reader's attention goes to prose, code, and diagrams.

## Principles

1. Headings use the serif `Source Serif 4`;
   body text and UI use the sans-serif `DM Sans`.
2. Both are variable fonts.
   Hero titles use optical size `opsz 60`,
   section headings `opsz 36`,
   and body text `opsz 18`.
3. Colors come from OKLCH ramps (`--ramp-50` through `--ramp-950`),
   so equal steps in a ramp look equally far apart
   in both light and dark mode.
4. Layered drop shadows, not 1px outline rings,
   raise cards and popovers.

## Usage

### Color roles

- Use the primary color (`{colors.primary.500}`) only for interactive elements:
  primary buttons, the active navigation item, and callout highlights.
  Don't use it for body text or background fills.
- Use the secondary slate (`{colors.secondary.hex}`)
  for cross-reference badges, float labels, and borders,
  and the tertiary amber for inline code chrome and code language labels.
- Light mode uses the `{colors.surface.light}` background,
  dark mode `{colors.surface.dark}`.

### Typography

- The serif is for headings (`h1` to `h6`) and document titles only,
  never for UI labels, navigation links, or tables.
- The sans-serif covers body text, lists, navigation, badges, and form controls.
- The monospace font (`{typography.fonts.mono}`) is for code,
  terminal commands, API signatures, and timestamps.

### Spacing

- Spacing, padding, and margins follow an 8px scale with a 4px half-step
  (`{spacing.2xs}` through `{spacing.3xl}`).
- `{spacing.2xl}` separates sections.

## Rules

| Topic      | Do                                                                                      | Don't                                                                      |
| :--------- | :-------------------------------------------------------------------------------------- | :------------------------------------------------------------------------- |
| Color      | Reference the ramps and roles (`{colors.primary.500}`, `{colors.secondary.hex}`).       | Use stock Tailwind colors (`blue-500`, `red-500`) or raw hex codes in CSS. |
| Typography | Use `Source Serif 4` for headings at `opsz 60` (heroes) or `opsz 36` (sections).        | Use the serif in body text, sidebars, buttons, or badges.                  |
| Elevation  | Raise cards and popovers with `{elevation.md}` or `{elevation.lg}`.                     | Use a 1px outline ring where a surface should look raised.                 |
| Spacing    | Stay on the scale (`8px`, `16px`, `24px`, `32px`, `48px`, `64px`, plus 4px half-steps). | Use off-scale values such as `13px` or `21px`.                             |
| Radius     | Use `{border.radius.md}` for cards and inputs.                                          | Use 0px corners or full pills on content containers.                       |
| Tokens     | Reference tokens by path (`{spacing.md}`, `{ui.radius}`).                               | Hard-code pixel values or font stacks in components or stylesheets.        |
