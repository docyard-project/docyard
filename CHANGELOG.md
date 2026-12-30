# Changelog

Notes for the next release go under its `## X.Y.Z` heading at the top.
The release workflow refuses to publish a version without that heading
and uses its section as the GitHub release notes.

## 1.1.11

- reST tables in Python docstrings, simple and grid tables, render as tables.
  They showed as run-together text. A grid table with merged cells keeps its layout as preformatted text.
- Tables in API descriptions no longer break names in the middle of a word.
- A Python docstring that opens with an underlined title uses the title as its summary,
  also when the underline is shorter than the title but at least four characters long.
  The underline showed as text after it, for example on module pages and in lists of modules.

## 1.1.10

- Bold and italic text of more than one word in a Python docstring renders as such.
  Its opening asterisks showed as text, as did those of a bold label that ends in a colon.
- Ctrl-C or a termination signal that arrives as an external program ends always ends Docyard by that signal.
  Now and then it exited with the program's error instead.
- Builds no longer warn about CSS variables that the social card could not resolve.
- A hand-written `api` folder, which the API reference shares, is titled "API" in the navigation, not "Api".
- A link written with a leading dot, such as ``:class:`.Queue` ``, shows the name without the dot, as Sphinx does.

## 1.1.9

- The Python reference keeps the parameters a class docstring documents when the class does not spell them out:
  those of a constructor inherited from a class of the package,
  the fields of a pydantic model,
  and arguments that `**kwargs` passes on to a parent's constructor.
  They were dropped with a warning.

## 1.1.8

- The Python reference shows the constructor of a class that defines `__new__` and no `__init__`,
  such as a subclass of `str` or `tuple`.
  Its parameters were missing, and the documentation of them in the class docstring was dropped.

## 1.1.7

- A build waits for the icons of each page.
  On a busy machine or a large site, a page could be written without some of them,
  and the reader's browser then fetched those from `api.iconify.design`.

## 1.1.6

- A site published below a path, such as a GitHub project site,
  no longer renders each of its pages twice, which about halves the time a large site takes.
  The build rendered every page
  once from its list of pages, and once more for the links to them,
  which carry the path.
- In the sidebar of an API whose modules head sections of their own,
  only the current module is listed open;
  the others are groups that open on a click.
  Every page of the API used to carry the entries of every module,
  which made up most of a page's size and of the time to render it in an API with dozens of modules.
- Code blocks marked with the short name of a language, such as `sh`, `py`, `js`, or `yml`,
  are always colored.
  They were plain text when no page read before them used the long name,
  so the same site could come out differently from one build to the next.
- The Rust reference reads format version 62 of the rustdoc JSON, which nightlies write since December 30, 2026,
  as well as version 61.
- A crate with a foreign type (`type` in an `extern` block) no longer fails to be read.

## 1.1.5

- The `sitemap.xml` of a family root is the family's sitemap index,
  so the address that crawlers and people try first leads to every site of the family.
  It used to list the root's own pages only, which are now in `sitemap_pages.xml`,
  and the index was in `sitemap_index.xml`, which is gone.
  The generated `robots.txt` names `sitemap.xml`.
  A root that ships its own `robots.txt` has to name it too; the build warns when it does not.
  Submit `sitemap.xml` again where `sitemap_index.xml` was submitted, such as in a search console.
- A family root with a sitemap refuses a `sitemap.xml` or `sitemap_pages.xml` in `site.assets`.
  One without a sitemap may ship its own.
- `render.route_rules` refuses `prerender = false` for a family root's `sites.json`,
  as it does for the other files the build writes.

## 1.1.4

- "Previous" and "Next" at the bottom of a page, and "Get started" on the home page,
  skip the legal pages, which only the footer links.
  On a site whose pages carry no numbers,
  the generated license page showed up between them.
- A blog or papers listing without entries carries a `noindex` tag
  and is left out of the sitemap.
  Every site listed both, also one without a blog or papers.
- Under the Pontoon preset, a code block without a highlighted language, such as `text`,
  no longer starts at the edge of its frame.

## 1.1.3

- `docyard design preview` shows a standalone site unless it runs inside a family.
  It used to add the bar and site menu of an invented sample family,
  which made a preset's sample look as if every site had them.
  With `--check` it also fails when the home page has a family bar or a site menu
  that no family asks for.

## 1.1.2

- A link to a file of the site, such as `/references.bib`, opens the file.
  A click on one showed "Page not found" until the page was reloaded.
- On a site below a path, a link that opens in a new tab keeps the site's path.
  A link marked `external` still keeps its address as written,
  for another site on the same host.

## 1.1.1

- "More" in the header, and a section with a dropdown,
  show the design's mark for the current page.
  Under a design with a colored header they could turn white on white.
