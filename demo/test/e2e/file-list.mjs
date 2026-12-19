// Golden-snapshot test pinning the demo site's static build output.
//
// Builds the demo with `docyard build` (the binary named by DOCYARD_BIN, else
// `docyard` on PATH), then compares the resulting file list against a
// committed golden, so a change cannot silently drop a route or remove
// the home page.
//
// Hash-stability: the filter deliberately excludes every directory whose
// filenames churn across rebuilds:
//   _nuxt/       -- content-hashed JS/CSS bundles and build-metadata UUIDs
//   _fonts/      -- base64-ish font filenames from @nuxt/fonts
//   _nb/         -- notebook image caches (hex-prefixed)
//   _docyard/    -- the design stylesheet, named by a hash of its contents
//   _og/s/       -- content-derived OG images whose names encode page titles/
//                   descriptions and change on any frontmatter edit
//
// Everything else (HTML routes, _payload.json, the Markdown version of each
// page at <page>.md, llms.txt and llms-full.txt, references.bib,
// _og-static-fonts, __nuxt_content) is route-derived and therefore
// name-stable between rebuilds.
//
// OG generation health is checked via a structural assertion (see below)
// rather than the golden file-list.
//
//   UPDATE_GOLDEN=1  regenerate test/e2e/__golden__/static-filelist.txt
//   SKIP_BUILD=1     compare an existing dist/ without building
//
// No npm dependencies; plain Node ESM.

import {
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { dirname, join, relative } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const demoDir = join(__dirname, "..", "..");
const outputPublic = join(demoDir, "dist");
const goldenPath = join(__dirname, "__golden__", "static-filelist.txt");

// ─── Build ───────────────────────────────────────────────────────────────────

if (process.env.SKIP_BUILD !== "1") {
  const docyard = process.env.DOCYARD_BIN || "docyard";
  console.log(`Building the demo with ${docyard} build...`);
  const result = spawnSync(docyard, ["build", "--root", demoDir], {
    stdio: "inherit",
    timeout: 600_000,
  });
  if (result.error) {
    throw new Error(`Failed to launch ${docyard}: ${result.error.message}`);
  }
  if (result.status !== 0) {
    throw new Error(
      `docyard build failed (status=${result.status}, signal=${result.signal})`,
    );
  }
}

// ─── Structural assertions ────────────────────────────────────────────────────

if (!existsSync(join(outputPublic, "index.html"))) {
  throw new Error(`dist/index.html is missing after build.`);
}

// Assert that OG image generation ran and produced at least one image.
// (The _og/s/ directory is excluded from the golden because filenames encode
// page content and change on every frontmatter edit.)
const ogDir = join(outputPublic, "_og", "s");
const ogFiles = existsSync(ogDir)
  ? readdirSync(ogDir).filter((f) => f.endsWith(".png"))
  : [];
if (ogFiles.length === 0) {
  throw new Error(
    `dist/_og/s/ is missing or contains no .png files -- ` +
      `OG image generation appears to have broken entirely.`,
  );
}

// Every card a page names in its og:image was written. The address names
// the file the way Nitro's prerenderer reads it: decoded with
// decodeURIComponent, then decodeURI. The demo is built at the site's root.
function htmlFiles(dir) {
  return readdirSync(dir).flatMap((entry) => {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) return htmlFiles(full);
    return entry.endsWith(".html") ? [full] : [];
  });
}
const unwritten = [];
let named = 0;
for (const file of htmlFiles(outputPublic)) {
  for (const [tag] of readFileSync(file, "utf8").matchAll(/<meta\b[^>]*>/g)) {
    if (!/\sproperty="og:image"/.test(tag)) continue;
    const src = /\scontent="([^"]*)"/.exec(tag)?.[1]?.replace(/&amp;/g, "&");
    if (!src) continue;
    const path = decodeURI(
      decodeURIComponent(new URL(src, "http://localhost").pathname),
    );
    if (!path.startsWith("/_og/s/")) continue;
    named++;
    if (!existsSync(join(outputPublic, path))) {
      unwritten.push(`${relative(outputPublic, file)}: ${src}`);
    }
  }
}
if (named === 0 || unwritten.length > 0) {
  throw new Error(
    named === 0
      ? `no page names a social card in its og:image`
      : `og:image names a social card that is not in dist/ (${unwritten.length}):\n` +
          unwritten.map((line) => `  ${line}`).join("\n"),
  );
}

// ─── Internal links ───────────────────────────────────────────────────────────

