---
title: Hero variants
description: Every layout of the landing hero.
navigation:
  icon: i-lucide-layout-template
---

The landing hero reads the `hero.*` frontmatter of the site's `index.md`.
It can also be embedded on any page as the `::docyard-hero` MDC component,
as this page does.
`hero.variant` selects the layout.
The other fields (`eyebrow`, `badge`, `lead`, `specs`, `links`, `image`, and `terminal`)
are optional.

## Standard

The default layout is a single content column,
aligned with the text of the page.
Docyard's own documentation site uses it.

::docyard-hero
---
variant: standard
eyebrow: acme-lib
title: acme-lib
badge:
  label: v2.0 adds streaming
  to: /heroes
lead: A dependency-free data-validation library with built-in TypeScript types.
specs:
  - MIT license
  - Zero dependencies
links:
  - label: Get started
    to: /heroes
    trailingIcon: i-lucide-arrow-right
  - label: GitHub
    to: /heroes
    icon: i-simple-icons-github
    color: neutral
    variant: outline
---
::

## Featured

Left-aligned copy with a figure column on the right.
The figure is an image (`hero.image`, with an optional dark-mode source)
or a terminal card (`hero.terminal`) for install commands.
This demo's home page uses it.

::docyard-hero
---
variant: featured
eyebrow: acme-lib
title: Validate anything
lead: Schema-first validation that runs the same in Node, Bun, and the browser.
links:
  - label: Quickstart
    to: /heroes
    trailingIcon: i-lucide-arrow-right
terminal: |
  # install
  bun add acme-lib
  # validate your first schema
  bunx acme validate schema.json
---
::

## Minimal

A compact header for reference manuals, internal tools, and changelogs,
where readers want the content right away.

::docyard-hero
---
variant: minimal
eyebrow: acme-lib
title: acme-lib reference
lead: API reference for acme-lib 2.x. Generated from source on every release.
links:
  - label: Browse the API
    to: /heroes
    trailingIcon: i-lucide-arrow-right
---
::

## Search

Copy with a large search field below it, as on a support site.
The field uses the configured search backend
(`content`, `pagefind`, or `algolia`),
so ⌘K and the hero field open the same dialog.

::docyard-hero
---
variant: search
eyebrow: acme-lib
title: How can we help?
lead: Search guides, API reference, and troubleshooting notes.
links:
  - label: Browse guides
    to: /heroes
    color: neutral
    variant: outline
  - label: Contact support
    to: /heroes
    color: neutral
    variant: outline
---
::
