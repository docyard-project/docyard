// Builds a family of sites as CI would: a root, whose repository a bare clone
// serves as the remote, and a member that names that clone. Both are locked
// and built with CI=true, and the built files are checked for what the root
// publishes for its family and what the member shows of it.
//
//   DOCYARD_BIN   the docyard binary (default "docyard" on PATH)
//   PORT          the port of the family's origin, http://127.0.0.1:<PORT>
//                 (default: a free port). The sites are built for that
//                 origin, so a server on it can serve both builds.
//   KEEP          when set, keeps the temporary directory after a pass
//   CHROME_BIN    the Chromium or Chrome binary of the browser check
//                 (default "chromium"). Without one the check is skipped
//                 with a line saying so, unless CI is set: then it fails.
//
// The temporary directory is made in the system's (TMPDIR) and holds the
// source cache (XDG_CACHE_HOME), so on Linux, where Docyard reads
// XDG_CACHE_HOME, the user's cache is not touched. Git runs without the
// user's and the system's git configuration. A failed build keeps the
// directory and prints its path.
// Then both builds are served as one origin, with a site added to the root's
// sites.json, and a headless browser loads the member's page: its bar and its
// opened menu must show the added site, which only the refresh from the
// root's file can have put there. buildFamily, checkFamily, and
// checkRefresh are exported.
// No npm dependencies; plain Node ESM.