- The links at the end of the header, such as the repository's,
  take the color and frame of the buttons beside them,
  and the icon links in the footer take the color of its text links.
- The line under the site header no longer also crosses the cards of API pages,
  or runs under page titles and landing sections.
- Inline code longer than the line breaks inside its frame
  and no longer runs off a phone's screen.
- Tables on a landing page have no vertical lines, like tables on other pages.

## 1.1.0

- A site with `site.url` publishes `sitemap.xml` at its base path,
  listing every page of the current site version, API pages and blog posts included,
  but no page of a past version from `[versions]`
  and no page with `unlisted: true` in its front matter,
  the home page included, in every render mode.
  The blog and papers listings are listed
  even when a content page at their address is unlisted,
  since the listing, without a `noindex` tag, is the page served there.
  A `static` site lists the pages it prerenders;
  a `hybrid` or `ssr` site lists every content page and every API page,
  including those its server renders on request.
  An `ssr` site, and a `hybrid` site on `cloudflare-pages` or `cloudflare-workers`
  with `content_runtime = "d1"`,
  builds its sitemap on request and keeps it for ten minutes;
  every other site prerenders it.
  `site.sitemap = false` turns it off.
  Without `site.url`, `docyard build` warns and writes none,
  and a build of `docyard design preview` has none.
- A site at the root of its host also gets a `robots.txt` that names the sitemap,
  unless `site.assets` holds a `robots.txt` of its own.
- The theme depends on `@nuxtjs/sitemap` 8.6,
  and on `nuxt-og-image` ~6.8.0 instead of ^6.6.0.
  An application of its own (`site.nuxt_project`) that lists `nuxt-og-image` itself
  should list the same range.
- Every page is also published as GitHub-flavored Markdown at its address plus `.md`,
  with callouts as GitHub alerts, math as `$…$` and `$$…$$`,
  numbered figures, tables, and equations, and formatted citations,
  including the typed templates, the landing page, the blog and papers listings,
  archived versions, and every API reference page.
  Each page links it with `<link rel="alternate" type="text/markdown">`.
  Links between pages point to the linked page's `.md` address when it has one,
  and a link to a versioned API's own path to its latest version's `.md` address.
  A build in which a page's Markdown cannot be written fails,
  naming the page and the cause,
  as does one in which the content the Markdown is written from cannot be read.
  Template data of another shape than the template reads,
  such as a `team` that is not a list,
  is left out of the Markdown.
- A row of page actions ("Copy page", "View as Markdown", "Copy link")
  at the bottom of each page.
- `site.markdown_pages`, `site.llms`, and `site.page_actions` (all on by default)
  and the front matter keys `markdown`, `llms`, and `page_actions`
  turn these on or off for a site or a page;
  a notebook sets them in its `docyard` metadata.
  A value other than `true` or `false`, `null` included, fails the build,
  as does `docyard` metadata in a notebook that is not an object.
- `llms.txt` links each page at its `.md` address with the base path,
  or at its own address when it has no Markdown,
  and lists the API references;
  `llms-full.txt` is GitHub-flavored Markdown;
  both leave out archived versions.
  A project that ships its own `llms.txt` or `llms-full.txt` in `site.assets` keeps it.
- Removed: the `/raw/<path>.md` files; use `<path>.md`.
- An application with its own Nuxt configuration that sets `llms` fails with an error;
  remove the block.
- A `hybrid` or `ssr` server reads the site's public files,
  such as the extracted API files and bibliographies,
  from its own build output,
  never from the host a request's `Host` header names
  or a `public` folder in the directory it was started from.
  Before, a request with another `Host` header made a Node server
  fetch these files from that host while rendering the page.
- A file in `site.assets` at a page's Markdown address
  is served in place of the generated Markdown, in every render mode,
  and the build log names the file and the page.
- `docyard versions` reads the git tags of the project given by `--root`
  (or `DOCYARD_ROOT`, or the directory of the configuration file),
  not of the current directory's repository.
  `docyard extract python`, `rust`, `typescript`, and `openapi`
  likewise take their sources and output directory from `--root`.
  A relative `--out` of `docyard versions --extract` is in the project too,
  where it was in the current directory.
  `docyard versions` still reads the current directory's repository
  when no configuration file is found,
  but a search for one that fails for another reason,
  such as two configuration files in one directory,
  now fails as it does for every other command.
