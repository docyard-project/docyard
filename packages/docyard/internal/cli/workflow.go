package cli

import (
	"fmt"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// workflowFor writes the GitHub Actions workflow that builds and publishes the
// project, with only the setup its configuration needs.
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
	install := "docyard"
	if version.Version != "dev" {
		install += "@" + version.Version
	}
	fmt.Fprintf(&b, "      - run: bun add --global %s\n", install)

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
