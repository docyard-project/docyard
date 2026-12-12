# Changelog

Notes for the next release go under its `## X.Y.Z` heading at the top.
The release workflow refuses to publish a version without that heading
and uses its section as the GitHub release notes.

## 1.0.1

- The legal pages, such as the license page,
  no longer appear in the sidebar or the header menu.
  The footer links them.
- The workflow that `docyard init` writes uses releases of its GitHub Actions
  that run on Node.js 24,
  so GitHub no longer warns that they target Node.js 20.

## 1.0.0

The first release.

- `docyard` builds documentation sites from Markdown, Quarto, Markdoc, and Jupyter notebook pages,
  with API references extracted from Python, Rust, TypeScript, and OpenAPI sources.
- An API's source can be a local path, a git repository, or a release on PyPI, npm, or crates.io,
  and an API can have versions of its own.
- A site can keep past versions built from git tags,
  and builds as a static site or for a Node or Cloudflare server.
- The theme has eleven design presets,
  search with a built-in index, Pagefind, or Algolia DocSearch,
  and generated license and cookie pages.
- The command is published to npm, PyPI, and crates.io,
  and the flake has a Nix module that builds sites.