- `docyard versions --extract`, and a build with `[versions]`,
  refuse a symbolic link in a past version's content
  whose target starts with `/` or `\` or names a drive, such as `C:`,
  on every system.
  On Windows such a target passed the check for links that leave the content folder,
  and the link written pointed into the root of the current drive.
- `unlisted: true` in a page's front matter replaces `site.unlisted`.
  The page gets a robots `noindex` tag and is left out of `sitemap.xml`.
  It has no `.md` file and no entry in `llms.txt` or `llms-full.txt`;
  `llms: true` gives it its entries in the LLM files,
  where `llms.txt` links its HTML address.
  An unlisted page that sets `markdown: true` fails the build,
  as does a notebook whose `docyard` metadata sets both;
  the error names the page.
  A `docyard.toml` that still sets `site.unlisted` fails to load
  with an error naming the front matter key.
  Previews built by `docyard design preview` are unlisted without a setting,
  and publish neither Markdown pages nor the LLM files.
- `env.DOCYARD_UNLISTED` and `env.DOCYARD_SITEMAP` in `docyard.toml` are rejected,
  as the other variables the command sets are.
  The first gave every page a robots `noindex` tag and turned the sitemap off;
  the second turned the sitemap on against `site.sitemap`, or without `site.url`.
  `env.DOCYARD_MARKDOWN_PAGES`, `env.DOCYARD_LLMS`, and `env.DOCYARD_PAGE_ACTIONS` are rejected too;
  each overrode the value of `site.markdown_pages`, `site.llms`, or `site.page_actions`.
- On Linux and macOS, `kill` (SIGTERM) or SIGHUP sent to `docyard` alone
  no longer leaves the program it runs behind,
  such as the server of `docyard preview` or `docyard dev`, which kept the port.
  Docyard passes the signal on to that program,
  kills it if it is still running after five seconds,
  and then ends by the signal (exit status 143 after `kill`).
  After Ctrl-C, Docyard waits for the program and ends with status 130.
  On Linux, the program also gets SIGTERM when Docyard is killed outright (SIGKILL).
  The `docyard` launcher of the npm packages
  passes SIGINT, SIGTERM, and SIGHUP on to the Docyard binary
  and ends by the signal the binary ends by.
  A launcher killed outright (SIGKILL) still leaves the binary running.
- The git commands that `docyard deploy` runs to publish to GitHub Pages,
  such as `git push`,
  and the ones that read past versions for `[versions]`
  now end with Docyard as the other programs it runs do.
  Before, such a `git push` kept running after Docyard was stopped.
  Fetching and pushing the published branch have no time limit,
  since they take as long as the site is large,
  as the upload to Cloudflare has none.
  Each of the other git commands is stopped after 15 minutes, as an extractor is;
  `DOCYARD_SUBPROCESS_TIMEOUT` sets another limit, in seconds.
  The version queries that `docyard check` and the extraction cache run,
  such as `node --version`, end with Docyard too.
- Fetching the tree of a Git `[[api]]` source has no time limit,
  since it takes as long as the repository is large,
  as fetching the published branch of a Pages deploy has none.
  The other git commands such a source needs, such as `git ls-remote` and `git archive`,
  keep the limit that `DOCYARD_SUBPROCESS_TIMEOUT` sets.
  A Git `site.design` and a family root, both below, are fetched the same way.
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
  which render social images without it,
  and with `site.og_image.enabled = false`.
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
  On the `node` target it rendered every prerendered page again on each request,
  except the home page and directory indexes such as an API version's index.
  On `cloudflare-pages`, every prerendered page past roughly the first 95 files of the build
  reached the server,
  and so did a page whose address escapes a character,
  and, for a site below a path, every file past those 95, such as the API's `.docs.json` file;
  without `content_runtime = "d1"` the server answered a content page with 404.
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
  On a family member, the refusals of the lock's version say to run `docyard update docyard` in the root,
  push it, and run `docyard update family`.
  The starters in `templates/` come with a lock.
  `--lock <path>` or `DOCYARD_LOCK` names a lock elsewhere.
- `site.design` may name a DESIGN.md in a Git repository
  (`git+https://…@<tag>#path/DESIGN.md`).
  `docyard.lock` pins its commit;
  `docyard update design` moves it.
  The DESIGN.md and the `extra.css` beside it must lie inside that repository,
  also through a symbolic link.
  `--source design=<dir>` uses a working copy instead,
  and `docyard site export` reads it from the source cache or `--source` without network access.
  A locked commit that cannot be fetched, such as without network access,
  fails with an error that says to run `docyard lock` with network access,
  to pass `--source design=<dir>` (`--source family=<dir>` for a family root),
  or, for a commit that no longer exists upstream, to run `docyard update design` (`docyard update family`).
  `docyard check` prints the commit of the design, or the directory `--source` gave,
  and the settings it supplies,
  and reports a `--source` that does not fit together with the other problems it finds.
  `docyard deploy --no-build` checks the lock but reads no design,
  so a job that only publishes needs no access to the design's repository;
  a `--source` given with `--no-build` is an error that names `--no-build`.
