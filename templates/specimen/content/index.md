---
title: Design specimen
description: Every page type, element, and component of a Docyard site, for developing a design.
hero:
  variant: featured
  badge:
    label: All hero variants
    to: /guide/elements/heroes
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

## Guide

The [guide](/guide) holds the pages that exercise the content.
[Elements](/guide/elements/components) puts every element and component on one page
and renders each layout of the landing hero.
[Authoring](/guide/authoring/quarto) shows the same elements written as Quarto, MDC, and a notebook.
[Templates](/guide/templates/about) covers the about, contact, and bibliography pages,
and [Papers](/guide/papers/structured-citation) the paper template.

## API

The [API reference](/api) lists the four generated references:
a Python job queue, a Rust geometry crate, a TypeScript set of components, and an OpenAPI widgets service.

## Blog

The [blog](/blog) lists posts with tags and authors.
The footer links to the [privacy](/legal/privacy) and [terms](/legal/terms) pages.
