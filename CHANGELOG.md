# Changelog

Notes for the next release go under its `## X.Y.Z` heading at the top.
The release workflow refuses to publish a version without that heading
and uses its section as the GitHub release notes.

## 1.0.8

- `docyard versions` reads the git tags of the project given by `--root`
  (or `DOCYARD_ROOT`, or the directory of the configuration file),
  not of the current directory's repository.
  `docyard extract python`, `rust`, `typescript`, and `openapi`
  likewise take their sources and output directory from `--root`.
- `unlisted: true` in a page's front matter replaces `site.unlisted`.
  The page gets a robots `noindex` tag and is left out of `sitemap.xml`.
  A `docyard.toml` that still sets `site.unlisted` fails to load
  with an error naming the front matter key.
  Previews built by `docyard design preview` are unlisted without a setting.
- `kill` (SIGTERM) or SIGHUP sent to `docyard` alone
  no longer leaves the program it runs behind,
  such as the server of `docyard preview` or `docyard dev`, which kept the port.
  Docyard passes the signal on to that program,
  kills it if it is still running after five seconds,
  and then ends by the signal (exit status 143 after `kill`).
  After Ctrl-C, Docyard waits for the program and ends with status 130.
  On Linux, the program also gets SIGTERM when Docyard is killed outright (SIGKILL).
  The `docyard` launcher of the npm packages
  passes these signals on to the Docyard binary in the same way.
- A `hybrid` or `ssr` site on the `node` target gives every page it serves a social image (`og:image`),
  including the pages its server renders on request,
  which had none.
  The server renders such a page's image on the first request for it
  and keeps up to 16 MiB of images in memory for later requests.
- `render.og_images = true` does the same on the `cloudflare-pages` and `cloudflare-workers` targets,
  where a `hybrid` or `ssr` site otherwise names no social image.
  Rendering an image takes more CPU time than the Workers Free plan allows a request,
  so it needs the Workers Paid plan.
  The server renders with the WebAssembly build of resvg,
  which the site now depends on (`@resvg/resvg-wasm`).
  `render.og_images` is rejected on the `node` target and in `static` mode,
  which render social images without it.
- The addresses of social images rendered on request are signed
  with the secret in `NUXT_OG_IMAGE_SECRET`,
  read from the environment `docyard build` runs in.
  Without it, each build makes up its own secret,
  and an address from an earlier build answers 403;
  `docyard build` warns when such a site is built without it.
  The secret does not belong in `docyard.toml`:
  `env.NUXT_OG_IMAGE_SECRET` there is rejected.
  The workflow `docyard init --ci` writes for such a Cloudflare site
  passes the repository secret `NUXT_OG_IMAGE_SECRET` to `docyard deploy`.
- The server of a `hybrid` site answers a request for a prerendered page from the page's file,
  as a static host does.
  On the `node` target it rendered every prerendered page but the home page again on each request.
  On `cloudflare-pages`, every prerendered page past roughly the first 95 files of the build
  reached the server,
  which without `content_runtime = "d1"` answered a content page with 404.
  The same holds for the pages an `ssr` site lists in `render.prerender`.
- `docyard.lock`, beside `docyard.toml`, records the Docyard version a site builds with.
  `docyard lock` writes it, `docyard update docyard` moves it,
  and `docyard init` creates it.
  Commit it: in CI (when `CI` is set) and with `--locked`,
  `build`, `dev`, `deploy`, and `check` fail without it,
  when it is out of date,
  when it names a source the project no longer uses,
  or when the running Docyard is another version.
  Outside CI they write a missing or out-of-date lock themselves.
  `CI=false` and `CI=0` turn locked mode off.
  `docyard site export` never writes the lock and fails without a current one.
  `docyard check` reports a problem with the lock together with the other problems it finds.
  Every site built in CI or with the Nix module needs one;
  run `docyard lock` once after upgrading.
  The Nix module refuses, when it evaluates, a project without `docyard.lock`,
  a lock that names another Docyard release than `docyard.package`,
  a lock that names no Docyard version,
  and a `docyard.package` without a version.
  The starters in `templates/` come with a lock.
  `--lock <path>` or `DOCYARD_LOCK` names a lock elsewhere.
- `site.design` may name a DESIGN.md in a Git repository
  (`git+https://…@<tag>#path/DESIGN.md`).
  `docyard.lock` pins its commit;
  `docyard update design` moves it.
  `--source design=<dir>` uses a working copy instead,
  and `docyard site export` reads it from the source cache or `--source` without network access.
  `docyard check` prints the commit of the design, or the directory `--source` gave,
  and the settings it supplies.
  `docyard deploy --no-build` checks the lock but reads no design,
  so a job that only publishes needs no access to the design's repository.
- Only the commands that use `--lock`, `--locked`, and `--source` take them;
  the others, such as `docyard preview` and `docyard extract python`, refuse them
  and name the commands that take them.
  `docyard init --lock <path>` writes the new project's lock there;
  `init` ignores `DOCYARD_LOCK`, which names the lock of another project.
  `docyard extract all` takes `--lock` but not `--locked`,
  since it never writes the lock or fails on it.
- The tree of a git source, or of a local source read at a tag,
  no longer depends on the machine's git settings:
  the user's and the system's attributes files (`core.attributesFile`, `~/.config/git/attributes`),
  the attributes of a git template (`init.templateDir`),
  and `core.autocrlf` and `core.eol`
  no longer drop files from it or change their contents or line endings.
  The repository's own `.gitattributes` still apply, with LF line endings,
  as does `.git/info/attributes` of the project's own repository for a local source.
