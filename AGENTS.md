# Agent instructions

Docyard builds documentation websites.
The Go command in `packages/docyard` extracts API references
and writes and builds a Nuxt site that uses the theme in `packages/docyard-theme`.
Read [CONTRIBUTING.md](CONTRIBUTING.md) for setup, checks, and constraints,
and [ARCHITECTURE.md](ARCHITECTURE.md) before changing how the parts connect.

## Environment

- Run commands inside `nix develop`;
  outside it Node, Bun, Go, and Python are not on `PATH`.
- Use Bun for the repository's own dependencies, never npm, Yarn, or pnpm.
- After changing the theme or `templates/site`,
  run `go generate ./internal/site` in `packages/docyard` before Go tests or builds.

## Rules

- Add no backwards compatibility.
  When a setting, format, or API changes, replace it outright
  and reject the old form with an error that names the replacement.
  No aliases, fallbacks, or migrations.
- The locations of external programs (Python, Node, Bun, npm, cargo, git, uv)
  differ per machine, so they come from command-line flags
  or `DOCYARD_<NAME>` environment variables, never from `docyard.toml`.
  Run every external program through `internal/tools` and `internal/proc`.
- `docyard.toml` describes the project;
  the command validates it and rejects unknown or conflicting keys.
- A fix comes with a test that fails without it.
- The fixtures in `demo/fixtures` are test inputs of the extractors.
  Keep each one using the documentation features of its language.
- A change that users notice gets a line in `CHANGELOG.md`
  under the heading of the next release.

## Writing

Documentation, comments, and commit messages use American spelling
and plain, specific language without marketing terms.
Markdown files put each clause on its own line (semantic line breaks)
and use no em or en dashes in prose.
