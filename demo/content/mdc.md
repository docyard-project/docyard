---
title: MDC showcase
description: Raw Nuxt MDC component syntax, which the Quarto-style shortcuts compile to.
navigation:
  icon: i-lucide-component
---

[Nuxt MDC](https://content.nuxt.com/docs/files/markdown) is the component syntax
that every other authoring format in this demo renders through.
The [component showcase](/components) writes callouts in Quarto's fenced-div shorthand
(`::: {.callout-note}`).
This page calls the same `DocyardCallout` component directly,
along with a few globally registered Nuxt UI components.

## 1. Block components with a slot

`::component-name` on its own line opens a block.
Content up to the matching `::` becomes its default slot:

::docyard-callout{type="tip" title="MDC, not Quarto shorthand"}
Docyard's remark pipeline rewrites a `::: {.callout-tip}` fenced div into this:
a `DocyardCallout` component with `type` and `title` props and slot content.
::

## 2. Inline components

A single-colon prefix calls a component inline,
with square brackets for slot content: :u-badge[Beta]{color="warning"}.
A component that takes only props drops the brackets,
like a keyboard hint: :u-kbd{value="k"}.

## 3. YAML props block

A component with many or multi-line props can take a YAML block
instead of inline attributes:

::u-alert
---
icon: i-lucide-component
color: primary
title: Any global component works
description: MDC renders any component registered in the app, including Nuxt UI's.
---
::

## 4. Nested components

Components can nest.
The outer component's slot content is parsed for MDC syntax too:

::u-card
---
title: Nesting
---
A card containing a badge (:u-badge[nested]{color="neutral"}) and a citation
(@docyard2026), both resolved inside the card's slot.
::

## 5. What this compiles from

The [Quarto showcase](/quarto) and the [component showcase](/components)
produce MDC nodes like the ones above through Docyard's remark transforms
for callouts, citations, and tables.
This page writes that output by hand.
