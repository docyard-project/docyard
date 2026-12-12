# Demo site

The demo uses every authoring feature of the theme:
Quarto syntax, callouts, citations, cross-references, Markdoc, MDC,
Jupyter notebooks, API references for Python, Rust, TypeScript, and OpenAPI,
and the design presets.
It is its own Nuxt application (`nuxt_project = "."`),
and its API fixtures are test inputs of the extractors.

## Development

The site uses `@docyard/theme` and `@docyard/core` from `../packages`
through relative `file:` paths.
From the repository root, inside `nix develop`:

```bash
bun install && bun run --filter @docyard/core build
cd demo
bun install
DOCYARD_SKIP=1 bun run dev
```

`DOCYARD_SKIP=1` skips API extraction on start,
so the site serves whatever is already in `public/docyard/`.

## Published copy

Every push to `main` publishes the demo
at <https://docyard-project.github.io/docyard/>
through the workflow in `.github/workflows/demo.yml`.
It builds with `NUXT_APP_BASE_URL=/docyard/`
and `DEMO_UNLISTED=1`.
That variable keeps the copy out of search results:
every page carries a `noindex` robots tag,
the output gets a `robots.txt` that disallows crawling,
and `llms.txt` and `llms-full.txt` are not generated.
Builds without it, such as the tested one, are unchanged.
Crawlers read `robots.txt` only at the root of the host,
so the documentation site's own `robots.txt` excludes `/docyard/`.

## Pages

- `/components` shows every content element and component on one page,
  to compare the design presets.
- `/quarto`, `/mdc`, `/markdoc`, and `/notebook` show each authoring format.
- `/api/docyard_demo_py` and `/api/docyard_demo_rs` are API references
  extracted from `fixtures/python` and `fixtures/rust`;
  `/api/docyard-demo-ts` and `/api/widgets` cover TypeScript and OpenAPI.
- `/theme` adjusts the colors, fonts, and layout of the current preset
  and shows the `DESIGN.md` that reproduces them.

## API fixtures

The fixtures are small libraries that use every documentation feature of their language:
a job queue in Python, a 2D geometry crate in Rust,
a widget library in TypeScript, and a widget REST API in OpenAPI.
`docyard.toml` lists them.

| Fixture    | Location                                | Entry point                                                                                   |
| ---------- | --------------------------------------- | --------------------------------------------------------------------------------------------- |
| Python     | `fixtures/python/docyard_demo_py`       | the package, with Google, NumPy, and reStructuredText docstring styles in different modules   |
| Rust       | `fixtures/rust`                         | the crate, with a module tree three levels deep (`index`, `index::grid`, `index::grid::cell`) |
| TypeScript | `fixtures/typescript`                   | `index.ts`, which re-exports the symbols of the other files in the directory                  |
| OpenAPI    | `fixtures/openapi/widgets.openapi.yaml` | one OpenAPI 3.0 document                                                                      |

Extraction writes to `public/docyard/`, which is not tracked.
CI extracts all four APIs before it builds the site.
After changing a fixture, extract them again
with the command built from this checkout:

```bash
(cd ../packages/docyard && go generate ./internal/site && go build -o /tmp/docyard ./cmd/docyard)
/tmp/docyard extract all --out public/docyard
```

## Design presets

The theme has eleven presets:
`almanac`, `beacon`, `buoy`, `chart`, `drydock`,
`horizon`, `logbook`, `pontoon`, `semaphore`, `sextant`, and `skiff`.
Add `?preset=<name>` to any page to render it in that preset.
A server renders the preset, so a URL always shows the same look.
On a static host such as GitHub Pages,
the page arrives in the default preset's markup
and switches to the chosen preset once it has loaded.
Without the parameter, pages use `pontoon`,
the preset Docyard uses for a site without a design of its own.

Add `?navigation=sidebar`, `?navigation=tabs`, or `?navigation=header`
to change how the site navigates in any preset.
`sidebar` shows the whole site in the left sidebar and no header menu,
`tabs` makes the sections tabs in the header with that tab's pages in the sidebar,
and `header` lists the top-level sections in the header.
Without the parameter, the preset chooses.
The **Sidebar**, **Tabs**, or **Header** button next to the preset button switches it.
Links inside the site keep both parameters.

The **Preset** button in the header opens a picker
with a preview card for every preset.
The cards are screenshots of the page at `/preset-card`
in light and dark mode,
stored in `public/preset-previews/` and committed with the site.
After changing a preset or the card,
take them again with the dev server running:

```bash
nix develop -c node scripts/capture-preset-previews.mjs          # all presets
nix develop -c node scripts/capture-preset-previews.mjs chart    # one preset
nix develop -c node scripts/capture-preset-previews.mjs --check  # list the outdated ones
```

The presets are read from `../packages/docyard-theme/designs/`,
on top of the shared `base` preset,
in the same order the theme uses for a real site.
