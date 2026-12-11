# Skiff

A preset with large type, large corner radii, a teal accent,
and a reading column centered between the two side columns.

## What it sets

- **Layout block:**
  the sidebar's sections as header tabs (`navigation: tabs`),
  the active tab's pages in the sidebar,
  a field-style search in the header,
  inline breadcrumbs above the title,
  the "On this page" rail on the right,
  and the mobile menu button on the left.
- **Page geometry:**
  the header and the footer span the viewport edge to edge;
  the sidebar holds the left viewport edge (16 to 20rem wide)
  and the rail holds the right one (14 to 20rem wide);
  the reading column (at most 51rem) is centered in the space between them,
  at the same position on pages with and without a rail.
  From 2200px the side columns grow to 23rem
  and the column to 58rem.
  Listing pages (blog, papers) lay their entries out as a grid of cards
  across the whole area right of the sidebar,
  and the landing page's hero is a tinted, rounded band of the same width.
- **Header:**
  logo, then pill section tabs, then four filled pill controls at the right
  (search field, version switch, color-mode toggle, design button),
  all 40px high with one corner radius and no border.
  The logo, the sidebar text, and the footer text share a 20px left edge.
- **Typography:**
  Figtree for headings and text,
  Source Code Pro for code
  (both open-licensed families loaded from Google Fonts,
  in the weights the stylesheet uses: 400, 500, 700, and 800),
  17px body text on a 30px line,
  bold 40/28/24/20px headings (32/24/20px on phones).
- **Color:**
  teal links (`#087ea4`, dark `#58c4dc`) without underlines,
  a deeper teal (`#05607d`) for text on tinted grounds,
  and a white ground (dark `#23272f`);
  extra.css pins the exact values under `:root` and `.dark`.
  Text colors meet a 4.5:1 contrast ratio in both modes.
- **Components:**
  white code cards with a three-layer shadow (dark `#16181d`)
  and a round copy button,
  accent-underlined file-name and code tabs,
  tinted callouts with a 24px colored title
  (green notes and tips, yellow warnings and cautions,
  red important notes, purple collapsible callouts),
  tables with a rounded header band over hairline rows,
  previous/next links as two rounded cards,
  one 2px accent focus ring on every interactive element,
  nested sidebar pages along a guide line,
  and an uppercase breadcrumb trail of the page's ancestors.
- **Responsive behavior:**
  the "On this page" rail shows at 1280px and wider;
  below 1024px it becomes a rounded collapsible bar under the page title;
  below 640px callouts run to the screen edges
  and previous/next links stack.
