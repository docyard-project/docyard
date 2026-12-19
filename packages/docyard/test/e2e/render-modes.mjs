// Builds a small project in every render mode and target, starts the built
// site with `docyard preview` (Node, or Cloudflare's local runtime), and
// requests pages from the running server. A build that succeeds but cannot
// serve fails here.
//
//   DOCYARD_BIN   the docyard binary (default "docyard" on PATH)
//   ONLY          comma-separated case names, to run a subset
//   PORT          the port of the first case (default 4600); each next case
//                 uses the next port
//
// The Cloudflare cases need several gigabytes of memory to build. Cases run
// one after another; CI runs one per job. No Cloudflare account is used: D1
// is the local one.
// No npm dependencies; plain Node ESM.

import { spawn, spawnSync } from "node:child_process";
import { request as httpRequest } from "node:http";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import {
  brokenLinks,
  markdownPageProblems,
  pageLinks,
} from "../../../../demo/test/e2e/internal-links.mjs";

const DOCYARD = process.env.DOCYARD_BIN || "docyard";
const D1 =
  '[deploy]\nproject_name = "docyard-e2e"\nd1_database_id = "00000000-0000-0000-0000-000000000000"\n';

const render = (mode, target, extra = "") =>
  `[render]\nmode = "${mode}"\ntarget = "${target}"\n${extra}`;

// Pages whose og:image the server must answer with a 1200 by 600 PNG. Nothing
// links to /direct, so a server renders it, and its image, on request: an ssr
// server, and a hybrid one on Node, which does not prerender it. A static
// build prerenders it with every other content page. A Cloudflare server
// renders social images only with render.og_images; without it, pages name
// none.
const SOCIAL_IMAGES = ["/", "/guide"];
const SOCIAL_IMAGES_ON_REQUEST = [...SOCIAL_IMAGES, "/direct"];

// API pages whose names the address escapes as encodeURIComponent does,
// which is the one spelling Cloudflare's static assets serve a file at
// without a redirect: "<" and ">" escaped, "(" and ")" as themselves, "$"
// escaped (an API id escapes "(" and ")" and keeps "$").
const ESCAPED = "/api/pets/default/find%20pets%3Call%3E";
const PARENTHESES = "/api/pets/default/count(pets)";
const DOLLAR = "/api/pets/default/total%24";
// API pages whose names hold a reserved character that a request path may
// hold as itself: the prerenderer is given the route with the character
// (":", "&") and writes the file a static host serves at the address.
const COLON = "/api/pets/default/ratio%3Apets";
const RESERVED = "/api/pets/default/a%26b";

// An API item whose name holds a ".", which no route can carry (a "." splits
// a segment): the prerenderer cannot request its page, so no build has the
// page, and every build links to the operation's card on its parent's page
// instead. A server sends a request for the page there.
const NO_ROUTE_PARENT = "/api/pets/default";
const NO_ROUTE_PAGE = `${NO_ROUTE_PARENT}/sum%2Epets`;
const NO_ROUTE_CARD = `${NO_ROUTE_PARENT}#m-sum_2Epets`;
// A tag whose name holds a ".": links to it lead to its heading on the API's
// index, and links to its operation to the operation's row there.
const DOTTED_TAG = "/api/pets#m-pets_2Ev1";
const DOTTED_TAG_OPERATION = "/api/pets#m-pets_2Ev1/listV1";
// Items named with a character Windows forbids in a file name: a build that
// writes Windows file names has no page for them and links to their cards.
const WINDOWS_CARDS = [
  [COLON, `${NO_ROUTE_PARENT}#m-ratio_3Apets`],
  [ESCAPED, `${NO_ROUTE_PARENT}#m-find_20pets_3Call_3E`],
];

// Pages named index, each next to another index page: an operation in the
// default group, a tag at the top of an unversioned API, and a tag at the top
// of a version, next to the version's own index. Each address ends in a
// slash, so each page has a file of its own (<address>index.html).
const NAMED_INDEX = "/api/pets/default/index/";
const TOP_INDEX = "/api/pets/index/";
const VERSION_INDEX = "/api/shop/v1.0.0/";
const VERSION_NAMED_INDEX = "/api/shop/v1.0.0/index/";
const INDEX_PAGES = [
  NAMED_INDEX,
  TOP_INDEX,
  VERSION_INDEX,
  VERSION_NAMED_INDEX,
];

