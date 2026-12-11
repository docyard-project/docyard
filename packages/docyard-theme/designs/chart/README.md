# Chart

A technical sheet on a grid-paper ground.

## Character

- Neutral light gray surfaces (near black in dark mode).
  Header, navigation, article sheet, rail, and footer are solid panels;
  the open canvas between them on wide screens is grid paper
  (fine lines every 8px, stronger lines every 40px).
  The grid never runs behind text.
- Manrope for body text, Recursive for the page title and section headings,
  JetBrains Mono for the landing title, code,
  and small uppercase tracked labels.
- Hairlines only: every rule is 1px in the border color.
- Near-square corners (2px).
- Red, used sparingly, marks
  the primary button, links, the active page and heading,
  the short bar above each section heading,
  and the `§` mark of the hero eyebrow.
- The landing terminal has a gray title strip with three dots
  and a soft red glow below it.

## Layout

The layout fills the viewport at every width.
The translucent header and the footer run edge to edge.
The navigation sits on the left viewport edge,
divided from the article by a hairline that falls on a grid line.
The "On this page" outline is a floating panel over the grid at the right,
so it reads apart from the navigation,
and starts level with the page title, on the landing page too.
The article column grows to 50rem and is then centered between them
on a solid sheet with a hairline on each side;
running text stops at 46rem,
while code listings, tables, and figures may use the whole column.
Below about 1300px the sheet fills the space between navigation and rail,
so no canvas shows; phones show no grid at all.
Pages without a rail (listings, references) center the same column
in the area right of the navigation.
From 2200px wide the whole sheet scales up one step.

## Tokens

See [DESIGN.md](DESIGN.md) for the token specification
and [extra.css](extra.css) for the component styling.
