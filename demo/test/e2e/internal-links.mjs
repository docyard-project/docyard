// Checks that every link to the site in a static build leads to a file of
// the build, and to a place in it.
//
// The links are each href in a page's HTML and each link destination or
// reference definition in a page's Markdown and in the LLM files (outside
// fenced code). A link leads to a file as a static host looks it up: each
// segment of the path decoded with decodeURIComponent, then that file,
// `<path>.html`, or `<path>/index.html`. A link with a fragment to an HTML
// file leads to a place in it when the file has an element with that id. A
// Markdown file has no ids, so a fragment of a link to one is not checked.
//
// It also checks that each page links its Markdown and that the Markdown is
// no HTML page (markdownPageProblems).
//
// A static host has no server to render a page the build did not write.
// Used by demo/test/e2e/file-list.mjs and by the render-mode check.
// No npm dependencies; plain Node ESM.

import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

function filesBelow(dir, ext) {
  return readdirSync(dir).flatMap((entry) => {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) return filesBelow(full, ext);
    return entry.endsWith(ext) ? [full] : [];
  });
}

const ENTITIES = { amp: "&", quot: '"', apos: "'", lt: "<", gt: ">" };
function unescapeHtml(text) {
  return text.replace(
    /&(?:#(\d+)|#x([\da-f]+)|(amp|quot|apos|lt|gt));/gi,
    (_, dec, hex, name) =>
      dec
        ? String.fromCodePoint(Number(dec))
        : hex
          ? String.fromCodePoint(parseInt(hex, 16))
          : ENTITIES[name.toLowerCase()],
  );
}

// The destination of an inline Markdown link that starts at `at`, just after
// "](": optional spaces, then `<…>`, or a run without spaces or controls in
// which parentheses are balanced and a backslash escapes the next character.
export function linkDestination(text, at) {
  let i = at;
  while (text[i] === " " || text[i] === "\t" || text[i] === "\n") i++;
  if (text[i] === "<") {
    const end = text.indexOf(">", i + 1);
    const newline = text.indexOf("\n", i + 1);
    if (end === -1 || (newline !== -1 && newline < end)) return null;
    return text.slice(i + 1, end);
  }
  let depth = 0;
  let out = "";
  for (; i < text.length; i++) {
    const c = text[i];
    if (
      c === "\\" &&
      i + 1 < text.length &&
      /[!-/:-@[-`{-~]/.test(text[i + 1])
    ) {
      out += text[++i];
      continue;
    }
    if (c === "(") depth++;
    else if (c === ")") {
      if (depth === 0) break;
      depth--;
    } else if (/[\s\x00-\x1f]/.test(c)) break;
    out += c;
  }
  return depth === 0 ? out : null;
}

/** The links of a page of the build: hrefs of HTML, destinations of Markdown. */
export function pageLinks(text, markdown) {
  if (!markdown) {
    return [...text.matchAll(/\shref="([^"]*)"/g)].map((m) =>
      unescapeHtml(m[1]),
    );
  }
  const links = [];
  // Fenced code holds examples, not links.
  const prose = text.replace(/^(`{3,}|~{3,})[^\n]*\n[\s\S]*?^\1[^\n]*$/gm, "");
  for (const m of prose.matchAll(/\]\(/g)) {
    const destination = linkDestination(prose, m.index + 2);
    if (destination !== null) links.push(destination);
  }
  for (const m of prose.matchAll(
    /^ {0,3}\[[^\]\n]+\]:[ \t]*(<[^>\n]*>|\S+)/gm,
  )) {
    links.push(m[1].replace(/^<(.*)>$/, "$1"));
  }
  return links;
}

/** The ids of the elements of an HTML page. */
export function pageIds(html) {
  return new Set(
    [...html.matchAll(/\sid="([^"]*)"/g)].map((m) => unescapeHtml(m[1])),
  );
}

/**
 * Every link to the site in the build at `dir` that leads to no file, or to
 * no place in an HTML file, as "<file>: <link>" lines; and how many links were
 * checked. `skip` names folders whose files are not pages.
 */
export function brokenLinks(dir, skip = ["_nuxt/", "_nb/"]) {
  const ids = new Map();
  const idsOf = (file) => {
    if (!ids.has(file)) ids.set(file, pageIds(readFileSync(file, "utf8")));
    return ids.get(file);
  };
  const servedFile = (path) => {
    let decoded;
    try {
      decoded = path.split("/").map(decodeURIComponent).join("/");
    } catch {
      return null;
    }
    const local = join(dir, decoded);
    const candidates = decoded.endsWith("/")
      ? [join(local, "index.html")]
      : [local, `${local}.html`, join(local, "index.html")];
    return (
      candidates.find((c) => existsSync(c) && statSync(c).isFile()) ?? null
    );
  };
  const broken = [];
  let checked = 0;
  // The LLM files are Markdown too.
  const llms = ["llms.txt", "llms-full.txt"]
    .map((name) => join(dir, name))
    .filter((file) => existsSync(file));
  for (const file of [
    ...filesBelow(dir, ".html"),
    ...filesBelow(dir, ".md"),
    ...llms,
  ]) {
    const rel = relative(dir, file).replace(/\\/g, "/");
    if (skip.some((folder) => rel.startsWith(folder))) continue;
    const text = readFileSync(file, "utf8");
    for (const href of pageLinks(text, !file.endsWith(".html"))) {
      if (!href.startsWith("/") || href.startsWith("//")) continue;
      checked++;
      const hash = href.indexOf("#");
      const path = href.replace(/[?#].*$/, "");
      const target = servedFile(path);
      if (target === null) {
        broken.push(`${rel}: ${href}`);
        continue;
      }
      const fragment = hash === -1 ? "" : href.slice(hash + 1);
      if (fragment === "" || !target.endsWith(".html")) continue;
      let id;
      try {
        id = decodeURIComponent(fragment);
      } catch {
        id = fragment;
      }
      if (!idsOf(target).has(id)) broken.push(`${rel}: ${href} (no id)`);
    }
  }
  return { broken: [...new Set(broken)], checked };
}

// The addresses each `<link rel="alternate" type="text/markdown">` of an
// HTML page names.
function alternateLinks(html) {
  return [...html.matchAll(/<link\b[^>]*>/g)]
    .map(([tag]) => tag)
    .filter(
      (tag) =>
        /\srel="alternate"/.test(tag) && /\stype="text\/markdown"/.test(tag),
    )
    .map((tag) => unescapeHtml(/\shref="([^"]*)"/.exec(tag)?.[1] ?? ""));
}

/**
 * The problems of the Markdown pages of the build at `dir`, as "<file>: <why>"
 * lines: a `.md` file that starts with "<" (an HTML page where Markdown
 * belongs), and an HTML page whose Markdown file the build wrote but which
 * does not link it with `<link rel="alternate" type="text/markdown">`, and an
 * HTML page whose alternate link names a file the build did not write. The
 * page of `<path>.md` is `<path>.html` or `<path>/index.html` (`index.html`
 * for `index.md`); a `.md` file without one is a file of the project. The
 * link names the file at the site's `base` path, after `origin` when the
 * site has a URL, each segment escaped. `skip` names folders whose files are
 * not pages.
 */
export function markdownPageProblems(
  dir,
  { base = "/", origin = "", skip = ["_nuxt/", "_nb/"] } = {},
) {
  const prefix = origin + base.replace(/\/+$/, "");
  const problems = [];
  for (const file of filesBelow(dir, ".md")) {
    const rel = relative(dir, file).replace(/\\/g, "/");
    if (skip.some((folder) => rel.startsWith(folder))) continue;
    if (readFileSync(file, "utf8").trimStart().startsWith("<")) {
      problems.push(`${rel}: starts with <, not Markdown`);
    }
    // The page of `<stem>.md` is `<stem>.html` or `<stem>/index.html`, but
    // `<folder>/index.html` is the page of `<folder>.md`, so the page of
    // `<folder>/index.md` (an item named index) is only `<folder>/index/index.html`.
    const stem = rel.slice(0, -".md".length);
    const candidates =
      stem === "index"
        ? ["index.html"]
        : stem.endsWith("/index")
          ? [`${stem}/index.html`]
          : [`${stem}.html`, `${stem}/index.html`];
    const page = candidates.find((candidate) =>
      existsSync(join(dir, candidate)),
    );
    if (!page) continue;
    const named = alternateLinks(readFileSync(join(dir, page), "utf8")).some(
      (href) => {
        if (!href.startsWith(`${prefix}/`)) return false;
        try {
          return (
            href
              .slice(prefix.length + 1)
              .split("/")
              .map(decodeURIComponent)
              .join("/") === rel
          );
        } catch {
          return false;
        }
      },
    );
    if (!named) problems.push(`${page}: no alternate link to ${rel}`);
  }
  for (const file of filesBelow(dir, ".html")) {
    const rel = relative(dir, file).replace(/\\/g, "/");
    if (skip.some((folder) => rel.startsWith(folder))) continue;
    for (const href of alternateLinks(readFileSync(file, "utf8"))) {
      let target = null;
      if (href.startsWith(`${prefix}/`)) {
        try {
          target = href
            .slice(prefix.length + 1)
            .split("/")
            .map(decodeURIComponent)
            .join("/");
        } catch {
          // An escape that does not decode names no file.
        }
      }
      if (target === null || !existsSync(join(dir, target))) {
        problems.push(`${rel}: alternate link to ${href}, which is no file`);
      }
    }
  }
  return problems;
}