// Pages a server answers from their prerendered files (`fromFile`), and pages
// it renders on request (`rendered`). A server must not render a page again
// that the build prerendered, whatever its address: the prerenderer writes
// `<path>.html`, which a static host serves at `<path>`. Without D1 a
// Cloudflare server cannot render a content page, so a hybrid build there
// prerenders every content page, linked or not (/direct), and the Cloudflare
// cases check no rendered page.
const HYBRID_FROM_FILE = [
  "/",
  "/guide",
  "/guide/",
  "/api/pets",
  // The Markdown of a prerendered page, written as a file beside its HTML.
  "/guide.md",
  "/api/pets.md",
  ESCAPED,
  PARENTHESES,
  DOLLAR,
  COLON,
  RESERVED,
  ...INDEX_PAGES,
];
const CLOUDFLARE_FROM_FILE = [...HYBRID_FROM_FILE, "/direct"];
// Past the paths _routes.json lists (see hybrid-pages).
const PAGES_FROM_FILE = [
  "/many/p120",
  "/many/p120/_payload.json",
  "/many/p001",
  ...CLOUDFLARE_FROM_FILE,
];

const CASES = {
  "static-node": {
    toml: render("static", "node"),
    socialImages: SOCIAL_IMAGES,
    fromFile: [
      "/direct",
      "/hidden",
      PARENTHESES,
      DOLLAR,
      COLON,
      RESERVED,
      ...INDEX_PAGES,
    ],
  },
  // A build that writes only the file names Windows allows, as a build on
  // Windows does; DOCYARD_FILE_NAMES chooses it on any platform.
  "static-windows-names": {
    toml: render("static", "node"),
    env: { DOCYARD_FILE_NAMES: "windows" },
    windowsNames: true,
    socialImages: SOCIAL_IMAGES,
    fromFile: [
      "/direct",
      "/hidden",
      PARENTHESES,
      DOLLAR,
      RESERVED,
      ...INDEX_PAGES,
    ],
  },
  "hybrid-node": {
    toml: render("hybrid", "node"),
    plainNotFound: true,
    socialImages: SOCIAL_IMAGES_ON_REQUEST,
    fromFile: HYBRID_FROM_FILE,
    rendered: ["/direct"],
  },
  // An ssr site may still prerender a page. /guide stays rendered on
  // request, with the bibliography the server reads, also for a request
  // whose Host header names another site. Its home page is unlisted: the
  // sitemap it builds on request must leave it out, although the app's home
  // page route is listed otherwise.
  "ssr-node": {
    toml: render("ssr", "node", 'prerender = ["/api/pets"]\n'),
    plainNotFound: true,
    forgedHost: true,
    unlistedHome: true,
    socialImages: SOCIAL_IMAGES_ON_REQUEST,
    fromFile: ["/api/pets"],
    rendered: ["/", "/guide", "/direct"],
  },
  // Pages sends a request to the server unless _routes.json lists its path,
  // and the list holds at most 100 entries, so the last of these pages
  // reaches the server.
  "hybrid-pages": {
    toml: render("hybrid", "cloudflare-pages"),
    noSocialImages: SOCIAL_IMAGES,
    manyPages: 120,
    fromFile: PAGES_FROM_FILE,
  },
  // Pages writes the files below the base path, and the server sees the
  // path with it.
  "hybrid-pages-below": {
    toml: render("hybrid", "cloudflare-pages"),
    below: "/docs",
    noSocialImages: SOCIAL_IMAGES,
    manyPages: 120,
    fromFile: PAGES_FROM_FILE,
  },
  "hybrid-workers": {
    toml:
      render("hybrid", "cloudflare-workers") +
      '[deploy]\nproject_name = "docyard-e2e"\n',
    noSocialImages: SOCIAL_IMAGES,
    fromFile: CLOUDFLARE_FROM_FILE,
  },
  "static-workers": {
    toml:
      render("static", "cloudflare-workers") +
      '[deploy]\nproject_name = "docyard-e2e"\n',
    socialImages: SOCIAL_IMAGES,
    fromFile: [
      "/direct",
      "/hidden",
      PARENTHESES,
      DOLLAR,
      COLON,
      RESERVED,
      ...INDEX_PAGES,
    ],
  },
  "ssr-pages-d1": {
    toml: render("ssr", "cloudflare-pages", 'content_runtime = "d1"\n') + D1,
    plainNotFound: true,
    noSocialImages: SOCIAL_IMAGES_ON_REQUEST,
  },
  // Social images rendered on request, which the project turns on.
  "ssr-workers-d1": {
    toml:
      render(
        "ssr",
        "cloudflare-workers",
        'content_runtime = "d1"\nog_images = true\n',
      ) + D1,
    plainNotFound: true,
    socialImages: SOCIAL_IMAGES_ON_REQUEST,
  },
};

// The project's public files at a page's Markdown address, and at addresses
// that only look like one. A public file at the Markdown address of a page
// wins over the page's Markdown, and the build names it; the comparison is
// of decoded addresses, as a server looks the file up.
const PROJECT_FILES = [
  // A content page's address.
  {
    file: "clash.md",
    path: "/clash.md",
    page: "/clash",
    body: "Project file\n",
  },
  // A prerendered API page whose address escapes its name.
  {
    file: "api/pets/default/find pets<all>.md",
    path: `${ESCAPED}.md`,
    page: ESCAPED,
    body: "Project escaped file\n",
  },
  // An API page whose name holds a reserved character, which its route
  // spells as itself (see prerenderRoute in the theme).
  {
    file: "api/pets/default/a&b.md",
    path: `${RESERVED}.md`,
    page: RESERVED,
    body: "Project reserved file\n",
  },
  // Not at a Markdown address: the content page of the file a&b.md is
  // /aandb, as the content collection spells the name.
  { file: "a&b.md", path: "/a%26b.md", body: "Project ampersand file\n" },
];

