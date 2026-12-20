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
`)
	b.WriteString(setupSteps(c, true))
	b.WriteString(installStep(c, "Install the Docyard version docyard.lock names", ""))
	b.WriteString(credentialStep)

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
		if signsSocialImages(c, ci) {
			b.WriteString(socialImageSecret)
		}
	}
	return b.String()
}

// updateWorkflowFor writes the GitHub Actions workflow that runs docyard
// update every week and opens a pull request when docyard.lock moved.
// A root or a site without a family runs the latest Docyard release, so the
// update also moves the Docyard version; a member runs the version its lock
// names, and update moves the root's commit and the version together.
// The workflow builds the site itself, since a pull request opened with
// GITHUB_TOKEN starts no other workflow, and writes the result into the pull
// request.
func updateWorkflowFor(c *config.Config, ci string) string {
	const moved = "steps.lock.outputs.moved == 'true'"
	var b strings.Builder
	b.WriteString(`# Written by ` + "`docyard init --update-schedule`" + `; edit freely.
#
# Every Monday, runs docyard update, builds the site with the moved
# docyard.lock, and opens a pull request with it from the branch
# docyard-update.
# The workflow replaces the branch docyard-update on every run; do not commit to it.
# It needs the repository setting
# "Allow GitHub Actions to create and approve pull requests"
# (Settings, Actions, General, Workflow permissions).
# A pull request opened with GITHUB_TOKEN starts no other workflow, so this
# workflow builds the site itself and writes the result into the pull
# request.
name: Docyard update

on:
  schedule:
    - cron: "17 5 * * 1"
  workflow_dispatch:

permissions:
  contents: write
  pull-requests: write

jobs:
  update:
    # A run from another branch would put that branch's commits into the pull
    # request. A scheduled run is on the default branch.
    if: github.event_name == 'schedule' || github.ref_name == github.event.repository.default_branch
    runs-on: ubuntu-latest
    timeout-minutes: 30
    # A manual run waits for a scheduled one, so they do not both push the
    # branch docyard-update.
    concurrency:
      group: docyard-update
      cancel-in-progress: false
    steps:
`)
	b.WriteString(setupSteps(c, false))
	if c.Family.IsMember() {
		// The root's commit carries the Docyard version.
		b.WriteString(installStep(c, "Install the Docyard version docyard.lock names", ""))
	} else {
		b.WriteString(`      # The update moves docyard.lock to the latest Docyard release too.
      - name: Install the latest Docyard release
        run: bun add --global docyard@latest
`)
	}
	b.WriteString(credentialStep)
	b.WriteString(`      - run: docyard update
      - name: Check whether docyard.lock moved
        id: lock
        run: |
          if git diff --quiet docyard.lock; then
            echo "docyard update moved nothing."
            echo "moved=false" >> "$GITHUB_OUTPUT"
          else
            git diff docyard.lock
            echo "moved=true" >> "$GITHUB_OUTPUT"
          fi
`)
	b.WriteString(installStep(c, "Install the Docyard version the moved docyard.lock names", moved))
	fmt.Fprintf(&b, `      # A failed build still opens the pull request, with the end of its log.
      - name: Build the site
        id: build
        if: %[1]s
        continue-on-error: true
        shell: bash