import { spawn, spawnSync } from "node:child_process";
import {
  cpSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { createServer as createHttpServer } from "node:http";
import { tmpdir } from "node:os";
import { dirname, extname, join, normalize } from "node:path";
import { pathToFileURL } from "node:url";
import { isDeepStrictEqual } from "node:util";

const DOCYARD = process.env.DOCYARD_BIN || "docyard";
const CHROME = process.env.CHROME_BIN || "chromium";

// The bar's mark, distinct from any other text of the pages.
export const MARK = "E2E-FAMILY";
// The paragraph after the cards on both landing pages: the cards are what
// lies between the component's grid and it.
const AFTER_CARDS = "After the cards of the family.";

// The members, as the root's [[family.sites]] lists them. One is the member
// built here. Two publishes neither a sitemap nor an llms.txt and has
// neither description nor icon. Three is written without its trailing
// slash, which every link keeps and the sitemap index adds before
// sitemap.xml.
export function members(origin) {
  return [
    {
      label: "One",
      url: `${origin}/one/`,
      description: "The member built here.",
      icon: "i-lucide-braces",
    },
    { label: "Two", url: `${origin}/two/`, sitemap: false, llms: false },
    {
      label: "Three",
      url: `${origin}/three`,
      description: "Written without its trailing slash.",
    },
  ];
}

const quote = (s) => JSON.stringify(s);

function rootToml(origin) {
  const sites = members(origin).map((m) =>
    [
      "[[family.sites]]",
      `label = ${quote(m.label)}`,
      `url = ${quote(m.url)}`,
      m.description && `description = ${quote(m.description)}`,
      m.icon && `icon = ${quote(m.icon)}`,
      m.sitemap === false && "sitemap = false",
      m.llms === false && "llms = false",
    ]
      .filter(Boolean)
      .join("\n"),
  );
  return [
    "[site]",
    'title = "Family root"',
    `url = ${quote(`${origin}/`)}`,
    'content = "content"',
    "",
    "[family]",
    "switcher = true",
    "",
    "[family.bar]",
    `mark = ${quote(MARK)}`,
    'label = "sites"',
    'links = [{ label = "Elsewhere", to = "https://example.org/" }]',
    "sites = true",
    "",
    sites.join("\n\n"),
    "",
  ].join("\n");
}

function memberToml(origin, remote) {
  return [
    "[site]",
    'title = "One"',
    `url = ${quote(`${origin}/one/`)}`,
    'content = "content"',
    "",
    "[family]",
    `root = ${quote(`git+${pathToFileURL(remote).href}`)}`,
    "",
  ].join("\n");
}

function landing(title) {
  return `---\ntitle: ${title}\n---\n\nThe sites of the family.\n\n::docyard-family-sites\n::\n\n${AFTER_CARDS}\n`;
}

function put(dir, name, body) {
  mkdirSync(dirname(join(dir, name)), { recursive: true });
  writeFileSync(join(dir, name), body);
}

function run(command, args, options) {
  const done = spawnSync(command, args, {
    encoding: "utf8",
    maxBuffer: 256 * 1024 * 1024,
    ...options,
  });
  if (done.status !== 0) {
    const out = `${done.stdout ?? ""}${done.stderr ?? ""}${done.error ?? ""}`;
    throw new Error(
      `${command} ${args.join(" ")} failed (status=${done.status}, signal=${done.signal})\n${out.split("\n").slice(-40).join("\n")}`,
    );
  }
  return done;
}

// Git without the user's and the system's configuration, so a setting such
// as commit.gpgsign or core.hooksPath on the machine does not change the
// commits.
function git(cwd, ...args) {
  run(
    "git",
    ["-c", "user.name=e2e", "-c", "user.email=e2e@example.org", ...args],
    {
      cwd,
      env: {
        ...process.env,
        GIT_CONFIG_GLOBAL: "/dev/null",
        GIT_CONFIG_NOSYSTEM: "1",
      },
    },
  );
}

// Writes, locks, and builds the root and the member for the origin
// http://127.0.0.1:<port>, in a new temporary directory. The root is locked
// and committed, and its bare clone made, before the member locks against
// it. Returns the origin and the directories; root.dist is served at the
// origin, member.dist at <origin>/one/. On a failure the error's dir is the
// temporary directory, which is kept.
export function buildFamily(port, log = console.log) {
  const dir = mkdtempSync(join(tmpdir(), "docyard-family-"));
  try {
    return writeAndBuild(dir, port, log);
  } catch (err) {
    err.dir = dir;
    throw err;
  }
}

function writeAndBuild(dir, port, log) {
  const origin = `http://127.0.0.1:${port}`;
  const env = {
    ...process.env,
    CI: "true",
    XDG_CACHE_HOME: join(dir, "cache"),
  };
  const docyard = (verb, root) =>
    run(DOCYARD, [verb, "--root", root], { env, timeout: 900_000 });

  const root = join(dir, "root");
  const remote = join(dir, "root.git");
  put(root, "docyard.toml", rootToml(origin));
  put(root, "content/index.md", landing("Family root"));
  put(root, ".gitignore", "dist/\n.docyard/\n");
  git(root, "init", "-q");
  log("family: locking the root");
  docyard("lock", root);
  git(root, "add", "-A");
  git(root, "commit", "-qm", "root");
  git(dir, "clone", "-q", "--bare", root, remote);

  const member = join(dir, "one");
  put(member, "docyard.toml", memberToml(origin, remote));
  put(member, "content/index.md", landing("One"));
  put(member, ".gitignore", "dist/\n.docyard/\n");
  git(member, "init", "-q");
  log("family: locking the member");
  docyard("lock", member);
  git(member, "add", "-A");
  git(member, "commit", "-qm", "member");

  log("family: building the root");
  docyard("build", root);
  log("family: building the member");
  const built = docyard("build", member);
  return {
    dir,
    origin,
    root: { dir: root, dist: join(root, "dist") },
    member: {
      dir: member,
      dist: join(member, "dist"),
      log: `${built.stdout}${built.stderr}`,
    },
  };
}

// The pages the build log lists both at their route and at their route with
// the base path before it, so rendered twice; null when the log lists no
// page. Files (.md, .json) are not pages.
export function renderedTwice(log, base) {
  const routes = new Set(
    [...log.matchAll(/├─ (\/[^\s?]*) \(\d+ms\)/g)]
      .map((m) => m[1])
      .filter((route) => !/\.[a-z0-9]+$/.test(route)),
  );
  if (routes.size === 0) return null;
  return [...routes].filter(
    (route) =>
      !route.startsWith(base) &&
      routes.has(route === "/" ? base : `${base}${route.slice(1)}`),
  );
}

// The icons a page shows without the CSS that draws them, which a reader's
// browser would have to fetch.
export function iconsWithoutCss(html) {
  const drawn = new Set(
    [...html.matchAll(/\.i-([a-z0-9-]+\\:[a-z0-9-]+)\)?\{/g)].map((m) =>
      m[1].replace("\\", ""),
    ),
  );
  const shown = [
    ...html.matchAll(/class="iconify i-([a-z0-9-]+:[a-z0-9-]+)/g),
  ].map((m) => m[1]);
  return [...new Set(shown)].filter((name) => !drawn.has(name));
}

// The text between the first match of start and the next match of end
// after it, or "" when either is missing.
function slice(text, start, end) {
  const from = text.indexOf(start);
  if (from < 0) return "";
  const to = text.indexOf(end, from);
  return to < 0 ? "" : text.slice(from, to);
}

const hrefs = (html) =>
  [...html.matchAll(/\shref="([^"]*)"/g)].map((m) =>
    m[1].replace(/&amp;/g, "&"),
  );
const locs = (xml) =>
  [...xml.matchAll(/<loc>([^<]*)<\/loc>/g)].map((m) => m[1]);

// Every condition the builds fail, as messages; empty when all hold.
export function checkFamily({ origin, root, member }) {
  const problems = [];
  const fail = (message) => problems.push(message);
  const read = (dist, name) => {
    const file = join(dist, name);
    if (!existsSync(file)) {
      fail(`${file} does not exist`);
      return "";
    }
    return readFileSync(file, "utf8");
  };
  const sites = members(origin);
  const published = (key) => sites.filter((m) => m[key] !== false);
  const withSlash = (url) => (url.endsWith("/") ? url : `${url}/`);

  // sites.json: the root, then each member, at the address as written.
  const json = read(root.dist, "sites.json");
  if (json) {
    let data;
    try {
      data = JSON.parse(json);
    } catch (err) {
      fail(`root sites.json does not parse: ${err.message}`);
    }
    if (data) {
      if (data.version !== 1)
        fail(`root sites.json: version ${data.version}, want 1`);
      const want = [`${origin}/`, ...sites.map((m) => m.url)];
      const got = (data.sites ?? []).map((s) => s.to);
      if (JSON.stringify(got) !== JSON.stringify(want)) {
        fail(
          `root sites.json: sites ${JSON.stringify(got)}, want ${want.length} sites at ${JSON.stringify(want)}`,
        );
      }
      const links = (data.network?.links ?? []).map((l) => l.to);
      for (const m of sites) {
        if (!links.includes(m.url)) {
          fail(
            `root sites.json: the bar's links ${JSON.stringify(links)} do not hold ${m.url}`,
          );
        }
      }
    }
  }

  // The sitemap index: the root's sitemap, then each member that publishes
  // one, with a slash added to an address written without it.
  const index = locs(read(root.dist, "sitemap.xml"));
  const wantIndex = [
    `${origin}/sitemap_pages.xml`,
    ...published("sitemap").map((m) => `${withSlash(m.url)}sitemap.xml`),
  ];
  if (JSON.stringify(index) !== JSON.stringify(wantIndex)) {
    fail(
      `root sitemap.xml names ${JSON.stringify(index)}, want ${JSON.stringify(wantIndex)}`,
    );
  }
  if (index.some((loc) => loc.includes("/two/"))) {
    fail("root sitemap.xml names /two/, whose entry sets sitemap = false");
  }

  const robots = read(root.dist, "robots.txt");
  if (
    robots &&
    !robots
      .split("\n")
      .some((l) => l.trim() === `Sitemap: ${origin}/sitemap.xml`)
  ) {
    fail(`root robots.txt does not name ${origin}/sitemap.xml:\n${robots}`);
  }

  // The root's own sitemap lists its own pages only.
  const rootLocs = locs(read(root.dist, "sitemap_pages.xml"));
  if (rootLocs.length === 0) fail("root sitemap_pages.xml lists no page");
  for (const loc of rootLocs) {
    if (sites.some((m) => loc.startsWith(withSlash(m.url)))) {
      fail(`root sitemap_pages.xml lists ${loc}, a member's page`);
    }
  }

  // The member's pages link to each other below its base path; the build
  // renders each page once all the same.
  const twice = renderedTwice(member.log, "/one/");
  if (twice === null) fail("the member's build log lists no page");
  else if (twice.length)
    fail(`the member's build renders pages twice: ${twice.join(", ")}`);

  // Every page carries its icons.
  for (const [name, { dist }] of Object.entries({ root, member })) {
    for (const file of readdirSync(dist, { recursive: true })) {
      if (!file.endsWith(".html")) continue;
      const missing = iconsWithoutCss(read(dist, file));
      if (missing.length)
        fail(`${name} ${file} lacks the CSS of ${missing.join(", ")}`);
    }
  }

  // The member's sitemap lists its own pages, below its address.
  const memberLocs = locs(read(member.dist, "sitemap.xml"));
  if (memberLocs.length === 0) fail("member sitemap.xml lists no page");
  for (const loc of memberLocs) {
    if (!loc.startsWith(`${origin}/one/`)) {
      fail(`member sitemap.xml lists ${loc}, not below ${origin}/one/`);
    }
  }
  for (const name of ["sites.json", "sitemap_pages.xml"]) {
    if (existsSync(join(member.dist, name)))
      fail(`member writes ${name}, which only a root writes`);
  }

  // llms.txt: the members that publish one, under "Family sites".
  const llms = read(root.dist, "llms.txt");
  const family = llms.split(/^## Family sites$/m)[1];
  if (family === undefined) {
    fail(`root llms.txt has no "## Family sites" section:\n${llms}`);
  } else {
    const section = family.split(/^## /m)[0];
    for (const m of sites) {
      const line = `[${m.label}](${withSlash(m.url)}llms.txt)`;
      const listed = section.includes(line);
      if (m.llms === false && section.includes(`${m.url}llms.txt`)) {
        fail(
          `root llms.txt links ${m.url}llms.txt, whose entry sets llms = false`,
        );
      } else if (m.llms !== false && !listed) {
        fail(
          `root llms.txt does not link ${line} under "## Family sites":\n${section}`,
        );
      }
    }
  }

  // The bar: the mark on both sites, and each member at the address as
  // written.
  for (const [name, dist] of [
    ["root", root.dist],
    ["member", member.dist],
  ]) {
    const html = read(dist, "index.html");
    const bar = slice(html, 'class="dy-network"', "</nav>");
    if (!bar) {
      fail(
        `${name} index.html has no family bar (class dy-network with its links)`,
      );
      continue;
    }
    const mark = bar
      .match(/class="dy-network-mark"[^>]*>([^<]*)</)?.[1]
      ?.trim();
    if (mark !== MARK)
      fail(
        `${name} index.html: the bar's mark is ${quote(mark)}, want ${quote(MARK)}`,
      );
    const links = hrefs(bar);
    for (const m of sites) {
      if (!links.includes(m.url)) {
        fail(
          `${name} index.html: the bar links ${JSON.stringify(links)}, without ${m.url}`,
        );
      }
    }
  }

  // The cards: one per member, in order, each linking to its address and
  // showing its label, also without a description or an icon. A member's
  // landing page shows the same cards, its own among them.
  for (const [name, dist] of [
    ["root", root.dist],
    ["member", member.dist],
  ]) {
    const html = read(dist, "index.html");
    const cards = slice(html, "dy-family-sites", AFTER_CARDS);
    if (!cards) {
      fail(
        `${name} index.html has no cards (class dy-family-sites before ${quote(AFTER_CARDS)})`,
      );
      continue;
    }
    const links = hrefs(cards);
    const want = sites.map((m) => m.url);
    if (JSON.stringify(links) !== JSON.stringify(want)) {
      fail(
        `${name} index.html: the cards link ${JSON.stringify(links)}, want ${JSON.stringify(want)}`,
      );
    }
    for (const m of sites) {
      if (!cards.includes(`>${m.label}<`))
        fail(`${name} index.html: no card shows ${quote(m.label)}`);
      if (m.description && !cards.includes(m.description)) {
        fail(
          `${name} index.html: the card of ${m.label} does not show its description`,
        );
      }
    }
  }

  // The landing pages' Markdown lists the same sites.
  for (const [name, dist] of [
    ["root", root.dist],
    ["member", member.dist],
  ]) {
    const md = read(dist, "index.md");
    for (const m of sites) {
      const line = `- [${m.label}](${m.url})${m.description ? `: ${m.description}` : ""}\n`;
      if (!md.includes(line))
        fail(`${name} index.md does not hold ${quote(line.trim())}:\n${md}`);
    }
  }
  return problems;
}

const CONTENT_TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".mjs": "text/javascript",
  ".css": "text/css",
  ".json": "application/json",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".woff2": "font/woff2",
  ".xml": "application/xml",
  ".txt": "text/plain; charset=utf-8",
  ".md": "text/markdown; charset=utf-8",
};

// Serves a directory of built files: index.html for a directory,
// <path>.html for a path without an extension, as the static hosts do.
// A path that is not valid percent-encoding gets a 400. The directory is
// server.dir, which may be set after the server listens: until then every
// request gets a 503, so the port can be held before the builds bake it in.
export function serve(dir, port) {
  const server = createHttpServer((req, res) => {
    if (!server.dir) {
      res.writeHead(503).end("not built yet");
      return;
    }
    let path;
    try {
      path = decodeURIComponent(new URL(req.url, "http://x").pathname);
    } catch {
      res.writeHead(400).end("bad request");
      return;
    }
    const base = join(server.dir, normalize(path).replace(/^(\.\.[/\\])+/, ""));
    const file = [base, join(base, "index.html"), `${base}.html`].find(
      (f) => existsSync(f) && statSync(f).isFile(),
    );
    if (!file) {
      res.writeHead(404).end("not found");
      return;
    }
    res.writeHead(200, {
      "content-type":
        CONTENT_TYPES[extname(file)] ?? "application/octet-stream",
    });
    res.end(readFileSync(file));
  });
  server.dir = dir;
  return new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(port, "127.0.0.1", () => resolve(server));
  });
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// What to do when the browser check has no browser to run: fail when CI is
// set, where a skipped check would go unseen, and otherwise skip it.
export function withoutBrowser(chrome, env = process.env) {
  return env.CI
    ? { problem: `${chrome} is not installed (CI is set)` }
    : { skipped: "family: browser check skipped" };
}

// Starts the browser in a process group of its own, so that its helper
// processes can be ended with it.
function launch(chrome, args, stdio) {
  return spawn(
    chrome,
    ["--headless=new", "--disable-gpu", "--no-sandbox", "--incognito", ...args],
    { stdio, detached: true },
  );
}

// Ends the browser and every process it started. Where no process group can
// be signaled (the group is gone already, or the platform has none), it ends
// the browser's own process.
export function endGroup(child) {
  if (child.pid === undefined) return;
  try {
    process.kill(-child.pid, "SIGKILL");
  } catch {
    try {
      child.kill("SIGKILL");
    } catch {
      // The process is gone already.
    }
  }
}

// The DOM of the page at url after a headless Chromium has loaded it and
// run it for ten seconds of virtual time; null when there is no such
// program. Fails when the browser exits with an error or runs past
// timeoutMs.
export function dumpDom(
  url,
  profile,
  { chrome = CHROME, timeoutMs = 120_000 } = {},
) {
  return new Promise((resolve, reject) => {
    const child = launch(
      chrome,
      [
        `--user-data-dir=${profile}`,
        "--virtual-time-budget=10000",
        "--dump-dom",
        url,
      ],
      ["ignore", "pipe", "pipe"],
    );
    let out = "";
    let err = "";
    let late = false;
    child.stdout.on("data", (chunk) => (out += chunk));
    child.stderr.on("data", (chunk) => (err += chunk));
    const timer = setTimeout(() => {
      late = true;
      endGroup(child);
    }, timeoutMs);
    child.on("error", (e) => {
      clearTimeout(timer);
      if (e.code === "ENOENT") resolve(null);
      else reject(e);
    });
    child.on("close", (code, signal) => {
      clearTimeout(timer);
      endGroup(child);
      if (code === 0 && !late) resolve(out);
      else if (late)
        reject(new Error(`${chrome} did not finish within ${timeoutMs} ms`));
      else {
        const tail = err.split("\n").slice(-20).join("\n");
        reject(
          new Error(
            `${chrome} failed (status=${code}, signal=${signal})\n${tail}`,
          ),
        );
      }
    });
  });
}

// Runs session(send) against a headless browser driven over the DevTools
// protocol, where send(method, params, sessionId) resolves with the reply.
// The whole session, the browser's start included, may take timeoutMs; it
// fails then, and when the browser's socket closes or fails, and in each
// case the browser and its processes are ended. Returns what session
// returns; null when there is no such program.
export async function inBrowser(
  profile,
  session,
  { chrome = CHROME, timeoutMs = 120_000 } = {},
) {
  const child = launch(
    chrome,
    ["--remote-debugging-port=0", `--user-data-dir=${profile}`, "about:blank"],
    "ignore",
  );
  const spawned = new Promise((resolve) => child.on("error", resolve));
  let over = false;
  let ws;
  let timer;
  // Fails every call of the session from now on; set once the socket is open.
  let lose = () => {};
  const limit = new Promise((_, reject) => {
    timer = setTimeout(
      () =>
        reject(new Error(`${chrome} did not finish within ${timeoutMs} ms`)),
      timeoutMs,
    );
  });
  const run = async () => {
    // The browser writes its port and the path of its socket to this file.
    const active = join(profile, "DevToolsActivePort");
    let port;
    let path;
    while (!over) {
      if (existsSync(active)) {
        [port, path] = readFileSync(active, "utf8").split("\n");
        if (path) break;
      }
      const failed = await Promise.race([spawned, sleep(100)]);
      if (failed?.code === "ENOENT") return null;
      if (failed) throw failed;
      if (child.exitCode !== null)
        throw new Error(`${chrome} exited before it opened a DevTools port`);
    }
    ws = new WebSocket(`ws://127.0.0.1:${port}${path}`);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener(
        "error",
        () => reject(new Error(`could not connect to ${chrome}'s DevTools`)),
        { once: true },
      );
    });
    let id = 0;
    let lost = "";
    const pending = new Map();
    // The error says the session cannot go on, so that a polling loop does
    // not take it for a passing failure.
    const failure = () => Object.assign(new Error(lost), { lost: true });
    lose = (why) => {
      lost ||= why;
      for (const call of pending.values()) call.reject(failure());
      pending.clear();
    };
    ws.addEventListener("close", () =>
      lose(`${chrome} closed its DevTools socket`),
    );
    ws.addEventListener("error", () =>
      lose(`${chrome}'s DevTools socket failed`),
    );
    ws.addEventListener("message", ({ data }) => {
      const msg = JSON.parse(data);
      const call = pending.get(msg.id);
      if (!call) return;
      pending.delete(msg.id);
      if (msg.error) call.reject(new Error(JSON.stringify(msg.error)));
      else call.resolve(msg.result);
    });
    const send = (method, params = {}, sessionId) =>
      new Promise((resolve, reject) => {
        if (lost) return reject(failure());
        pending.set(++id, { resolve, reject });
        ws.send(JSON.stringify({ id, method, params, sessionId }));
      });
    return session(send);
  };
  try {
    return await Promise.race([limit, run()]);
  } finally {
    over = true;
    clearTimeout(timer);
    // The socket's close event may never come, so the session's calls fail
    // here: a loop that polls through send ends with the session.
    lose(`${chrome}'s session ended`);
    try {
      ws?.close();
    } catch {
      // Closed already.
    }
    endGroup(child);
  }
}

