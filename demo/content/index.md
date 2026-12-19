---
title: Docyard Demo
description: Fixture site that exercises every Docyard authoring feature against the theme.
hero:
  variant: featured
  badge:
    label: All hero variants
    to: /heroes
  lead: Fixture site that exercises every Docyard authoring feature against the theme.
  specs:
    - Fixture site
    - Explicit mode
  terminal: |
    # serve the demo with hot reload
    bun run dev
    # static production build
    DOCYARD_SKIP=1 bun run build
---

Each page below tests one part of Docyard.
Switch design presets with the **Preset** button in the header;
every page renders in the preset you pick.

## Content elements

[Component showcase](/components) puts every element and component on one page:
text, lists, callouts, code, tables, figures, math, citations,
steps, diagrams, and the Nuxt UI and Docyard components.
Use it to compare presets.

[Hero variants](/heroes) renders each layout of the landing hero.

## Authoring formats

- [Quarto](/quarto) is a `.qmd` file
  with Quarto-only frontmatter keys and executable code-cell fences.
- [MDC](/mdc) writes the component syntax by hand
  that the Quarto-style shortcuts compile to.
- [Markdoc](/markdoc) covers variables, conditionals, tags, and functions.
- [Notebook](/notebook) is a Jupyter notebook with stream, result, and image outputs.

## API references

Each reference is extracted from a small fixture library:

- [Python](/api/docyard_demo_py), a job queue;
- [Rust](/api/docyard_demo_rs), a 2D geometry crate;
- [TypeScript](/api/docyard-demo-ts), a set of components and utilities;
- [OpenAPI](/api/widgets), a widgets service.

## Page types

[About](/about), [Contact](/contact), [Blog](/blog),
[Privacy](/legal/privacy), and the papers
([structured citation](/papers/structured-citation),
[pasted BibTeX](/papers/bibtex-citation))
each use their own template.
[Roadmap](/roadmap) gets the About template from the site config instead of its frontmatter.
[A page without Markdown](/no-markdown) and [an unlisted page in llms.txt](/unlisted-in-llms)
set the Markdown and LLM file keys in their frontmatter.

## Landing and benchmark components

The [landing page demo](/landing-demo) assembles the blocks
for a project's marketing homepage.
[Benchmarks](/benchmarks) shows the benchmark explorer, chart, and table.

An archived [v1.0.0 snapshot](/v1) shows the version picker and archive banner.