// Every link to the site in a page's HTML (an href) and in a page's Markdown
// (a link destination or a reference definition) leads to a file of the
// build, as a static host looks it up: each segment of the path decoded with
// decodeURIComponent, then that file, `<path>.html`, or `<path>/index.html`.
// A static host has no server to render a page the build did not write.
function filesBelow(dir, ext) {
  return readdirSync(dir).flatMap((entry) => {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) return filesBelow(full, ext);
    return entry.endsWith(ext) ? [full] : [];
  });
}
function siteLinks(file) {
  const text = readFileSync(file, "utf8");
  if (file.endsWith(".html")) {
    return [...text.matchAll(/\shref="([^"]*)"/g)].map((m) =>
      m[1].replace(/&amp;/g, "&"),
    );
  }
  const links = [];
  // Fenced code holds examples, not links.
  const prose = text.replace(/^(`{3,}|~{3,})[^\n]*\n[\s\S]*?^\1[^\n]*$/gm, "");
  for (const m of prose.matchAll(/\]\(\s*(<[^>]*>|[^)\s]*)/g)) {
    links.push(m[1].replace(/^<(.*)>$/, "$1"));
  }
  for (const m of prose.matchAll(/^ {0,3}\[[^\]\n]+\]:[ \t]*(<[^>]*>|\S+)/gm)) {
    links.push(m[1].replace(/^<(.*)>$/, "$1"));
  }
  return links;
}
function servedFile(href) {
  const path = href.replace(/[?#].*$/, "");
  let decoded;
  try {
    decoded = path.split("/").map(decodeURIComponent).join("/");
  } catch {
    return null;
  }
  const local = join(outputPublic, decoded);
  const candidates = decoded.endsWith("/")
    ? [join(local, "index.html")]
    : [local, `${local}.html`, join(local, "index.html")];
  return candidates.find((c) => existsSync(c) && statSync(c).isFile()) ?? null;
}
const broken = [];
let checked = 0;
for (const file of [
  ...filesBelow(outputPublic, ".html"),
  ...filesBelow(outputPublic, ".md"),
]) {
  const rel = relative(outputPublic, file);
  if (rel.startsWith("_nuxt/") || rel.startsWith("_nb/")) continue;
  for (const href of siteLinks(file)) {
    if (!href.startsWith("/") || href.startsWith("//")) continue;
    checked++;
    if (servedFile(href) === null) broken.push(`${rel}: ${href}`);
  }
}
if (checked === 0 || broken.length > 0) {
  const unique = [...new Set(broken)];
  throw new Error(
    checked === 0
      ? `no page links to the site`
      : `links that lead to no file of the build (${unique.length}):\n` +
          unique
            .slice(0, 50)
            .map((line) => `  ${line}`)
            .join("\n"),
  );
}
console.log(`internal links OK (${checked} links lead to files)`);

// ─── Collect filtered file list ───────────────────────────────────────────────

// Directories to exclude: their filenames churn on every rebuild.
// _og/s/ is excluded because names encode page titles/descriptions/hashes.
const EXCLUDED_DIRS = new Set(["_nuxt", "_fonts", "_nb", "_docyard"]);

/** Recursively collect all files under `dir`, returning paths relative to
 *  `outputPublic`. Directories listed in EXCLUDED_DIRS are skipped entirely.
 *  The `_og/s/` subdirectory is also excluded (content-derived filenames). */
function collectFiles(dir) {
  const results = [];
  for (const entry of readdirSync(dir)) {
    // Skip top-level churning directories.
    if (dir === outputPublic && EXCLUDED_DIRS.has(entry)) {
      continue;
    }
    const fullPath = join(dir, entry);
    // Skip _og/s/ (content-derived OG images).
    const rel = relative(outputPublic, fullPath).replace(/\\/g, "/");
    if (rel === "_og/s" || rel.startsWith("_og/s/")) {
      continue;
    }
    const st = statSync(fullPath);
    if (st.isDirectory()) {
      results.push(...collectFiles(fullPath));
    } else {
      results.push(rel);
    }
  }
  return results;
}

const files = collectFiles(outputPublic).sort(); // JS sort is stable and consistent

// ─── Sanity-check the filtered list ──────────────────────────────────────────

const expected = ["index.html", "index.md", "llms.txt"];
const absent = expected.filter((f) => !files.includes(f));
if (absent.length > 0) {
  throw new Error(
    `Filter produced a degenerate golden -- expected ${absent.join(", ")}, ` +
      `got:\n${files.slice(0, 20).join("\n")}`,
  );
}

// ─── Update or compare ───────────────────────────────────────────────────────

const content = files.join("\n") + "\n";

if (process.env.UPDATE_GOLDEN === "1") {
  mkdirSync(dirname(goldenPath), { recursive: true });
  writeFileSync(goldenPath, content, "utf8");
  console.log(
    `Golden snapshot written: ${relative(demoDir, goldenPath)} (${files.length} files)`,
  );
  console.log("file list OK (golden updated)");
  process.exit(0);
}

// Compare mode.
if (!existsSync(goldenPath)) {
  throw new Error(
    `No golden snapshot found at ${goldenPath}. ` +
      `Run with UPDATE_GOLDEN=1 to create it.`,
  );
}

const golden = readFileSync(goldenPath, "utf8")
  .split("\n")
  .filter((l) => l.length > 0);

const goldenSet = new Set(golden);
const actualSet = new Set(files);

const missing = golden.filter((f) => !actualSet.has(f));
const added = files.filter((f) => !goldenSet.has(f));

if (missing.length > 0 || added.length > 0) {
  const lines = [];
  if (missing.length > 0) {
    lines.push(`REMOVED from golden (${missing.length}):`);
    for (const f of missing) lines.push(`  - ${f}`);
  }
  if (added.length > 0) {
    lines.push(`ADDED vs golden (${added.length}):`);
    for (const f of added) lines.push(`  + ${f}`);
  }
  throw new Error(
    `backward-compat: file list differs from golden.\n${lines.join("\n")}`,
  );
}

console.log(`file list OK (${files.length} files match golden)`);