// What is wrong with the links the live bar shows (as {text, to}) against
// the file's links ({label, to}): both the text and the target of each, in
// the file's order. Empty when they agree.
export function barLinksProblem(shown, links) {
  const want = links.map(({ label, to }) => ({ text: label, to }));
  const got = shown?.map(({ text, to }) => ({ text, to }));
  if (isDeepStrictEqual(got, want)) return "";
  return `the member's bar links ${got ? JSON.stringify(got) : "never included Four"} after loading, want ${JSON.stringify(want)}`;
}

// What the member's page shows once it has loaded in a browser session: the
// bar's links, and the entries of the site menu after a click on its button
// (as an array of {text, to}). A field is null when it did not appear within
// thirty seconds. Page values are made into text inside the page: a reactive
// object does not cross the protocol.
export function shownByPage(url) {
  return async (send) => {
    const { targetId } = await send("Target.createTarget", {
      url: "about:blank",
    });
    const { sessionId } = await send("Target.attachToTarget", {
      targetId,
      flatten: true,
    });
    const page = (method, params) => send(method, params, sessionId);
    await page("Page.navigate", { url });
    const evaluate = async (expression) =>
      (await page("Runtime.evaluate", { expression, returnByValue: true }))
        .result?.value;
    // The value of expression once it is truthy, or null after thirty seconds.
    const until = async (expression) => {
      for (const end = Date.now() + 30_000; Date.now() < end; ) {
        // A failure of the page, such as a context replaced by a navigation,
        // is tried again; one of the session ends the loop.
        const value = await evaluate(expression).catch((err) => {
          if (err.lost) throw err;
          return null;
        });
        if (value) return JSON.parse(value);
        await sleep(250);
      }
      return null;
    };
    // The bar is there once its links are; it shows the refresh once they
    // include the one the root added.
    const links = await until(`(() => {
      const found = [...document.querySelectorAll(".dy-network-link")].map(
        (a) => ({ text: a.textContent.trim(), to: a.getAttribute("href") }),
      );
      return found.some((link) => link.text === "Four") ? JSON.stringify(found) : "";
    })()`);
    // The menu's button, pressed as a reader does: a script's event does not
    // open it.
    const button = await until(`(() => {
      const box = document.querySelector(".dy-switcher")?.getBoundingClientRect();
      return box && box.width ? JSON.stringify({ x: box.x + box.width / 2, y: box.y + box.height / 2 }) : "";
    })()`);
    let menu = null;
    if (button) {
      for (const type of ["mousePressed", "mouseReleased"]) {
        await page("Input.dispatchMouseEvent", {
          type,
          ...button,
          button: "left",
          clickCount: 1,
        });
      }
      menu = await until(`(() => {
        const found = [...document.querySelectorAll('[role="menuitem"]')].map((item) => ({
          text: item.textContent.replace(/\\s+/g, " ").trim(),
          to: item.getAttribute("href") ?? item.querySelector("a")?.getAttribute("href"),
        }));
        return found.length ? JSON.stringify(found) : "";
      })()`);
    }
    return { links, menu };
  };
}

