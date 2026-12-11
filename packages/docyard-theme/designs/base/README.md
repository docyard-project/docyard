# Base

The shared foundation of all presets: layout defaults,
one line spacing and a bounded line length for running text,
letter-spaced capitals, plain block quotes and tables,
and the technical features shared by every site
(focus rings, reduced motion, forced colors, print, overflow containment,
anchor offsets).
It also gives the page chrome, navigation, and content blocks
one structure that presets reshape through `--dy-*` variables.
Every other preset declares `extends: base` and adds only its own look.

See [DESIGN.md](DESIGN.md) for the inherited rules
and [extra.css](extra.css) for the variables presets tune,
documented in the header of each section.