// Pages whose Markdown the site serves, each starting with its title: a
// content page, an API page, and the content page that only looks like a
// public file's name.
const MARKDOWN_PAGES = ["/guide.md", "/api/pets.md", "/aandb.md"];

const PAGES = [
  { path: "/", text: "Welcome to the render check" },
  { path: "/guide", text: "A second page rendered by the server" },
  // The bibliography, which the server reads from the public files.
  { path: "/guide", text: "The TeXbook" },
  // The extracted API reference and the file it reads.
  { path: "/api/pets", text: "pets" },
  { path: "/docyard/pets.docs.json", text: "List pets" },
  // Each page named index shows its own item, not its parent's index.
  { path: TOP_INDEX, text: "Pets by rank." },
  { path: VERSION_NAMED_INDEX, text: "Items by rank." },
  { path: VERSION_INDEX, text: "Shop" },
];

function project(toml, manyPages = 0, below = "", unlistedHome = false) {
  const root = mkdtempSync(join(tmpdir(), "docyard-render-"));
  const put = (name, body) => {
    mkdirSync(dirname(join(root, name)), { recursive: true });
    writeFileSync(join(root, name), body);
  };
  put(
    "docyard.toml",
    `[site]\ntitle = "Render check"\nurl = "https://example.org${below}${below ? "/" : ""}"\nassets = "assets"\n\n[[api]]\nlanguage = "openapi"\nname = "pets"\nsrc = "pets.yaml"\n\n[[api]]\nlanguage = "openapi"\nname = "shop"\nsrc = "shop.yaml"\nversions = ["v*.*.*"]\n\n${toml}`,
  );
  const ok = '{ "200": { description: ok } }';
  put(
    "pets.yaml",
    `openapi: "3.0.0"\ninfo: { title: Pets, version: "1.0.0" }\ntags:\n  - { name: index, description: Pets by rank. }\n  - { name: pets.v1, description: Version one. }\npaths:\n  /pets:\n    get: { summary: List pets, responses: ${ok} }\n  /pets/all:\n    get: { operationId: "find pets<all>", summary: Find all pets, responses: ${ok} }\n  /pets/count:\n    get: { operationId: "count(pets)", summary: Count pets, responses: ${ok} }\n  /pets/total:\n    get: { operationId: "total$", summary: Total pets, responses: ${ok} }\n  /pets/index:\n    get: { operationId: index, summary: Index pets, responses: ${ok} }\n  /pets/both:\n    get: { operationId: "a&b", summary: Both pets, responses: ${ok} }\n  /pets/ratio:\n    get: { operationId: "ratio:pets", summary: Ratio of pets, responses: ${ok} }\n  /pets/sum:\n    get: { operationId: "sum.pets", summary: Sum of pets, responses: ${ok} }\n  /pets/top:\n    get: { tags: [index], operationId: top, summary: Top pets, responses: ${ok} }\n  /pets/v1:\n    get: { tags: [pets.v1], operationId: listV1, summary: List pets v1, responses: ${ok} }\n`,
  );
  // A versioned API takes its versions from the project's git tags.
  put(
    "shop.yaml",
    `openapi: "3.0.0"\ninfo: { title: Shop, version: "1.0.0" }\ntags:\n  - { name: index, description: Items by rank. }\npaths:\n  /items:\n    get: { operationId: items, summary: List items, responses: ${ok} }\n  /items/top:\n    get: { tags: [index], operationId: top, summary: Top items, responses: ${ok} }\n`,
  );
  for (let i = 1; i <= manyPages; i++) {
    const n = String(i).padStart(3, "0");
    put(`docs/many/p${n}.md`, `---\ntitle: Page ${n}\n---\n\nPage ${n}.\n`);
  }
  put(
    "docs/index.md",
    `---\ntitle: Home\n${unlistedHome ? "unlisted: true\n" : ""}---\n\nWelcome to the render check.\n`,
  );
  put(
    "docs/guide.md",
    "---\ntitle: Guide\n---\n\nA second page rendered by the server [@knuth1984].\n\n::bibliography\n::\n",
  );
  // Outside the navigation, so no page links to it.
  put(
    "docs/direct.md",
    "---\ntitle: Direct\nnavigation: false\n---\n\nReached only by its address.\n",
  );
  // Unlisted: served, but never in the sitemap.
  put(
    "docs/hidden.md",
    "---\ntitle: Hidden\nunlisted: true\n---\n\nAn unlisted page.\n",
  );
  for (const { file, body } of PROJECT_FILES) put(`assets/${file}`, body);
  put(
    "docs/clash.md",
    "---\ntitle: Clash\n---\n\nA page beside a project file.\n",
  );
  put(
    "docs/a&b.md",
    "---\ntitle: A and B\n---\n\nA page named with an ampersand.\n",
  );
  put(
    "assets/references.bib",
    "@book{knuth1984, author = {Donald E. Knuth}, title = {The TeXbook}, publisher = {Addison-Wesley}, year = {1984}}\n",
  );
  const git = (...args) => {
    const run = spawnSync(
      "git",
      ["-c", "user.name=e2e", "-c", "user.email=e2e@example.org", ...args],
      { cwd: root, encoding: "utf8" },
    );
    if (run.status !== 0) throw new Error(`git ${args[0]}: ${run.stderr}`);
  };
  git("init", "-q");
  git("add", "-A");
  git("commit", "-qm", "project");
  git("tag", "v1.0.0");
  // In CI the build is locked, so the project needs its lock.
  const locked = spawnSync(DOCYARD, ["lock", "--root", root], {
    encoding: "utf8",
  });
  if (locked.status !== 0) {
    throw new Error(
      `docyard lock failed (status=${locked.status}, signal=${locked.signal})\n${locked.stdout ?? ""}${locked.stderr ?? ""}${locked.error ?? ""}`,
    );
  }
  return root;
}

