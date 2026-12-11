# Semaphore

A design modeled on a code editor and terminal:
code set in JetBrains Mono, a violet accent, and warm stone tones.

## Layout

The page is a workspace of three panes divided by hairlines
that fills the viewport at every width.
The header and the status-line footer span the viewport edge to edge.
The navigation sidebar sits on the left edge
and the page outline on the right edge, as a full-height pane.
The article column is centered between them;
running text stops at about 90 characters,
while code blocks, tables, and figures may use the full column.
Listing pages (blog, papers) lay their entries out as a grid of panels.
Above 2200px the whole interface scales up one step.

## Character

- Code blocks are warm-black terminal panels in both color modes,
  with a title bar that names the file or the language.
- Headings and section labels are set in JetBrains Mono,
  and the breadcrumb trail (enabled by the `layout` block) reads as a file path.
- Callouts are annotated code notes with short uppercase labels.
- The footer is an editor status line with the brand in a violet segment.
- One violet accent serves links, active entries, the focus ring, and the primary button.

## Tokens

See [DESIGN.md](DESIGN.md) for the full token specification,
and [extra.css](extra.css) for the shell and component styling.