- Sites can form a family:
  a root site and member sites below its address,
  such as the project sites of a GitHub organization below its Pages site.
  The root's `[family]` table lists the members in `[[family.sites]]`,
  sets the bar above the header in `[family.bar]`,
  and turns on the menu of sites with `switcher = true`;
  a member names the root's Git repository in `family.root`.
  A member takes from the root's `docyard.toml`
  `site.design` (with the `extra.css` beside it), `site.favicon`, `legal.cookies`,
  `site.sitemap`, `site.markdown_pages`, `site.llms`, and `site.page_actions`,
  each only when its own `docyard.toml` leaves the key out,
  and the design only when it has no `DESIGN.md` of its own.
  It also takes the bar and the menu;
  its own `[family.bar]` replaces the bar's contents,
  and `switcher = false` turns the menu off.
  The files a member reads from the root,
  its `docyard.toml` among them,
  must lie inside the root's repository,
  also through a symbolic link.
  A member reads no other key of the root's file,
  so a root on a newer Docyard does not break it,
  but an unknown key in the root's `[family]` is an error.
  A member whose `site.url` is not among the root's sites fails
  and says to add it to the root.
  Each `[[family.sites]]` address must lie on the root's origin, below the root's path,
  without user information, a query, a fragment, a backslash,
  an encoded slash, or a dot segment written with an encoded dot.
  Each `[family.bar]` link's `to` is a full `http` or `https` address,
  such as `https://example.org/about/`, on any origin,
  since a member shows the root's bar below its own path,
  where a relative link would resolve below the member's path and break.
  A relative link, a `javascript:`, `data:`, or `vbscript:` address,
  and an address that two links share,
  or that a link shares with a member that `sites = true` lists in the bar,
  are errors that name the link,
  and a member refuses a root whose bar has one.
  `sites` in `[family.bar]` is a key of the root:
  a member's own bar shows only its own links,
  and a member that sets `sites` fails with an error that names its root.
- A member's `docyard.lock` pins the root's commit in a `family` entry,
  and its Docyard version follows the root:
  the lock holds a copy of the version in the root's `docyard.lock` at that commit,
  marked `"docyardFollows": "family"`.
  `docyard check` prints that commit and the settings the root supplies,
  such as `site.design`, `site.favicon`, and `family.bar`.
  `docyard lock` writes the copy and refreshes one that differs,
  `docyard update family` moves the commit and the version together,
  also to an older version,
  and `docyard update docyard` refuses on a member.
  To move a member to another Docyard,
  run `docyard update docyard` in the root, push it, and run `docyard update family`.
  `docyard lock` and `docyard update` read only the root's `docyard.lock`,
  so a member can move to a root commit whose `[family]` only a newer Docyard reads.
  A root without a `docyard.lock` is an error,
  and so is a root lock from a newer Docyard,
  which the error says to upgrade Docyard to read.
  In locked mode a member also fails when its copy differs from the root's lock
  or the running Docyard is another version.
  A site that is no longer a member loses the marker when it writes its lock.
  `--source family=<dir>` takes the settings from a working copy of the root instead;
  the lock still copies the version at the locked commit,
  and a locked build fails when the working copy's lock names another version,
  which `docyard lock` repairs when the directory is the locked commit.
  `docyard deploy --no-build` on a member checks only the member's own lock in CI,
  and outside CI fetches the root only to complete a missing or out-of-date `family` entry
  or a missing `docyardFollows` marker.
- The Nix module fetches a family root or a Git design
  at the commit `docyard.lock` pins, with `builtins.fetchGit`,
  so a member and a site with a Git design build in the sandbox.
  An entry that pins another source than `docyard.toml` names is not fetched,
  and neither is one whose `url` is not the repository its `src` names;
  the build fails with the command's message that the lock is out of date.
  `docyard.sources` replaces a locked source with a directory, as `--source` does,
  for example to build a member against a working copy of its root.
  Only `packages.docs` reads it;
  the `docs-dev`, `docs-check`, and `docs-deploy` apps run in the checkout with the locked sources
  and take `--source` on their command line.
  It takes a path or a flake input; a directory given as a string is an error,
  as is naming a source the lock does not pin.
  A fetched `[[api]]` source stays refused, also when the lock pins it;
  pass the code as a flake input.
