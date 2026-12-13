---
title: Design specimen
description: Every page type, element, and component of a Docyard site, for developing a design.
hero:
  variant: featured
  badge:
    label: All hero variants
    to: /heroes
  lead: Every page type, element, and component of a Docyard site, for developing a design.
  specs:
    - Design specimen
    - Reloads on edit
  terminal: |
    # serve it, reloading on edits
    docyard design preview
    # build it and check every page
    docyard design preview --check
---

The pages below show a design on every part of a Docyard site.
Editing the design's `DESIGN.md` or `extra.css`
restarts the development server with the change.

## Content elements

[Component showcase](/components) puts every element and component on one page:
text, lists, callouts, code, tables, figures, math, citations,
steps, diagrams, and the Nuxt UI and Docyard components.

[Hero variants](/heroes) renders each layout of the landing hero.

## Authoring formats

- [Quarto](/quarto) is a `.qmd` file
  with Quarto-only frontmatter keys and executable code-cell fences.
- [MDC](/mdc) writes the component syntax by hand.
- [Notebook](/notebook) is a Jupyter notebook with stream, result, and image outputs.

## API references

- [Python](/api/docyard_demo_py), a job queue;
- [Rust](/api/docyard_demo_rs), a 2D geometry crate;
- [TypeScript](/api/docyard-demo-ts), a set of components and utilities;
- [OpenAPI](/api/widgets), a widgets service.

## Page types

[About](/about), [Contact](/contact), [Blog](/blog),
[References](/references), and the papers
([structured citation](/papers/structured-citation),
[pasted BibTeX](/papers/bibtex-citation))
each use their own template.
The footer links to the [privacy](/legal/privacy) and [terms](/legal/terms) pages.