- The source cache keeps the checksum of each PyPI, npm, and crates.io release with its files.
  A release cached by Docyard 1.0.7 or earlier has none,
  so its first use downloads it again,
  which needs network access once;
  without it the fetch fails and says so.
- Extraction through the Python and Rust packages reads `docyard.lock` beside `docyard.toml`
  and fails on a lock it cannot read or that a newer Docyard wrote,
  as the command line does.
- `docyard.lock` pins remote `[[api]]` sources:
  a Git source's commit, a registry release's version and checksum,
  and the versions a `versions` list selected.
  Builds extract exactly those; `docyard update api:<name>` moves one.
  An OpenAPI document at an `https://` address is read as it is at build time.
  `docyard extract all` and the Python and Rust packages extract at the same pins.
  Two remote `[[api]]` tables that would share an entry,
  such as two unnamed Rust tables of one crate,
  fail until one of them sets `name`.

## 1.0.7

- `docyard design preview --sample` shows a design on the sample:
  one page with every element and component,
  with a short guide and a small API reference around it,
  so the navigation and the API layout show too.
  It builds to about 20 MB, small enough to host one per design.
- `docyard design preview --url` builds a specimen for the address it is served at,
  such as `https://example.org/themes/chart/specimen/`,
  so it works below a path.
- `site.unlisted = true` puts a robots `noindex` tag on every page,
  for a copy of a site or a sample that is not the site itself.
  Both design specimens are unlisted.
- With `hero.variant: none`, the landing page shows its title in a page header,
  as a docs page does, instead of a visually hidden `h1`.

## 1.0.6

- With `hero.variant: none`, the landing page keeps its title as a visually hidden `h1`,
  so the page still has a main heading.
- A landing page whose body has no headings no longer keeps an empty column on the right
  for the "On this page" list, so its body is centered.

## 1.0.5

- A design's `layout.sites` lists the sites of one family, each with a `label` and a `to`.
  The site title in the header, without its mark, then becomes a field with a chevron
  that opens a menu of those sites and checks the one whose path is the site's base URL.
  A design styles the field through the `--dy-switcher-*` variables.
- A site without a logo shows its title alone.
  The theme no longer draws a book icon beside it;
  the icon remains the default favicon.
  A logo set with `site.logo` is shown before the title, in the header and the footer,
  where it had replaced the title.
  `site.logo.text = false` shows the logo alone, for a logo that already contains the name,
  and needs a logo image.
- `site.css` lists stylesheets of the project, loaded after the design's `extra.css`.
  A site can restyle a shared design with its own CSS, and with fonts and images in `site.assets`,
  without a design of its own.
  Inside a stylesheet, `url(../fonts/name.woff2)` reaches `fonts/name.woff2` in `site.assets`.
- `hero.variant: none` shows no hero on the landing page,
  so the page body, a component of the site for instance, opens the page.

## 1.0.4

- With `header.navigation: header`, the breadcrumb trail of a page in a section with a sidebar
  starts below the section, since the header names the section
  and the sidebar lists its children.
  On the section's own page the trail is that page alone.
- Breadcrumb entries that are code symbols (the modules, types, and members of an API reference)
  are set as inline code, and so is the title of an API reference page.

## 1.0.3

- `docyard design preview` shows a design on a specimen site
  with every page type, element, and component
  and an API reference for each language.
  It takes a `DESIGN.md`, a directory holding one, or a built-in preset,
  and needs no `docyard.toml`.
  Editing the `DESIGN.md`, the `extra.css` beside it,
  or a preset it extends restarts the server with the change,
  where the design had been read once at startup.
  `--check` builds the specimen instead and fails when a page is missing from the result,
  and `--output` keeps the built site.
  `--host` makes the dev server listen on another address, such as a tailnet address.
- A `DESIGN.md` with malformed frontmatter fails the build with an error naming the file.
  It used to print a warning and build with the default design.
- `site.design` accepts an absolute path.
- A design's `layout.network` adds a bar above the site header
  with a name (`mark` in the accent color, then `label`) that links to `url`,
  and a list of `links` to sibling sites.
  Every site that uses the design shows the same bar.
- With `header.navigation: header`, the sidebar lists the active top-level section
  under its title, and each group in the section heads its own part of the list,
  as a top-level group does when the sidebar lists the whole site.
  The second row of navigation under the header is gone.
- The sidebar sets the entries of an API reference (modules, types, and members) as inline code,
  as the prose does, and the heading of an API's group too.
- The title block of an OpenAPI page starts on the left edge of its content, not centered over it.
- The site name in the header no longer loses the bottom of letters such as g and y.
- The design specimen groups its pages under a guide, an API reference, and a blog,
  and its address list drops the `/index` suffix of a directory's index page.

## 1.0.2

- The landing hero aligns its text with the page content in every layout.
  The `centered` layout is replaced by `standard`, the new default,
  and `hero.variant: centered` fails the build with a message that names it.
  The `search` layout is no longer centered either.
- Alert blockquotes render as callouts in Markdown, Quarto, and notebook pages.
  The GitHub form (`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`, `[!CAUTION]`)
  and the Obsidian form, with a title after the marker
  and `-` or `+` to fold the callout, are both read.
  Obsidian types without a style of their own, such as `danger` or `info`,
  take the style of the nearest of the five and keep their name as the title.
- A site served under a path, such as `https://example.org/docs`,
  gets correct social image addresses,
  which named the path twice,
  and a blog feed whose links start with the site URL instead of `http://localhost`.
  The page's link to the feed includes the path too.
  An application of your own (`nuxt_project`) sets `NUXT_PUBLIC_SITE_URL`
  to the origin alone and `NUXT_APP_BASE_URL` to the path.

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