- The site export and the build show the family:
  the bar above the header, with the members as links when `sites` is set,
  and the menu of sites in the header when the root sets `switcher`.
  The bar's links stay on one line and scroll sideways when they do not fit,
  and the bar fades out at a side with more links past it;
  `--dy-network-fade` sets the width of the fade.
  Once a member's page has loaded,
  the browser fetches the root's `/sites.json` when it lies on the page's origin
  and replaces the menu of sites and the bar's links with the file's,
  so a site added to the root shows on the members without a member deploy.
  Pages work without JavaScript; the built menu stays until the file arrives.
  The bar's mark, label, and address, a member's own `[family.bar]`,
  and every other setting change only through the lock.
  The browser stores the last file it read and shows it on the next page before fetching again.
  When the fetch fails on the network, or the server answers with an error other than 404 or 410,
  the page keeps what it shows, the stored file included.
  When the root answers 404 or 410
  or serves something other than a version 1 file it accepts,
  the browser drops the stored file and the page shows the built menu and links.
  When a redirect sends the request to another origin,
  the browser rejects it unless that origin allows it, which counts as a network error;
  when the origin allows it, the final address is on another origin,
  which counts as a definite answer, and the page shows the built menu and links.
  The browser also refuses a file when a menu address is not an absolute `http` or `https` address on the root's origin,
  a bar link is not an absolute `http` or `https` address,
  or a list names an address twice:
  the same rules the build applies to `[[family.sites]]` and `[family.bar]`,
  except for a host that the build's parser accepts and a browser refuses,
  such as malformed punycode.
  A file without a bar puts back the built bar links,
  also over the links of a stored file.
  A design preview fetches nothing.
  The bar's links and the menu link to each address as the root's `docyard.toml` writes it;
  only the check of a member's `site.url` against `[[family.sites]]` ignores a trailing slash,
  the case of the host, and a default port.
  A member serves the root's favicon file at the root's `site.favicon` address,
  unless it sets its own `site.favicon`.
  A file in the member's `site.assets` at that address with other contents is an error
  that names both;
  the root's favicon file may not have a `%` in its name.
  `docyard dev` leaves such a file, and on a root a `sites.json` or `sitemap_index.xml`,
  out of the served files and reports it,
  and keeps the family's favicon in the served files when the member's identical file is removed.
- A family root publishes files that describe the family.
  It writes `/sites.json`, which holds its bar and its list of sites with a `version` field,
  for the members' pages and for pages not built with Docyard.
  With `site.url` and a sitemap it writes `sitemap_index.xml` at the top of the site, at any base path,
  naming the root's `sitemap.xml` first and then that of each member,
  with each address percent-encoded as in `llms.txt`;
  a `[[family.sites]]` entry with `sitemap = false` leaves its member out,
  for a site that publishes no sitemap.
  At the root of its host, a root without a `robots.txt` in `site.assets`
  gets one that names the index instead of `sitemap.xml`,
  and the build warns when the `robots.txt` in `site.assets` has no `Sitemap:` line naming the index.
  `docyard build` and `docyard site export` refuse a `sites.json` or `sitemap_index.xml`
  at the top of a root's `site.assets` with an error that names it.
  With `site.llms` on, the root's `llms.txt` links the `llms.txt` of each member under the heading "Family sites";
  `llms = false` in a `[[family.sites]]` entry leaves its member out,
  for a site that publishes no `llms.txt`.
  A character in a member's address that a Markdown link cannot hold
  (a space, a parenthesis, an angle bracket, a backslash, a backtick, a quote, or a non-ASCII character)
  is percent-encoded in that link, and an escape already there is kept.
  The root's `llms-full.txt` holds its own pages only.
- `::docyard-family-sites` in a page lists the members of the family as a grid of cards,
  each with the site's label, description, and icon, in the order `[[family.sites]]` lists them,
  and shows nothing on a site without a family.
  A root places it on its landing page.
  On a member's pages it lists the sites of the root at the commit its lock pins, the member among them;
  unlike the menu, the cards do not follow the root's `sites.json` in the browser.
  The page's `.md` lists the same sites as `- [label](address): description`, without the colon when a site has no description,
  with the address percent-encoded as in `llms.txt`.
- A `site.url` with user information, a query, a fragment, a backslash (written or `%5C`),
  an encoded slash (`%2F`), or a `.` or `..` segment written with encoded dots is an error for any site,
  and a member refuses a root whose `site.url` is one of these.
  A `site.url` or a `[[family.sites]]` `url` whose host has a non-ASCII character,
  written or percent-encoded, is also an error.
  The error names the host's ASCII form, such as `xn--exmple-cua.org` for `exämple.org`,
  unless the host holds a combining mark,
  where it only says to write the host in its ASCII form.