`, moved)
	if signsSocialImages(c, ci) {
		b.WriteString("        env:\n" + socialImageSecret)
	}
	fmt.Fprintf(&b, `        run: |
          set -o pipefail
          docyard build 2>&1 | tee "$RUNNER_TEMP/build.log"
      # The push sends its own credential, which the read token's rewrite of
      # the address would replace.
      - name: Take the read token from Git
        if: %[1]s
        env:
          DOCYARD_GIT_TOKEN: ${{ secrets.DOCYARD_GIT_TOKEN }}
        run: |
          if [ -n "$DOCYARD_GIT_TOKEN" ]; then
            git config --global --remove-section url."https://x-access-token:${DOCYARD_GIT_TOKEN}@github.com/"
          fi
      # The checkout keeps no credential, and no step that installs, updates,
      # or builds has the token in its environment; this step and the next
      # one do. The job's permission to write still applies to every step,
      # and the setup actions take the token as a default input.
      - name: Commit docyard.lock to the branch docyard-update
        if: %[1]s
        env:
          GITHUB_TOKEN: ${{ github.token }}
        run: |
          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
          git checkout -B docyard-update
          git add docyard.lock
          git commit -m "Update docyard.lock"
          auth="$(printf 'x-access-token:%%s' "$GITHUB_TOKEN" | base64 -w0)"
          git -c "http.$GITHUB_SERVER_URL/.extraheader=AUTHORIZATION: basic $auth" push --force origin HEAD:refs/heads/docyard-update
      - name: Open or update the pull request
        if: %[1]s
        env:
          GH_TOKEN: ${{ github.token }}
          BUILD: ${{ steps.build.outcome }}
          RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
        run: |
          body="$RUNNER_TEMP/body.md"
          if [ "$BUILD" = success ]; then
            echo "docyard update moved docyard.lock, and the build passed." > "$body"
          else
            touch "$RUNNER_TEMP/build.log"
            # Without bytes that are not UTF-8, which the scrub and the cut
            # could not match (iconv drops them, and fails when it does);
            # without credentials in addresses, in case a tool printed one;
            # without color codes, which a pull request shows as text; and with
            # each line cut to 1000 characters (not bytes, in a UTF-8 locale),
            # so the body stays below GitHub's limit of 65536. The cut comes
            # last, so it cannot leave part of a credential that the scrub
            # would no longer match. Without iconv the scrub could miss a
            # credential, so a runner without it fails here.
            command -v iconv > /dev/null || { echo "::error::iconv is not on the runner, so the build log cannot be cleaned for the pull request; install iconv"; exit 1; }
            tail -n 50 "$RUNNER_TEMP/build.log" | { iconv -c -f UTF-8 -t UTF-8 2>/dev/null || true; } | LC_ALL=C.UTF-8 sed -e 's/x-access-token:[^@[:space:]]*/x-access-token:***/g' -e 's#https://[^/@[:space:]]*@#https://***@#g' -e 's/\x1b\[[0-9;]*[A-Za-z]//g' -e 's/^\(.\{1000\}\).*/\1/' > "$RUNNER_TEMP/tail.log"
            # A fence longer than any run of backticks in the log.
            tick="$(printf '\140')"
            fence="$tick$tick$tick"
            while grep -qF -- "$fence" "$RUNNER_TEMP/tail.log"; do
              fence="$fence$tick"
            done
            {
              echo "docyard update moved docyard.lock, and the build failed. The last 50 lines of its log:"
              echo
              echo "$fence"
              awk 1 "$RUNNER_TEMP/tail.log"
              echo "$fence"
            } > "$body"
          fi
          printf '\nThe workflow run: %%s\n' "$RUN_URL" >> "$body"
          number="$(gh pr list --head docyard-update --state open --json number --jq '.[0].number // empty')"
          if [ -n "$number" ]; then
            gh pr edit "$number" --body-file "$body"
          else
            gh pr create --base "$GITHUB_REF_NAME" --head docyard-update --title "Update docyard.lock" --body-file "$body"
          fi
      - name: Fail when the build failed
        if: %[1]s && steps.build.outcome != 'success'
        run: |
          echo "::error::docyard build failed with the moved docyard.lock; the pull request shows the end of its log"
          exit 1
`, moved)
	return b.String()
}

// setupSteps check out the repository and set up the tools the
// configuration's API sources and Python packages need.
// Without keepCredential, the checkout leaves no credential in .git/config.
func setupSteps(c *config.Config, keepCredential bool) string {
	var b strings.Builder
	b.WriteString("      - uses: actions/checkout@v7\n")
	if c.Versions != nil || !keepCredential {
		b.WriteString("        with:\n")
	}
	if c.Versions != nil {
		b.WriteString(`          # Past versions are built from tags.
          fetch-depth: 0
`)
	}
	if !keepCredential {
		b.WriteString("          persist-credentials: false\n")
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
	return b.String()
}

// installStep installs the Docyard version docyard.lock names, in a step
// with the given name that runs when cond holds (always when it is empty).
func installStep(c *config.Config, name, cond string) string {
	fix := "run docyard update docyard with a release and commit it"
	if c.Family.IsMember() {
		fix = "run docyard update docyard in the root with a release, push it, run docyard update family, and commit the lock"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "      - name: %s\n", name)
	if cond != "" {
		fmt.Fprintf(&b, "        if: %s\n", cond)
	}
	fmt.Fprintf(&b, `        run: |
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
	return b.String()
}

// credentialStep gives Git the read token, when the repository has one.
const credentialStep = `      # Private sources (the family root, a Git design, Git API sources) need
      # the secret DOCYARD_GIT_TOKEN: a fine-grained token with read access to
      # the contents of those repositories. Public sites need nothing.
      # It does nothing when the secret is not set.
      # Only this step, and a later step that removes the setting where there is
      # one, have the secret in their environment. This step writes it into
      # Git's global configuration, where every later step can read it until a
      # step removes it or the job ends and its runner is discarded.
      - name: Give Git read access to private sources
        env:
          DOCYARD_GIT_TOKEN: ${{ secrets.DOCYARD_GIT_TOKEN }}
        run: |
          if [ -n "$DOCYARD_GIT_TOKEN" ]; then
            git config --global url."https://x-access-token:${DOCYARD_GIT_TOKEN}@github.com/".insteadOf "https://github.com/"
          fi
`

// signsSocialImages reports whether the build of a site deployed with ci needs
// the secret that signs the addresses of its social images: a Cloudflare site
// that renders them on request.
func signsSocialImages(c *config.Config, ci string) bool {
	return ci != "github-pages" && c.RendersSocialImagesOnRequest()
}

// socialImageSecret signs the addresses of social images alike in every
// build; an unset repository secret reads as empty, which counts as unset.
const socialImageSecret = "          NUXT_OG_IMAGE_SECRET: ${{ secrets.NUXT_OG_IMAGE_SECRET }}\n"
