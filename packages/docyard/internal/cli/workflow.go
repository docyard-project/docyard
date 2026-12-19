package cli

import (
	"fmt"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

// workflowFor writes the GitHub Actions workflow that builds and publishes the
// project, with only the setup its configuration needs.
// The workflow installs the Docyard version docyard.lock names, so one written
// by any build, release or not, is the same, and the build uses the version the
// lock pins.
// A member's lock copies its root's version, so the install step's error for a
// lock without one names the fix a member has.
func workflowFor(c *config.Config, ci string) string {
	pagesHere := ci == "github-pages" && c.Deploy.Repository == ""

	var b strings.Builder
	b.WriteString(`# Written by ` + "`docyard init`" + `; edit freely.
name: Docs

on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: read
`)
	if pagesHere {
		b.WriteString(`  pages: write
  id-token: write
`)
	}
	b.WriteString(`
concurrency:
  group: docs
  cancel-in-progress: true

jobs:
  build:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@v7
`)
	if c.Versions != nil {
		b.WriteString(`        with:
          # Past versions are built from tags.
          fetch-depth: 0
`)
	}
	b.WriteString(`      - uses: oven-sh/setup-bun@v2
      - uses: actions/setup-node@v7
        with:
          node-version: 24
`)
	languages := map[string]bool{}
	for _, api := range c.APIs {
		languages[api.Language] = true
	}
	if languages["python"] {
		b.WriteString("      - run: pip install griffe\n")
	}
	if languages["typescript"] {
		b.WriteString("      - run: npm install --global typescript@5\n")
	}
	if languages["rust"] {
		b.WriteString("      - run: rustup toolchain install nightly --profile minimal\n")
	}
	for _, pkg := range c.Python.Packages {
		if pkg.Src != "" {
			b.WriteString("      - uses: astral-sh/setup-uv@v10.4.2\n")
			break
		}
	}
	fix := "run docyard update docyard with a release and commit it"
	if c.Family.IsMember() {
		fix = "run docyard update docyard in the root with a release, push it, run docyard update family, and commit the lock"
	}
	fmt.Fprintf(&b, `      - name: Install the Docyard version docyard.lock names
        run: |
          if [ ! -f docyard.lock ]; then
            echo "::error::docyard.lock is missing; run docyard lock and commit it"
            exit 1
          fi
          if ! jq empty docyard.lock >/dev/null 2>&1; then
            echo "::error::docyard.lock is not JSON; run docyard lock and commit it"
            exit 1
          fi
          version="$(jq -r '.docyard // empty' docyard.lock)"
          if [ -z "$version" ]; then
            echo "::error::docyard.lock names no Docyard version; %s"
            exit 1
          fi
          bun add --global "docyard@$version"
`, fix)
	b.WriteString(`      # Private sources (the family root, a Git design, Git API sources) need
      # the secret DOCYARD_GIT_TOKEN: a fine-grained token with read access to
      # the contents of those repositories. Public sites need nothing.
      # Only this step sees the secret, so other actions and install scripts
      # do not; it does nothing when the secret is not set.
      - name: Give Git read access to private sources
        env:
          DOCYARD_GIT_TOKEN: ${{ secrets.DOCYARD_GIT_TOKEN }}
        run: |
          if [ -n "$DOCYARD_GIT_TOKEN" ]; then
            git config --global url."https://x-access-token:${DOCYARD_GIT_TOKEN}@github.com/".insteadOf "https://github.com/"
          fi
`)

	switch {
	case pagesHere:
		fmt.Fprintf(&b, `      - run: docyard build
      - uses: actions/upload-pages-artifact@v5
        with:
          path: %s

  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment:
      name: github-pages
      url: ${{ steps.deployment.outputs.page_url }}
    steps:
      - id: deployment
        uses: actions/deploy-pages@v5
`, c.Site.Output)
	case ci == "github-pages":
		b.WriteString(`      # A deploy key with write access to the repository being published to.
      - name: Set up the deploy key
        env:
          PAGES_DEPLOY_KEY: ${{ secrets.PAGES_DEPLOY_KEY }}
        run: |
          install -m 700 -d "$HOME/.ssh"
          printf '%s\n' "$PAGES_DEPLOY_KEY" > "$HOME/.ssh/pages"
          chmod 600 "$HOME/.ssh/pages"
      - run: docyard deploy
        env:
          GIT_SSH_COMMAND: ssh -i ~/.ssh/pages -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new
`)
	default:
		b.WriteString(`      - run: docyard deploy
        env:
          CLOUDFLARE_API_TOKEN: ${{ secrets.CLOUDFLARE_API_TOKEN }}
          CLOUDFLARE_ACCOUNT_ID: ${{ secrets.CLOUDFLARE_ACCOUNT_ID }}
`)
		if c.RendersSocialImagesOnRequest() {
			// Signs the addresses of social images alike in every build; an
			// unset repository secret reads as empty, which counts as unset.
			b.WriteString("          NUXT_OG_IMAGE_SECRET: ${{ secrets.NUXT_OG_IMAGE_SECRET }}\n")
		}
	}
	return b.String()
}
