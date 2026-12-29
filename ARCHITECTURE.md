# Architecture

| Concern                          | Where it lives                                 | Interface                          |
| -------------------------------- | ---------------------------------------------- | ---------------------------------- |
| Configuration                    | `packages/docyard/internal/config`             | `docyard.toml`                     |
| Locked dependencies and families | `packages/docyard/internal/{lock,deps,family}` | `docyard.lock`                     |
| API extraction and diffing       | `packages/docyard`                             | `<name>.docs.json`                 |
| Site generation and publishing   | `packages/docyard`                             | the application in `.docyard/site` |
| Rendering                        | `packages/docyard-theme`                       | a Nuxt layer                       |
| Nix                              | `nix/`                                         | wraps the command                  |

## The command

`docyard build` runs, in order:
resolving `docyard.lock`
(with a Git design or a family member's root at the commit it pins),
the `before_build` hook,
writing the application (template, theme, generated `app.config.ts`, components, assets),
API extraction into the application's `public/docyard/`,
past versions from git tags,
the Python package index,
installing dependencies from the lockfile (with Bun, or through npm when Bun is missing),
and `nuxt generate` or `nuxt build`.
The command copies the output to `site.output` only after a successful build.

`go generate ./internal/site` packs the theme
(exactly the files its `package.json` publishes),
`templates/site`, and the two design specimens into the binary.
The full specimen is `templates/specimen` (its configuration, home page, and API files)
plus the pages and images of `demo/` that `embedassets` lists.
The sample is `templates/sample`:
one page of every element, a short guide, and the API file of its own small package in `source/`,
plus the demo's image and bibliography.
They back `docyard design preview` and `docyard design preview --sample`,
and their API files must be extracted again when the schema version changes
(a test fails until then and names the command).
The module does not compile without that step.

Everything the application reads from the environment
comes from one function (`site.Env`),
so `dev`, `build`, and tools that use `site export` see the same values.

`site export` writes the application without network access,
so Nix can install the dependencies itself
and then run `build --no-install`.

Every extraction backend runs an external program,
always through `internal/proc`,
which stops each run after a deadline
(`DOCYARD_SUBPROCESS_TIMEOUT`, in seconds).
A step whose length depends on the size of the site or of a repository,
such as the site's build or the fetch of a Git source, has none.
`internal/tools` resolves those programs,
from a command-line flag, a `DOCYARD_<NAME>` environment variable, or `PATH`.
Rust extraction also needs `bash` and a nightly toolchain;
on Windows it needs Git Bash, MSYS2, or WSL.

## The theme

`packages/docyard-theme` is a Nuxt layer that every site application extends.

- `remark/` holds the Quarto transforms,
  plain functions with no Nuxt dependency:
  - `qmd.ts` turns `.qmd` into `.md`
    (the Nuxt Content database accepts only a fixed set of extensions)
    and strips Quarto front matter,
  - `cite.ts` turns `@key` and `[@a; @b]` into `DocyardCite` nodes,
  - `callout.ts` turns `::: {.callout-*}` blocks into `DocyardCallout` blocks,
  - `table.ts` and `equation.ts` turn labeled tables and display math into numbered floats,
  - `crossref.ts` and `crossref-floats.ts` find `@fig-`, `@tbl-`, and `@eq-` references
    and the floats they point to.
- `modules/qmd.ts` registers the `content:file:beforeParse` and `afterParse` hooks
  that run the text transforms.
- `app/utils/crossrefIndex.ts` numbers the floats of one document,
  and `app/composables/useCrossrefs.ts` runs it over all documents through `queryCollection`.
  Together they assign per-page, per-kind numbers,
  which both the floats and the references use,
  so links between documents resolve through them too.
- Components used from Markdown carry the `Docyard` prefix
  (`DocyardCite`, `DocyardCallout`, `DocyardCrossRef`).
  A single-word tag such as `cite` renders the native HTML element, not the component.

A family reaches the theme through four channels,
which the command writes and the theme reads.

- The generated `app.config.ts` carries `header.network` (the bar),
  `header.sites` (the menu),
  `docyard.family.sites` (the landing page's cards),
  and, on a member that is not a design preview,
  `docyard.family.sitesJson` (the address of the root's `sites.json`)
  and `docyard.family.refresh` (whether the bar's links and the menu came from the root).
- `DOCYARD_SITEMAP_INDEX`, set on a root,
  is a JSON list of the sitemaps that `nitro/sitemap.ts` writes into the root's `sitemap.xml`;
  the root's own pages are then in `sitemap_pages.xml`.
- `DOCYARD_FAMILY_LLMS`, set on a root,
  is a JSON list of `{label, url}` that `llms.txt` links under "Family sites".
- In the browser, `app/plugins/family-refresh.client.ts` fetches the root's `/sites.json`,
  which the root's command writes,
  and `app/utils/familySites.ts` reads it by the rules
  the command's validation applies to `[[family.sites]]` and `[family.bar]`.
  The two sides apply the same rules;
  the one gap is a host that Go's URL parser accepts and a browser's refuses,
  such as malformed punycode.
  A change to either side changes both.

The command copies the theme into the application without a `node_modules` of its own.
Module resolution walks up from the importing file,
so its npm dependencies come from the application's `node_modules`.
Its configuration therefore imports only theme-relative files and `@nuxt/kit`,
and `templates/site` declares the remark plugins it names
(`remark-math`, `rehype-katex`).

## Nix

`flake.nix` exposes the command as a package
and `nix/module.nix` as a flake-parts module.
The module only calls the command:
extraction, `site export`, an offline install from `templates/site/bun.nix`,
and `build --no-install`.
It takes either a project's `docyard.toml` or settings it writes out as that file,
and the command validates the configuration;
the module refuses only what a sandboxed build cannot honor.
It passes the project's committed `docyard.lock` to every command,
which runs locked in the sandbox,
and refuses a project without one
or with one that names another Docyard release than the package it builds with.
A family member's root and a Git design come from `builtins.fetchGit`
at the commit the lock pins,
or from a directory that `docyard.sources` gives in their place;
the module passes them to `site export` and `build` with `--source`.
Only `packages.docs` reads `docyard.sources`:
the `docs-dev`, `docs-check`, and `docs-deploy` apps run the command in the checkout,
with the locked sources or a `--source` on their command line.
An entry is fetched only when its `src` is the one `docyard.toml` names
and its `url` is the repository that `src` names;
otherwise the command reports it as out of date.

Inputs that only development needs are locked in `nix/dev`,
so projects using the module do not lock them.

## Packages

The command is published to npm (prebuilt binaries in `packages/docyard-js-*`,
started by `packages/docyard-npm`),
to PyPI (`packages/docyard-python`, which bundles the binary
and a `ctypes` binding to the shared library),
and to crates.io (`packages/docyard-rs`,
which compiles the Go sources and links them in).
All three share one version.

## Trust boundaries

The theme renders one kind of content as HTML without sanitizing:
saved `text/html` outputs of Jupyter notebooks (`DocyardNotebookOutput`),
which get the same trust as raw HTML in Markdown.
API item descriptions render through a reduced component tree, never as HTML.

This assumes that the people who own the site also wrote the documented notebooks,
as when a project documents itself.
That assumption fails for docs built from third-party code
or from pull requests by forks.
There, a docs build runs with the trust of its content
and needs the same gating as running that code.