- Every built-in design styles the family bar and the site menu,
  and `docyard design preview` shows both on its specimens.
  Outside a family it shows a sample family of the specimen's own pages,
  which links only to the specimen.
  Run inside a family, it shows that family's bar and menu:
  a root's own, without reading its lock,
  and a member's from the root at the commit in the member's `docyard.lock`,
  taken from `--source family=<dir>`, the source cache, or a fetch of that commit.
  It reads the lock for that commit only and never writes it, also in CI,
  so it takes `--lock` and `--source` but not `--locked`.
  A family it cannot show, such as that of a member without a lock, is a warning,
  and so is a `docyard.toml` found from the working directory that cannot be read;
  the specimen then shows the sample family.
  A preview publishes nothing of a family.
  A `--source` with no tree to replace, such as `--source design=<dir>`,
  and a `--root` or `--config` that names no configuration,
  or one that cannot be read, are errors.
  Without a design argument,
  the design is the `DESIGN.md` in the project directory
  that `--root`, `--config`, `DOCYARD_ROOT`, or `DOCYARD_CONFIG` names,
  else the one in the working directory.
  `--check` also fails when the specimen's home page has no element with the family bar's class,
  or none with the site menu button's class when the family has a menu.
- The theme reads a family's bar and menu from the application only.
  A `DESIGN.md` that sets `layout.network` or `layout.sites` fails with an error
  that names the replacement:
  `[family.bar]` and `[[family.sites]]` in the family root's `docyard.toml`.
  A menu entry's `icon` shows in the menu of sites.
- Only the commands that use `--lock`, `--locked`, and `--source` take them;
  the others, such as `docyard preview` and `docyard extract python`, refuse them
  and name the commands that take them.
  `docyard init --lock <path>` writes the new project's lock there;
  `init` ignores `DOCYARD_LOCK`, which names the lock of another project.
  `docyard extract all` takes `--lock` but not `--locked`,
  since it never writes the lock and reads past a missing or out-of-date one;
  a lock it cannot read, or one that a newer Docyard wrote, is an error,
  as it is for the Python and Rust packages.
  `docyard lock` and `docyard update` take `--lock` and `--source` but not `--locked`,
  since they write the lock, also when `CI` is set.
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
  A Git entry whose `url` is not the repository its `src` names,
  or whose commit is not 40 hex digits, such as a branch name written in by hand,
  is out of date:
  a locked build fails.
  `docyard lock` restores the `url` of the repository `src` names and keeps the commit,
  and resolves a short commit again from `src`, which moves it to the current head of a branch.
  An OpenAPI document at an `https://` address is read as it is at build time.
  `docyard extract all` and the Python and Rust packages extract at the same pins.
  Two remote `[[api]]` tables that would share an entry,
  such as two unnamed Rust tables of one crate,
  fail until one of them sets `name`.
- The workflow `docyard init --ci` writes installs the Docyard version
  that `docyard.lock` names, read with `jq` when the workflow runs,
  instead of the version of the Docyard that wrote it.
  A missing lock, or one that is not JSON, fails the step with an error that names `docyard.lock`
  and says to run `docyard lock`.
  A lock that names no version fails the step and says what to run:
  `docyard update docyard` for a site,
  and for a member of a family, `docyard update docyard` in the root,
  then `docyard update family`.
- The workflow `docyard init --ci` writes gives Git a read-only token
  from the repository secret `DOCYARD_GIT_TOKEN` when the secret exists,
  for a private family root, Git design, or Git API source on GitHub.
  Only the step that configures Git, and the update workflow's step that removes the token again,
  have the secret in their environment.
  That step writes the token into Git's global configuration on the runner,
  where the later steps of the job can read it
  until the update workflow below removes it before its push,
  or until the job ends and the runner is discarded.
  A fine-grained token with read access to the contents of those repositories will do;
  a site whose sources are public needs no secret.
- `docyard init --ci <provider> --update-schedule` also writes `.github/workflows/docyard-update.yml`,
  a weekly workflow that runs `docyard update`, builds the site,
  and opens a pull request from the branch `docyard-update` when the lock moved.
  The workflow replaces the branch `docyard-update` on every run; do not commit to it.
  It runs on the default branch only.
  On a family root or a site without a family it runs the latest Docyard release,
  so the pull request also moves the Docyard version;
  on a member it runs the version the lock names,
  and the update moves the root's commit and the version together.
  The pull request says whether the build passed.
  When it failed, the pull request shows the last 50 lines of the build log,
  each cut to 1000 characters, without bytes that are not UTF-8,
  and with the credentials in addresses replaced by `***`,
  and the workflow run fails.
  On a runner without `iconv`, a failed build opens no pull request,
  and the step fails with a message that names `iconv`.
  The checkout keeps no credential,
  and of the steps the workflow runs itself,
  only the push and the pull request steps have the token in their environment.
  The job's permission to write to the repository applies to every step,
  and the setup actions, such as `actions/setup-node`, take the token as a default input,
  as GitHub gives it to every action.
  The workflow needs the repository setting
  "Allow GitHub Actions to create and approve pull requests",
  which its comments name.
  `--update-schedule` without `--ci` is an error.