// What the sitemap must list in every mode, and what it must not. Every
// mode lists /direct, which nothing links to: a static build and a hybrid
// one on Cloudflare without D1 prerender every content page, and a server
// that renders pages on request lists them all. An API page is listed at the
// address its links use.
const SITEMAP_LISTED = [
  "/",
  "/guide",
  "/api/pets",
  "/direct",
  PARENTHESES,
  DOLLAR,
  COLON,
  RESERVED,
  ...INDEX_PAGES,
];
const SITEMAP_ABSENT = ["/hidden"];

// Whether a page carries a robots meta tag with noindex.
function noindex(html) {
  for (const tag of html.match(/<meta\b[^>]*>/g) ?? []) {
    if (!/\sname="robots"/.test(tag)) continue;
    const content = tag.match(/\scontent="([^"]*)"/);
    if (content && /\bnoindex\b/.test(content[1])) return true;
  }
  return false;
}

// The address in a page's og:image tag.
function socialImage(html) {
  for (const tag of html.match(/<meta\b[^>]*>/g) ?? []) {
    if (!/\sproperty="og:image"/.test(tag)) continue;
    const content = tag.match(/\scontent="([^"]*)"/);
    if (content) return content[1].replaceAll("&amp;", "&");
  }
  return null;
}

// The address in a page's canonical link.
function canonicalLink(html) {
  for (const tag of html.match(/<link\b[^>]*>/g) ?? []) {
    if (!/\srel="canonical"/.test(tag)) continue;
    const href = tag.match(/\shref="([^"]*)"/);
    if (href) return href[1].replaceAll("&amp;", "&");
  }
  return null;
}

// The width and height of a PNG, or null for anything else.
function pngSize(bytes) {
  const signature = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
  if (bytes.length < 24 || signature.some((b, i) => bytes[i] !== b)) {
    return null;
  }
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  return { width: view.getUint32(16), height: view.getUint32(20) };
}