// The member's page follows the root's sites.json. The two builds are copied
// to <dir>/serve (the root at the origin, the member at /one/), a site Four
// is added to the bar's links and the menu in the copy of sites.json, and a
// headless browser loads the member's page. The built page does not hold
// Four, so the bar in the dumped DOM, and the bar and the opened menu in a
// browser session, show it only if the refresh read the file. The DOM is
// kept in <dir>/dom.html. server is the one serve started on the origin's
// port before the builds; it serves the copy from here on. Returns
// {problems, browser}: the failed conditions, and whether there was a
// browser to run.
export async function checkRefresh({ origin, root, member, dir }, server) {
  const problems = [];
  const fail = (message) => problems.push(message);
  const four = {
    label: "Four",
    to: `${origin}/four/`,
    description: "Added after the member built.",
  };
  const bar = (html) => slice(html, 'class="dy-network"', "</nav>");

  const built = readFileSync(join(member.dist, "index.html"), "utf8");
  if (!bar(built)) fail("member index.html has no bar to compare with");
  if (built.includes(four.to) || bar(built).includes(">Four<"))
    fail("the built member index.html already holds Four");

  const site = join(dir, "serve");
  cpSync(root.dist, site, { recursive: true });
  cpSync(member.dist, join(site, "one"), { recursive: true });
  const file = join(site, "sites.json");
  const data = JSON.parse(readFileSync(file, "utf8"));
  data.network.links.push({ label: four.label, to: four.to });
  data.sites.push({ ...four });
  writeFileSync(file, `${JSON.stringify(data, null, 2)}\n`);

  const url = `${origin}/one/`;
  server.dir = site;
  const html = await dumpDom(url, mkdtempSync(join(dir, "chrome-")));
  let shown;
  if (html !== null)
    shown = await inBrowser(
      mkdtempSync(join(dir, "chrome-")),
      shownByPage(url),
    );
  if (html === null || shown === null) return { problems, browser: false };
  writeFileSync(join(dir, "dom.html"), html);

  const barOfPage = bar(html);
  if (!barOfPage) fail("the member's page shows no bar after loading");
  else if (
    !barOfPage.includes(">Four<") ||
    !hrefs(barOfPage).includes(four.to)
  ) {
    fail(
      `the member's bar shows no ${quote(four.label)} linking ${four.to} after loading; its links are ${JSON.stringify(hrefs(barOfPage))}`,
    );
  }

  // The bar of the live page lists the file's links, in its order.
  const barProblem = barLinksProblem(shown.links, data.network.links);
  if (barProblem) fail(barProblem);
  // The opened menu lists the file's sites, in its order, and the entry of
  // Four shows its label and its description.
  const wantMenu = data.sites.map((site) => site.to);
  const gotMenu = shown.menu?.map((item) => item.to);
  if (!isDeepStrictEqual(gotMenu, wantMenu)) {
    fail(
      `the member's menu links ${gotMenu ? JSON.stringify(gotMenu) : "never opened"} once opened, want ${JSON.stringify(wantMenu)}`,
    );
  }
  const entry = shown.menu?.find((item) => item.to === four.to);
  if (
    entry &&
    !(entry.text.includes(four.label) && entry.text.includes(four.description))
  ) {
    fail(
      `the member's menu entry for ${four.to} reads ${quote(entry.text)}, want ${quote(four.label)} and ${quote(four.description)}`,
    );
  }
  return { problems, browser: true };
}

