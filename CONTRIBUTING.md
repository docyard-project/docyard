# Contributing

## Setup

The repository is a Nix flake.
`nix develop` provides Node 24, Bun, Go, Python with griffe, and rustup;
outside it these tools are not on `PATH`.
Install the JavaScript dependencies with `bun install` at the repository root.

The repository uses Bun, not npm, Yarn, or pnpm.
Bun skips the install scripts of a package
unless `package.json` lists it under `trustedDependencies`.

The Go command embeds the theme and the site template.
`nix develop` generates them once;
after changing either, run `go generate ./internal/site` in `packages/docyard`.

[README.md](README.md) lists what each directory holds,
and [ARCHITECTURE.md](ARCHITECTURE.md) explains how the parts fit together.

## Checks

Run the same checks as CI before opening a pull request:

```bash
bun run --filter '*' typecheck && bun run --filter '*' lint && bun run --filter '*' test
(cd packages/docyard && go generate ./internal/site && go test ./... && go vet ./...)
nix build .#checks.x86_64-linux.{treefmt,site-example,site-api,site-settings,site-refusals,lock-fetch-args,lock-stale,site-member,site-git-design}
```

After a release bump, `node scripts/version.mjs set` also rewrites the fixture locks in `nix/`,
all but `nix/fixture-locks/other-version`, which names another release on purpose.

Run a single theme test with `bun run --filter @docyard/theme test -- -t '<name>'`.

The demo site in `demo` is also the integration test;
[demo/README.md](demo/README.md) explains how to run it.
To build it, test every render mode, and build a family root with a member
with the command from your checkout:

```bash
go build -C packages/docyard -o /tmp/docyard ./cmd/docyard
(cd demo && bun install && /tmp/docyard build)
SKIP_BUILD=1 node demo/test/e2e/file-list.mjs
DOCYARD_BIN=/tmp/docyard node packages/docyard/test/e2e/render-modes.mjs
DOCYARD_BIN=/tmp/docyard node packages/docyard/test/e2e/family.mjs
```

The family script also loads a member's page in a headless browser
(`CHROME_BIN`, default `chromium`);
without one it prints `family: browser check skipped`, and with `CI` set it fails.
`node --test packages/docyard/test/e2e/family.test.mjs` tests its helpers without a build.

After an intended change to the built files,
`UPDATE_GOLDEN=1` rewrites the demo's file list.
The documentation lives in the
[docyard-project.github.io](https://github.com/docyard-project/docyard-project.github.io) repository.

## Constraints

- Inside a site, the theme has no `node_modules` of its own.
  Never add a bare npm import to `packages/docyard-theme/nuxt.config.ts`
  or `packages/docyard-theme/modules/*`.
  Register remark and rehype plugins by name
  and add them to `templates/site/package.json`.
- Vue components used from Markdown carry the `Docyard` prefix (`DocyardCite`),
  because a bare tag such as `cite` renders the native HTML element.
- The command writes `templates/site` unchanged into every project.
  Keep it free of content specific to Docyard or to development,
  and regenerate `templates/site/bun.nix` after changing its lockfile.

## Conventions

- Commit messages use the conventional-commit prefixes (`feat:`, `fix:`, `docs:`).
- The pre-commit hook formats files with treefmt.
  If it rejects a commit with "files were modified",
  stage the files again and commit again.
- Theme logic that can be a plain function, such as a remark transform,
  goes in `packages/docyard-theme/remark/` with vitest tests.
- A contribution you submit is licensed under the Apache License, Version 2.0,
  as its section 5 provides.
  The packages carry copies of `LICENSE` and `NOTICE`;
  change every copy together.
- A change that users notice gets a line in `CHANGELOG.md`
  under the heading of the next release.