async function fetchBytes(url) {
  try {
    const res = await fetch(url, { signal: AbortSignal.timeout(60_000) });
    return {
      status: res.status,
      type: res.headers.get("content-type") ?? "",
      bytes: new Uint8Array(await res.arrayBuffer()),
    };
  } catch (err) {
    return { status: 0, type: "", bytes: new Uint8Array(), error: String(err) };
  }
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function fetchPage(url) {
  try {
    const res = await fetch(url, { signal: AbortSignal.timeout(30_000) });
    return {
      status: res.status,
      type: res.headers.get("content-type") ?? "",
      body: await res.text(),
    };
  } catch (err) {
    return { status: 0, type: "", body: String(err) };
  }
}

// Whether a response came from a file: a static handler names the file's
// version (ETag) or its time (Last-Modified, all `docyard preview` gives a
// static build), while the renderer names Nuxt (X-Powered-By) and neither.
const fromFile = (headers) =>
  (headers.has("etag") || headers.has("last-modified")) &&
  !headers.has("x-powered-by");
const rendered = (headers) => headers.get("x-powered-by") === "Nuxt";

// A GET request whose Host header names another site.
function fetchForged(url, host) {
  return new Promise((resolve) => {
    const req = httpRequest(
      url,
      { headers: { host }, timeout: 60_000 },
      (res) => {
        let body = "";
        res.setEncoding("utf8");
        res.on("data", (chunk) => (body += chunk));
        res.on("end", () =>
          resolve({
            status: res.statusCode ?? 0,
            type: res.headers["content-type"] ?? "",
            body,
          }),
        );
      },
    );
    req.on("timeout", () => req.destroy(new Error("timed out")));
    req.on("error", (err) =>
      resolve({ status: 0, type: "", body: String(err) }),
    );
    req.end();
  });
}

async function fetchHeaders(url) {
  try {
    const res = await fetch(url, {
      redirect: "manual",
      signal: AbortSignal.timeout(30_000),
    });
    await res.arrayBuffer();
    return { status: res.status, headers: res.headers };
  } catch (err) {
    return { status: 0, headers: new Headers(), error: String(err) };
  }
}

async function check(
  name,
  {
    toml,
    socialImages = [],
    noSocialImages = [],
    manyPages = 0,
    below = "",
    fromFile: filePages = [],
    rendered: renderedPages = [],
    unlistedHome = false,
    plainNotFound = false,
    forgedHost = false,
    env = {},
    windowsNames = false,
  },
  port,
) {
  const root = project(toml, manyPages, below, unlistedHome);
  const log = join(root, "build.log");
  const built = spawnSync(DOCYARD, ["build", "--root", root], {
    env: { ...process.env, ...env },
    encoding: "utf8",
    maxBuffer: 256 * 1024 * 1024,
    timeout: 900_000,
  });
  writeFileSync(log, `${built.stdout ?? ""}${built.stderr ?? ""}`);
  if (built.status !== 0) {
    const tail = readFileSync(log, "utf8").split("\n").slice(-30).join("\n");
    return `build failed (status=${built.status}, signal=${built.signal}), log: ${log}\n${tail}`;
  }

  // Its own process group, so the server it starts stops with it.
  const server = spawn(
    DOCYARD,
    ["preview", "--root", root, "--port", String(port)],
    { detached: true, stdio: ["ignore", "pipe", "pipe"] },
  );
  let output = "";
  server.stdout.on("data", (d) => (output += d));
  server.stderr.on("data", (d) => (output += d));
  const exited = new Promise((resolve) => server.once("exit", resolve));
  let passed = false;
  try {
    // The case's paths are below the site's base path (`below`).
    const origin = `http://127.0.0.1:${port}`;
    const base = origin + below;
    const site = `https://example.org${below}`;
    let first = { status: 0 };
    for (let i = 0; i < 60 && first.status === 0; i++) {
      if (server.exitCode !== null) break;
      await sleep(1000);
      first = await fetchPage(`${base}/`);
    }
    // A server reads its public files from itself, never from the site a
    // request's Host header names, and what it keeps for later requests
    // comes from there too: these requests come first, and the pages below
    // must still show the bibliography.
    if (forgedHost) {
      const problems = [];
      for (const path of ["/guide", "/guide.md"]) {
        const res = await fetchForged(base + path, "attacker.invalid");
        if (res.status !== 200 || !res.body.includes("The TeXbook")) {
          const body = res.body.slice(0, 300).replace(/\s+/g, " ");
          problems.push(
            `GET ${path} with Host attacker.invalid: status ${res.status}, expected text The TeXbook\nresponse: ${body}`,
          );
        }
      }
      if (problems.length) {
        return `${problems.join("\n")}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
      }
    }
    for (const page of PAGES) {
      const res = await fetchPage(base + page.path);
      if (res.status !== 200 || !res.body.includes(page.text)) {
        // The start of the response says why a server answered with an error.
        const body = res.body.slice(0, 600).replace(/\s+/g, " ");
        return `GET ${page.path}: status ${res.status}, content type ${res.type || "none"}, expected text ${res.body.includes(page.text) ? "present" : "missing"}\nresponse: ${body}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
      }
    }
    const failure = (path, res, why) => {
      const body = res.body.slice(0, 600).replace(/\s+/g, " ");
      return `GET ${path}: status ${res.status}, content type ${res.type || "none"}, ${why}\nresponse: ${body}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
    };
    // Each page's Markdown, at its address plus ".md".
    for (const path of MARKDOWN_PAGES) {
      const res = await fetchPage(base + path);
      if (
        res.status !== 200 ||
        !res.type.startsWith("text/markdown") ||
        !res.body.startsWith("# ")
      ) {
        return failure(path, res, "expected Markdown starting with a title");
      }
    }
    // The bibliography, which the server reads from the public files.
    const guide = await fetchPage(`${base}/guide.md`);
    if (!guide.body.includes("The TeXbook")) {
      return failure("/guide.md", guide, "expected text The TeXbook");
    }
    // A Markdown address without a page. The theme's server answers in
    // plain text: a hybrid or ssr server on Node, and an ssr server on
    // Cloudflare with D1. A static host answers with its own 404 page, and
    // a Cloudflare hybrid site has no content database, so only the status
    // is checked there.
    const notFound = await fetchPage(`${base}/missing.md`);
    if (
      notFound.status !== 404 ||
      (plainNotFound && !notFound.type.startsWith("text/plain"))
    ) {
      return failure(
        "/missing.md",
        notFound,
        `expected status 404${plainNotFound ? " in plain text" : ""}`,
      );
    }
    // llms.txt links each page at the site's URL with its base path, and
    // each link leads to a page of the site.
    const llms = await fetchPage(`${base}/llms.txt`);
    if (llms.status !== 200 || !llms.body.includes(`](${site}/guide.md)`)) {
      return failure("/llms.txt", llms, `expected a link to ${site}/guide.md`);
    }
    for (const href of pageLinks(llms.body, true)) {
      if (!href.startsWith(`${site}/`)) {
        return failure("/llms.txt", llms, `links ${href} outside ${site}/`);
      }
      const path = href.slice(site.length).replace(/#.*$/, "");
      const res = await fetchPage(base + path);
      if (res.status !== 200) {
        return failure(path, res, `linked from llms.txt, expected status 200`);
      }
    }
    // The project's own files are served as they are.
    for (const { path, body } of PROJECT_FILES) {
      const res = await fetchPage(base + path);
      if (res.status !== 200 || res.body !== body) {
        return failure(
          path,
          res,
          `expected the project file ${JSON.stringify(body)}`,
        );
      }
    }
    // The build names each public file at a page's Markdown address, and no
    // other. A build runs Nuxt more than once, and the line may print in
    // each run, so the log is searched for it.
    const buildLog = readFileSync(log, "utf8");
    for (const { file, page: named } of PROJECT_FILES) {
      // A build that writes Windows file names has no page for a name with
      // "<" or ":", so a file there is at no page's Markdown address.
      const page =
        windowsNames && WINDOWS_CARDS.some(([p]) => p === named)
          ? undefined
          : named;
      const line = `public file ${file} is at the Markdown address of the page${page ? ` ${page}` : ""}`;
      if (buildLog.includes(line) !== (page !== undefined)) {
        return `build log ${page ? "lacks" : "has"} "${line}", log: ${log}`;
      }
    }
    // A link to an API item that no route can reach leads to its card on
    // its parent's page (which has the anchor) in the page's HTML, and to
    // the Markdown of that page in its Markdown, which has no anchors.
    {
      const html = await fetchPage(base + NO_ROUTE_PARENT);
      if (
        html.status !== 200 ||
        !html.body.includes(`href="${below}${NO_ROUTE_CARD}"`) ||
        !html.body.includes(`id="${NO_ROUTE_CARD.split("#")[1]}"`) ||
        html.body.includes(`href="${below}${NO_ROUTE_PAGE}"`)
      ) {
        return failure(
          NO_ROUTE_PARENT,
          html,
          `expected a link to ${below}${NO_ROUTE_CARD} and none to the page`,
        );
      }
      const path = `${NO_ROUTE_PARENT}.md`;
      const md = await fetchPage(base + path);
      const own = `${site}${NO_ROUTE_PARENT}.md`;
      if (
        md.status !== 200 ||
        !md.body.includes(`](${own})`) ||
        md.body.includes(`${NO_ROUTE_PAGE}.md`) ||
        md.body.includes("#m-")
      ) {
        return failure(path, md, `expected a link to ${own}`);
      }
      // A build that writes Windows file names links these items to cards.
      for (const [page, card] of WINDOWS_CARDS) {
        const linked = html.body.includes(
          `href="${below}${windowsNames ? card : page}"`,
        );
        const other = html.body.includes(
          `href="${below}${windowsNames ? page : card}"`,
        );
        const anchor = html.body.includes(`id="${card.split("#")[1]}"`);
        if (!linked || other || !anchor) {
          return failure(
            NO_ROUTE_PARENT,
            html,
            `expected a link to ${below}${windowsNames ? card : page}, its card's anchor, and no link to ${windowsNames ? page : card}`,
          );
        }
        if (windowsNames) {
          const gone = await fetchPage(base + page);
          if (gone.status !== 404) {
            return failure(page, gone, "expected status 404: no file");
          }
        }
      }
    }
    // A tag without a page: the API's index has a place for it and for its
    // operation, where links to them lead.
    {
      const html = await fetchPage(`${base}/api/pets`);
      const missing = [DOTTED_TAG, DOTTED_TAG_OPERATION].filter(
        (target) => !html.body.includes(`id="${target.split("#")[1]}"`),
      );
      if (html.status !== 200 || missing.length) {
        return failure(
          "/api/pets",
          html,
          `expected the ids of ${missing.join(", ")}`,
        );
      }
    }
    // A server sends a request for the page of an item that no route can
    // reach, and for its Markdown, where links to the item lead.
    if (!/mode = "static"/.test(toml)) {
      for (const [path, want] of [
        [NO_ROUTE_PAGE, `${below}${NO_ROUTE_CARD}`],
        [`${NO_ROUTE_PAGE}.md`, `${below}${NO_ROUTE_PARENT}.md`],
      ]) {
        const res = await fetchHeaders(base + path);
        const location = res.headers.get("location") ?? "";
        if (
          res.status !== 301 ||
          location.replace(/^https?:\/\/[^/]+/, "") !== want
        ) {
          return `GET ${path}: status ${res.status}, location ${location || "none"}, expected 301 to ${want}${res.error ? ` (${res.error})` : ""}`;
        }
      }
    }
    // Every link of a static build leads to a file and a place in it.
    if (/mode = "static"/.test(toml)) {
      const dist = join(root, "dist");
      if (!existsSync(join(dist, "index.html"))) {
        return `no static output at ${dist}`;
      }
      const { broken, checked } = brokenLinks(dist);
      if (!checked || broken.length) {
        return `links that lead to no file or place of the build (${broken.length} of ${checked}):\n${broken.slice(0, 20).join("\n")}`;
      }
      // Each page links its Markdown at the site's URL, and no Markdown
      // file is an HTML page.
      const problems = markdownPageProblems(dist, {
        base: `${below}/`,
        origin: "https://example.org",
      });
      if (problems.length) {
        return `Markdown pages with problems (${problems.length}):\n${problems.slice(0, 20).join("\n")}`;
      }
    }
    // A page named index and the index next to it are two pages, each
    // answered at its own address with its own canonical link.
    for (const path of INDEX_PAGES) {
      const res = await fetchPage(base + path);
      const canonical = res.status === 200 ? canonicalLink(res.body) : null;
      if (canonical !== site + path) {
        return failure(
          path,
          res,
          `canonical link is ${canonical ?? "missing"}`,
        );
      }
    }
    // An unlisted page is served, with a robots noindex tag, and left out
    // of the sitemap; a listed page has no such tag.
    const unlisted = unlistedHome ? [...SITEMAP_ABSENT, "/"] : SITEMAP_ABSENT;
    for (const path of ["/hidden", "/", "/guide"]) {
      const res = await fetchPage(base + path);
      const want = unlisted.includes(path);
      if (res.status !== 200 || noindex(res.body) !== want) {
        return failure(
          path,
          res,
          `expected status 200 and ${want ? "a" : "no"} robots noindex tag`,
        );
      }
    }
    const sitemap = await fetchPage(`${base}/sitemap.xml`);
    if (sitemap.status !== 200) {
      return failure("/sitemap.xml", sitemap, "expected status 200");
    }
    const wanted = windowsNames
      ? SITEMAP_LISTED.filter((path) => path !== COLON)
      : SITEMAP_LISTED;
    const missing = wanted
      .filter((path) => !unlisted.includes(path))
      .map((path) => `<loc>${site}${path}</loc>`)
      .filter((loc) => !sitemap.body.includes(loc));
    if (missing.length) {
      return failure("/sitemap.xml", sitemap, `missing ${missing.join(", ")}`);
    }
    // The home page at the root of the host is the origin itself, with or
    // without its slash.
    const locs = (path) =>
      path === "/"
        ? [`<loc>${site}</loc>`, `<loc>${site}/</loc>`]
        : [`<loc>${site}${path}</loc>`];
    const listed = unlisted.filter((path) =>
      locs(path).some((loc) => sitemap.body.includes(loc)),
    );
    if (listed.length) {
      return failure(
        "/sitemap.xml",
        sitemap,
        `lists unlisted ${listed.join(", ")}`,
      );
    }
    // The Markdown of a page and the LLM files are served, but are no pages,
    // and no build has the page of an item that no route can reach.
    const notPages = [
      "/guide.md",
      "/hidden.md",
      "/llms.txt",
      "/llms-full.txt",
      NO_ROUTE_PAGE,
      ...(windowsNames ? [COLON, ESCAPED] : []),
    ];
    const filesListed = notPages.filter((path) =>
      locs(path).some((loc) => sitemap.body.includes(loc)),
    );
    if (filesListed.length) {
      return failure(
        "/sitemap.xml",
        sitemap,
        `lists addresses that are no pages: ${filesListed.join(", ")}`,
      );
    }
    // A crawler reads robots.txt only at the root of a host, so a site below
    // a path has none.
    const robots = below ? null : await fetchPage(`${base}/robots.txt`);
    if (
      robots &&
      (robots.status !== 200 ||
        !robots.body.includes("Sitemap: https://example.org/sitemap.xml"))
    ) {
      return failure("/robots.txt", robots, "expected the Sitemap line");
    }
    const head = (res) =>
      [...res.headers]
        .filter(([key]) =>
          /^(etag|x-powered-by|location|content-type)$/.test(key),
        )
        .map(([key, value]) => `${key}: ${value}`)
        .join(", ") || "none";
    for (const path of filePages) {
      const res = await fetchHeaders(base + path);
      // A static host may answer "<path>/" with a redirect to "<path>" for a
      // page whose address has no slash; the address redirected to must then
      // come from a file. A page's own address, spelled as its links spell
      // it, is answered without a redirect.
      const location = res.headers.get("location");
      const slashless =
        path.endsWith("/") && path !== "/" && !INDEX_PAGES.includes(path)
          ? below + path.slice(0, -1)
          : null;
      const redirectedTo =
        (res.status === 307 || res.status === 308) && location !== null
          ? new URL(location, base)
          : null;
      const redirected =
        redirectedTo !== null &&
        slashless !== null &&
        redirectedTo.pathname === slashless;
      const answer = redirected ? await fetchHeaders(redirectedTo.href) : res;
      if (answer.status !== 200 || !fromFile(answer.headers)) {
        const what = redirected ? `${path} redirected to ${location}` : path;
        return `GET ${what}: status ${answer.status}, expected the prerendered file; headers ${head(answer)}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
      }
    }
    for (const path of renderedPages) {
      const res = await fetchHeaders(base + path);
      if (res.status !== 200 || !rendered(res.headers)) {
        return `GET ${path}: status ${res.status}, expected a page rendered on request; headers ${head(res)}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
      }
    }
    for (const path of socialImages) {
      const page = await fetchPage(base + path);
      const image = page.status === 200 ? socialImage(page.body) : null;
      if (!image?.startsWith("https://example.org/")) {
        return failure(path, page, `og:image is ${image ?? "missing"}`);
      }
      const imagePath = image.slice("https://example.org".length);
      const res = await fetchBytes(origin + imagePath);
      const size = pngSize(res.bytes);
      if (
        res.status !== 200 ||
        !res.type.startsWith("image/png") ||
        size?.width !== 1200 ||
        size?.height !== 600
      ) {
        const what = size ? `${size.width}x${size.height} PNG` : "not a PNG";
        const error = res.error ? `, ${res.error}` : "";
        return `GET ${imagePath} (og:image of ${path}): status ${res.status}, ${res.type || "no type"}, ${what}${error}\nserver output:\n${output.split("\n").slice(-30).join("\n")}`;
      }
    }
    for (const path of noSocialImages) {
      const page = await fetchPage(base + path);
      const image = socialImage(page.body);
      if (page.status !== 200 || image !== null) {
        return failure(path, page, `expected no og:image, found ${image}`);
      }
    }
    passed = true;
    return null;
  } finally {
    stop(server, "SIGTERM");
    await Promise.race([exited, sleep(10_000)]);
    stop(server, "SIGKILL");
    // A failed case keeps its project for inspection.
    if (passed) remove(root);
  }
}