async function main() {
  // The server holds the port from before the builds bake it into site.url
  // until the browser check is done, so no other process can take it.
  const server = await serve(null, Number(process.env.PORT) || 0);
  const { port } = server.address();
  let family;
  try {
    family = buildFamily(port);
  } catch (err) {
    console.error(`family: FAIL: ${err.message}`);
    if (err.dir) console.error(`family: kept ${err.dir}`);
    process.exit(1);
  }
  console.log(
    `family: ${family.origin}; root ${family.root.dir}; member ${family.member.dir}`,
  );
  const problems = checkFamily(family);
  const refresh = await checkRefresh(family, server)
    .catch((err) => ({ problems: [err.message], browser: true }))
    .finally(() => server.close());
  problems.push(...refresh.problems);
  if (!refresh.browser) {
    const decision = withoutBrowser(CHROME);
    if (decision.problem) problems.push(decision.problem);
    else console.log(decision.skipped);
  }
  for (const p of problems) console.error(`family: FAIL: ${p}`);
  if (problems.length) {
    console.error(`family: kept ${family.dir}`);
    process.exit(1);
  }
  if (process.env.KEEP) {
    console.log(`family: kept ${family.dir}`);
  } else {
    rmSync(family.dir, {
      recursive: true,
      force: true,
      maxRetries: 10,
      retryDelay: 300,
    });
  }
  console.log("family: OK");
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) await main();
