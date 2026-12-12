---
title: Component showcase
description: Every component and content element Docyard offers, on one page, for comparing design presets side by side.
navigation:
  icon: i-lucide-layout-grid
---

This page gathers every content element and component that Docyard renders from Markdown,
so a design preset can be judged in one pass.
Switch presets with the picker in the header
and watch how the type, spacing, colors, and surfaces respond.

## 1. Text

A documentation page spends most of its length on plain running text,
so the body paragraph deserves the closest look.
A good measure keeps each line between roughly sixty and seventy-five characters,
the leading leaves enough room for ascenders and descenders to stay clear of each other,
and the color of the text sits comfortably against the page without glare.
When those three things are right, a reader can follow a long explanation
without noticing the typography.

This second paragraph shows the space between paragraphs
and how the rhythm holds over a longer stretch of prose.
Typographers call the overall gray value of a block of text its “color”;
it depends on the typeface, the weight, the tracking, and the line spacing together.
Details matter here: curly quotes instead of straight ones, a proper apostrophe in “it’s”,
an en dash in ranges such as 2024–2026, and
a real ellipsis when a thought trails off…

Inline styles appear inside ordinary sentences:
**bold text** for strong emphasis,
_italic text_ for titles and stress,
~~struck-through text~~ for retractions,
and `inline code` for identifiers such as `defineAppConfig()`.
A link can point to another page, like the [Quarto showcase](/quarto),
or to an external site, like the [Nuxt Content documentation](https://content.nuxt.com).

Small inline components sit on the same baseline as the text.
Press :client-only[:u-kbd{value="meta"}] :u-kbd{value="K"} to open search,
or :u-kbd{value="Esc"} to close it.
Badges label the state of a feature:
:u-badge[Stable]{color="success"},
:u-badge[Beta]{color="warning"},
:u-badge[Deprecated]{color="error" variant="subtle"},
and :u-badge[Internal]{color="neutral" variant="outline"}.

## 2. Headings

The section titles on this page are second-level headings.
The level below them follows here, with a line of text
to show the space above and below.

### A third-level heading

Third-level headings divide a section into topics
and appear in the table of contents on the right.

Docyard pages keep to three heading levels:
the page title, sections, and topics.

## 3. Lists

An unordered list:

- A short item.
- A longer item that runs past the end of the line,
  so that the hanging indent of the second line is visible next to the marker.
- A final item.

An ordered list:

1. Install the dependencies.
2. Start the development server.
3. Open the site in a browser.

A nested list, mixing both kinds:

- Authoring formats
  - Markdown with MDC components
  - Quarto documents
    1. Frontmatter is normalized.
    2. Code cells render as plain listings.
  - Jupyter notebooks
- Page types
  - Blog posts
  - Papers

A task list:

- [x] Write the content.
- [x] Pick a design preset.
- [ ] Publish the site.

## 4. Block quote

> The details are not the details.
> They make the design.
>
> Charles Eames

A longer quotation shows how the quote style holds over several lines:

> A page of documentation is read by someone in the middle of a task.
> They arrive with a question, scan for the answer, and leave.
> Every choice on the page, from the size of the type
> to the space around a code block,
> either shortens that visit or lengthens it.

## 5. Callouts

Docyard offers five callout types.
The first three below use their default titles.

::: {.callout-note}
A note adds context that is useful but not essential.
The reader can skip it and still follow the page.
:::

::: {.callout-tip}
A tip suggests a shortcut or a better way to do something,
such as running `bun run dev` to preview changes with hot reload.
:::

::: {.callout-important}
An important callout carries information the reader must not miss.
:::

A callout can take a custom title:

::: {.callout-warning title="Rebuild after changing the syntax theme"}
A warning describes something that could cause problems if ignored.
This one also contains a list:

- clear the content cache;
- restart the build.
:::

A callout can start collapsed; select its title to open it:

::: {.callout-caution collapse="true"}
A caution marks a step with consequences that are hard to undo.
This one stays folded until the reader asks for it.
:::

The alert blockquotes of GitHub and Obsidian
render as the same callouts,
so a README's notes keep their look on the site:

> [!NOTE]
> A GitHub alert names one of the five types in capitals.

> [!danger]- An Obsidian callout with a title
> Obsidian adds a title after the marker
> and `-` or `+` to fold the callout.
> Its other types, such as `danger`,
> take the style of the nearest of the five.

## 6. Code

A plain fence, with no language and so no highlighting:

```
docyard-demo/
├── app/
├── content/
└── public/
```

A fence with a language:

```ts
interface Preset {
  name: string;
  radius: number;
  dark?: boolean;
}

export function describe(preset: Preset): string {
  const mode = preset.dark ? "dark" : "light";
  return `${preset.name} (${mode}, radius ${preset.radius}px)`;
}
```

A fence with a filename, which renders as a title bar above the listing:

```python [prepare.py]
from pathlib import Path


def load_rows(path: Path) -> list[str]:
    """Read non-empty lines from a text file."""
    return [line for line in path.read_text().splitlines() if line.strip()]
```

A block with a long line, to show how overflow is handled:

```bash
curl --silent --show-error --location --header "Accept: application/json" --header "User-Agent: docyard-demo" "https://example.com/api/v1/search?query=typography&limit=100&offset=0&sort=relevance" | jq '.results[] | {title, url}'
```

Code tabs present two alternatives in the same place:

::code-tabs{match-label="Python" direct-label="TypeScript"}
#match

```python
def greet(name: str) -> str:
    return f"Hello, {name}!"
```

#direct

```ts
function greet(name: string): string {
  return `Hello, ${name}!`;
}
```

::

### Inline code in a heading: `useAppConfig()`

Headings sometimes name a function or an option,
so inline code has to work at heading size as well.

## 7. Tables

A plain Markdown table with a right-aligned numeric column:

| Item  | Category | Weight (kg) |  Count |
| ----- | -------- | ----------: | -----: |
| Alpha | Lorem    |         2.5 |  1,284 |
| Beta  | Ipsum    |        0.75 |    312 |
| Gamma | Dolor    |        18.0 | 12,960 |
| Delta | Sit amet |         4.2 |     47 |

A table with a caption and a label is numbered and can be cross-referenced:

| Format   | Extension | Executes code |
| -------- | --------- | ------------- |
| Markdown | `.md`     | No            |
| Quarto   | `.qmd`    | No            |
| Notebook | `.ipynb`  | Before build  |
| Markdoc  | `.mdoc`   | No            |

: Authoring formats that Docyard renders {#tbl-formats}

@tbl-formats lists the formats;
the reference in this sentence links back to the table and shows its number.

## 8. Figures and images

A labeled image becomes a numbered figure with a caption:

![A placeholder illustration used throughout the demo](/image.svg){#fig-placeholder}

@fig-placeholder is referenced here by its label.
An image without a label renders inline, with no number and no caption:

![The same placeholder illustration, without a label](/image.svg)

## 9. Math

Inline math sits within a sentence:
the identity $e^{i\pi} + 1 = 0$ relates five constants,
and a sample mean is written $\bar{x} = \frac{1}{n}\sum_{i=1}^{n} x_i$.

A labeled display equation is numbered:

$$
\mathcal{L}(\theta) = -\frac{1}{N} \sum_{i=1}^{N} \sum_{c=1}^{C} y_{i,c} \log \hat{y}_{i,c}(\theta)
$$ {#eq-cross-entropy}

The objective in @eq-cross-entropy is the cross-entropy loss.
An unlabeled display equation carries no number:

$$
\int_{0}^{\infty} e^{-x^2} \, dx = \frac{\sqrt{\pi}}{2}
$$

## 10. Citations and footnotes

A narrative citation names the source in the sentence, as in @smith2023.
A parenthetical citation follows the claim [@docyard2026],
and several sources can share one pair of brackets [@docyard2026; @smith2023].

Footnotes hold remarks that would interrupt the sentence.[^aside]
A second footnote shows the numbering.[^second]

[^aside]: This is the text of the first footnote, with a link back to its reference.

[^second]: Footnotes are collected at the end of the page.

The bibliography lists the sources cited on this page:

::bibliography
::

## 11. Steps

:::docyard-steps
::docyard-step{title="Create the page"}
Add a Markdown file to the `content/` directory:

```bash
touch content/guide.md
```

::
::docyard-step{title="Write the frontmatter"}
Give the page a `title`, a `description`, and a `navigation.icon`.
::
::docyard-step{title="Preview the result"}
Open the page in the browser; the development server reloads it on every save.
::
:::

## 12. Diagram

A fence with the language `mermaid` renders as a diagram:

```mermaid
graph LR
    A[Markdown source] --> B[Remark transforms]
    B --> C{Has components?}
    C -- Yes --> D[MDC nodes]
    C -- No --> E[Plain HTML]
    D --> F[Rendered page]
    E --> F
```

## 13. Nuxt UI components

Any globally registered Nuxt UI component can be used through MDC syntax.

An alert:

::u-alert
---
icon: i-lucide-megaphone
color: primary
variant: subtle
title: A new release is available
description: Version 2.0 adds design presets, a theme picker, and recolorable syntax highlighting.
---
::

A card with nested content:

::u-card
A card groups related content on a raised surface.
It can hold **formatted text**, a badge (:u-badge[nested]{color="neutral"}),
and a citation [@docyard2026].
::

Buttons in several variants:

:u-button[Primary]{to="/components"}
:u-button[Outline]{to="/components" color="neutral" variant="outline"}
:u-button[Soft]{to="/components" variant="soft" trailing-icon="i-lucide-arrow-right"}

Tabs:

::u-tabs
---
items:
  - label: Overview
    icon: i-lucide-book-open
    content: Tabs switch between panels that share one place on the page.
  - label: Install
    icon: i-lucide-download
    content: Run the installer, then start the development server.
  - label: Deploy
    icon: i-lucide-rocket
    content: Build the static site and upload the output directory.
---
::

An accordion:

::u-accordion
---
items:
  - label: What is a design preset?
    content: A preset is a named set of colors, typefaces, and radii that restyles the whole site.
  - label: Can a preset change code colors?
    content: Yes. Syntax tokens read their colors from variables that each preset can set.
  - label: Does switching presets need a rebuild?
    content: No. The picker applies a preset at runtime.
---
::

A separator with a label:

::u-separator{label="End of Nuxt UI components"}
::

## 14. Further Docyard components

A hero can be embedded in a page as well as on the landing page:

::docyard-hero
---
variant: minimal
eyebrow: acme-lib
title: A hero inside a page
lead: The minimal variant is a compact header for reference manuals and internal tools.
links:
  - label: See all variants
    to: /heroes
    trailingIcon: i-lucide-arrow-right
---
::

A timeline:

::docyard-timeline
---
milestones:
  - date: "2024"
    title: Project started
    description: The first commit, with a README and a plan.
  - date: "2025"
    title: Version 1.0 released
  - date: "2026"
    title: Design presets added
    description: Eleven presets restyle the same content.
---
::

A team grid:

::docyard-team-grid
---
members:
  - name: Jane Doe
    role: Lead maintainer
    links:
      - { icon: i-simple-icons-github, href: "https://github.com" }
  - name: John Smith
    role: Documentation
---
::

A contact card:

::docyard-contact-card
---
contact:
  email: hello@example.com
  address: 123 Fixture Street, Devshell City
  hours: Mon–Fri, 9 am–5 pm
---
::

A citation box:

::docyard-cite-us
---
citation:
  structured:
    key: docyard2026
    type: article
    title: "Lorem Ipsum: A Fixture Article"
    author: "Doe, Jane and Smith, John"
    journal: Example Journal
    year: "2026"
---
::

A blog card:

::docyard-blog-card
---
path: /blog/writing-good-docs
title: Writing good docs
description: A short guide to documentation that people finish reading.
date: "2026-03-01"
tags:
  - writing
---
::

An eyebrow label:

::eyebrow{label="Section label"}
::

Notebook elements, which normally come from a rendered `.ipynb` file:

:docyard-notebook-badge

::docyard-notebook-meta{last-run="2026-12-01 09:30"}
::

::docyard-notebook-output{kind="stream" data="SGVsbG8sIHdvcmxkIQo="}
::

## 15. Horizontal rule

A horizontal rule marks a change of subject within a section.

---

The text continues below the rule.
