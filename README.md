# Docyard

Docyard builds documentation websites.
The `docyard` command makes a site from Markdown and Quarto files
and from API references it extracts from Python, Rust, TypeScript, and OpenAPI sources.
One file, `docyard.toml`, describes the project.

- The command contains the theme and the site application,
  so a repository holds only its content and `docyard.toml`.
- `.qmd` and `.md` pages support citations, callouts,
  numbered cross-references, and KaTeX math.
  Quarto itself is not needed.
- API references become browsable pages,
  and `docyard diff` compares them between releases.
- Sites deploy to GitHub Pages, Cloudflare, any static host, or a Node server.
- Every site also gets an `llms.txt` file, a Markdown version of every page, and the API references as JSON.

## Getting started

```bash
bun add --global docyard   # or: pip install docyard, cargo install docyard
docyard init
docyard dev
```

Building a site needs Node 24 or newer, with npm or [Bun](https://bun.sh).
Nix users can use the [flake module](https://docyard-project.github.io/docs/nix).

The documentation is at [docyard-project.github.io](https://docyard-project.github.io),
and its source is in [a separate repository](https://github.com/docyard-project/docyard-project.github.io).

## Repository

- `packages/docyard` is the command, written in Go.
- `packages/docyard-theme` is the Nuxt layer every site uses.
- `templates/site` is the site application the command writes.
- `packages/docyard-js`, `packages/docyard-python`, and `packages/docyard-rs`
  are the JavaScript, Python, and Rust packages.
- `templates/{python,node,rust,combined}` are example projects.
- `demo` is a test site with its own Nuxt application.
  It uses every authoring feature,
  and its Python, Rust, TypeScript, and OpenAPI fixtures are the extractors' test inputs.
- `nix/` is the flake-parts module that builds sites with the command.

[ARCHITECTURE.md](ARCHITECTURE.md) explains how the parts fit together,
and [CONTRIBUTING.md](CONTRIBUTING.md) explains how to work on them.

## License

Docyard is licensed under the [Apache License, Version 2.0](LICENSE).
The copyright notice is in [NOTICE](NOTICE).