// Signals the server's whole process group.
function stop(server, signal) {
  try {
    process.kill(-server.pid, signal);
  } catch {
    // already gone
  }
}

// The server's runtime writes into the project until it is gone, so deleting
// is retried, and failing to clean up does not fail the case.
function remove(dir) {
  try {
    rmSync(dir, {
      recursive: true,
      force: true,
      maxRetries: 10,
      retryDelay: 300,
    });
  } catch (err) {
    console.warn(`could not remove ${dir}: ${err.message}`);
  }
}

// A project file whose name holds a "%" fails the build before Nuxt runs,
// since hosts disagree on its address: a static host serves "a%24.md" at
// "/a%2524.md", Nitro's server at "/a%24.md", the address of "a$.md". Each
// invocation checks it, as it takes a second.
function percentNameRejected() {
  const root = project(render("static", "node"));
  const name = "api/pets/default/total%24.md";
  mkdirSync(dirname(join(root, "assets", name)), { recursive: true });
  writeFileSync(join(root, "assets", name), "Project file\n");
  const built = spawnSync(DOCYARD, ["build", "--root", root], {
    encoding: "utf8",
    timeout: 120_000,
  });
  const out = `${built.stdout ?? ""}${built.stderr ?? ""}`;
  const want = `site.assets: the file assets/${name} has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`;
  if (built.status === 0 || !out.includes(want)) {
    return `docyard build ${built.status === 0 ? "succeeded" : "failed"} without the error "${want}", project: ${root}\n${out.split("\n").slice(-20).join("\n")}`;
  }
  remove(root);
  return null;
}

const only = (process.env.ONLY ?? "").split(",").filter(Boolean);
// A misspelled name must not pass by running nothing.
const unknown = only.filter((name) => !(name in CASES));
if (unknown.length) {
  console.error(`unknown cases: ${unknown.join(", ")}`);
  process.exit(1);
}
let failed = false;
const percent = percentNameRejected();
if (percent) {
  failed = true;
  console.error(`[percent-names] FAIL: ${percent}`);
} else {
  console.log("[percent-names] OK");
}
let port = Number(process.env.PORT) || 4600;
for (const [name, c] of Object.entries(CASES)) {
  if (only.length && !only.includes(name)) continue;
  console.log(`[${name}] building and serving...`);
  const problem = await check(name, c, port++);
  if (problem) {
    failed = true;
    console.error(`[${name}] FAIL: ${problem}`);
  } else {
    console.log(`[${name}] OK`);
  }
}
process.exit(failed ? 1 : 0);