- A bibliography in the IEEE or Vancouver style shows each entry's number once.
  It showed it twice,
  as `[1] [1] J. Smith, …` in IEEE and `[1] 1. Smith J. …` in Vancouver.
  The citation a "Cite us" block copies in these styles
  no longer starts with `[1]` or `1.`.
- A citation on a page without a `::bibliography` or `::full-bibliography` block
  shows its label without a link,
  unless `bibliographyPath` names a references page.
  So does a citation of a key that the page's bibliography files do not hold.
  Both linked to an entry anchor that did not exist on the page.
- A `static` site, and a `hybrid` site on `cloudflare-pages` or `cloudflare-workers`
  without `content_runtime = "d1"`, prerender every content page,
  including pages no other page links to,
  such as one with `navigation: false` or an `unlisted: true` page reached by its address.
  A static build left such a page out, so its host answered 404,
  and a hybrid server on Cloudflare cannot read content without D1, so it did too.
  `sitemap.xml` lists these pages, except unlisted ones.
  A build that cannot read its content pages while prerendering fails,
  rather than leave out the pages no other page links to.
- An API item named `index`, such as an OpenAPI tag or operation,
  has its own page at `<parent>/index/`, such as `/api/shop/v1.0/index/`.
  Its address was `<parent>/index`, which a build wrote to the file `<parent>/index.html`:
  an item named `index` at the top of an API version replaced the version's index page,
  and Cloudflare redirected any such address to `<parent>/`.
  `docyard preview` of a static build now answers an address with a trailing slash
  from the directory's `index.html` first, as static hosts do.
- Links, `sitemap.xml`, and the search index spell the name in an API page's address
  as Cloudflare's static assets serve it without a redirect:
  `(`, `)`, `!`, `'`, and `*` as themselves, `$` and `|` escaped as `%24` and `%7C`.
  Links spelled `()` as `%28%29` and kept `$`,
  so on Cloudflare Workers following such a link cost a redirect.
  The breadcrumb trail of an API page reached at another spelling of its address,
  such as `C%28%29` for `C()`,
  finds the navigation entries along the way and shows their titles,
  where it showed the names from the address.
- An API page whose name holds an escaped `~` (`%7E`)
  is no longer prerendered with another item's content:
  the prerenderer requested `a%7Eb` as `a~b`,
  which the theme reads as the item `a` with the tag `b`.
  Such a page is left out of the prerendered pages,
  as names with other escapes the prerenderer changes already were
  (see below for where links to it lead).
- A build prerenders the page of an API item whose name holds
  `&`, `+`, `,`, `:`, `;`, `=`, or `@`,
  such as a TypeScript index signature (`[key: string]`),
  and its Markdown at its address plus `.md`.
  It left such a page to a server, which a `static` site does not have,
  so there the links to it, in the pages and in their Markdown, led to no file.
- Links to an API item whose name holds `.`, `~`, `#`, `?`, or `/`,
  such as `[Symbol.iterator]` or the OpenAPI operation id `storage.buckets.list`,
  lead to the item's entry on its parent's page, in every render mode,
  and links to the items below it to places of their own in that entry.
  An OpenAPI tag named so, such as `pets.v1`,
  leads to its heading on the API's index,
  and its operations to their rows there.
  No build has a page at such an address:
  the prerenderer cannot request it,
  and a `hybrid` or `ssr` server redirected an address with an escaped `.`
  to one split at the `.`, which has no page either.
  A server now redirects such an address to where links to the item lead,
  and its Markdown address to the Markdown of that page.
  The sitemap of a `hybrid` or `ssr` site no longer lists these addresses.
  In a page's Markdown, such a link leads to the Markdown of the page with the entry,
  without the entry's fragment, which only the HTML page has.
  At such a place, the sidebar marks the item's row as the current one,
  also below the index of an API version.
- A build on Windows links an API item whose name holds a character
  Windows forbids in file names (`"`, `*`, `:`, `<`, `>`, `\`, or `|`)
  to its entry on its parent's page, as it does for the names above,
  and leaves its page out of the prerendered pages and the sitemap.
  The build could not write the file of such a page,
  so its links led to no file.
  Builds on Linux and macOS keep these pages.
  `DOCYARD_FILE_NAMES=windows` in the environment of `docyard`
  builds the same site on any platform, such as for a Windows host,
  and `DOCYARD_FILE_NAMES=posix` the other way round;
  `[env]` in `docyard.toml` cannot set it.
- `sitemap.xml` spells `,`, `:`, `;`, `=`, and `@` in an address
  as `%2C`, `%3A`, `%3B`, `%3D`, and `%40`, as the site's links do.
- A Pagefind search result (`search.backend = "pagefind"`) leads to the page's address,
  without `.html` and with its name spelled as the site's links spell it.
  It led to the name of the page's file, such as `/guide.html` or `/api/pets/total$.html`,
  which is not the page's address.
- `render.route_rules` entries can now carry nested values,
  such as `headers = { "cache-control" = "public, max-age=3600" }`,
  `redirect = { to = "/new", statusCode = 301 }`, or `cache = { maxAge = 3600 }`.
  Before, such an entry was rejected as an unknown key.
  The options are `prerender`, `ssr`, `cors`, `headers`, `redirect`, `cache`, and `swr`;
  their values are checked and reach Nitro unchanged.
  An entry with any other option, or a value of the wrong type, is rejected with an error that names it.
  An entry that is not a table is rejected too; it used to be read as an empty rule.
  `isr` is rejected, since it has no effect on a Node or Cloudflare target.
- A `render.route_rules` entry for a pattern the theme also has a rule for,
  such as headers on `/**`, is merged with the theme's rule,
  and the project's value wins on an option both set.
  It replaced the theme's rule,
  so a `hybrid` site with a `/**` entry of its own
  lost the theme's `prerender = true` for every page.
- A `render.route_rules` entry with `prerender = false` is rejected
  where nothing would serve a page it keeps from being prerendered,
  which then answered 404.
  The checks run whenever a command loads the project, `docyard check` included.
  Rules that turn prerendering on are accepted,
  and so is every rule for `hybrid` on `node` or with D1.
- A `prerender = false` rule in a `static` build on every target
  is checked against the pages of the project:
  the content files at the addresses the theme gives them,
  the home page, the blog and papers listings, the license and cookie pages,
  every page of each API, the Markdown of each page at its address plus `.md`
  (unless `site.markdown_pages = false`), the generated files
  `llms.txt` and `llms-full.txt` (unless `site.llms = false`),
  `blog/rss.xml`, `sitemap.xml`, `robots.txt`, and the `render.prerender` routes.
  A file or folder name the command cannot spell as the theme does
  (beyond printable ASCII, or with a colon)
  stands for any number of path segments.
  A pattern that matches no page or file is accepted,
  such as the folder of a sample copied in after the build.
  This check makes no exception for `_`:
  `/_og/**` is rejected when a page matches it,
  such as a page whose first path segment comes from a name that cannot be spelled.
  The error names the pattern, the page or file it matches,
  and the content file that gives a matched page.
- A `hybrid` site on `cloudflare-pages` or `cloudflare-workers`
  without `content_runtime = "d1"` rejects a `prerender = false` rule for every pattern,
  except one whose first path segment starts with `_`, such as `/_og/**`,
  that does not end in `_payload.json`
  and matches no content page, as `/_foo` matches the page of `docs/_foo.md`;
  the error then names the content file.
- A `static` project with an application of its own (`site.nuxt_project`) or with `[versions]`,
  which has pages its files do not show,
  rejects a `prerender = false` rule for every pattern,
  with the same exception for `_` as on Cloudflare.
- A build renders the social images (`og:image`) of the pages it prerenders one at a time,
  and stops a render only after 5 minutes, where it stopped one after 15 seconds.
  On a machine with many CPUs, many renders started together,
  and the ones that waited longer than 15 seconds were never written,
  so their pages named an image that did not exist.
  On a busy machine, a single render could take longer than 15 seconds as well.
  A server that renders social images on request still stops a render after 15 seconds.
  A build in which a prerendered page names a social image that was not written now fails,
  with an error that lists each such page, its image, and why the image is missing.
- The blog's RSS feed is titled with `site.title`
  (or `blog.feed.title` of the app config, when a site sets it).
  It was always titled "Blog",
  because the feed read an app config without the site's settings.
- A `hybrid` or `ssr` site on `cloudflare-pages` serves a file of `site.assets`
  whose name needs escapes in an address, such as a space,
  from its static files.
  The request reached the server instead, which does not serve those files.
- `docyard build`, `docyard dev`, and `docyard site export` fail
  when a file or folder in `site.assets` has `%` in its name,
  and name each one;
  so do `docyard build` and `docyard dev`
  for the `public` folder of an application of the project's own (`site.nuxt_project`).
  A file in `site.assets` with such a name added while `docyard dev` runs
  is reported and not copied.
  Hosts disagree on the address of such a name:
  a static host serves `a%20b.md` at `/a%2520b.md`,
  while the server of a `hybrid` or `ssr` site reads the name as escaped
  and serves it at `/a%20b.md`, the address of `a b.md`.
  A `%` without two hex digits after it failed the build of a `hybrid` or `ssr` site.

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
