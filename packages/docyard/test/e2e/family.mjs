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
// sites.json, and a headless browser loads the member's page: its bar must
// show the added site, which only the refresh from the root's file can
// have put there. buildFamily, checkFamily, and checkRefresh are exported.
// No npm dependencies; plain Node ESM.

import { spawn, spawnSync } from "node:child_process";
import {
  cpSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { createServer as createHttpServer } from "node:http";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { dirname, extname, join, normalize } from "node:path";
import { pathToFileURL } from "node:url";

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

// A port nothing listens on now.
export function freePort() {
  return new Promise((resolve, reject) => {
    const server = createServer();
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      server.close(() => resolve(port));
    });
  });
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
  docyard("build", member);
  return {
    dir,
    origin,
    root: { dir: root, dist: join(root, "dist") },
    member: { dir: member, dist: join(member, "dist") },
  };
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
  const index = locs(read(root.dist, "sitemap_index.xml"));
  const wantIndex = [
    `${origin}/sitemap.xml`,
    ...published("sitemap").map((m) => `${withSlash(m.url)}sitemap.xml`),
  ];
  if (JSON.stringify(index) !== JSON.stringify(wantIndex)) {
    fail(
      `root sitemap_index.xml names ${JSON.stringify(index)}, want ${JSON.stringify(wantIndex)}`,
    );
  }
  if (index.some((loc) => loc.includes("/two/"))) {
    fail(
      "root sitemap_index.xml names /two/, whose entry sets sitemap = false",
    );
  }

  const robots = read(root.dist, "robots.txt");
  if (
    robots &&
    !robots
      .split("\n")
      .some((l) => l.trim() === `Sitemap: ${origin}/sitemap_index.xml`)
  ) {
    fail(
      `root robots.txt does not name ${origin}/sitemap_index.xml:\n${robots}`,
    );
  }

  // The root's own sitemap lists its own pages only.
  const rootLocs = locs(read(root.dist, "sitemap.xml"));
  if (rootLocs.length === 0) fail("root sitemap.xml lists no page");
  for (const loc of rootLocs) {
    if (sites.some((m) => loc.startsWith(withSlash(m.url)))) {
      fail(`root sitemap.xml lists ${loc}, a member's page`);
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
  for (const name of ["sites.json", "sitemap_index.xml"]) {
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
function serve(dir, port) {
  const server = createHttpServer((req, res) => {
    const path = decodeURIComponent(new URL(req.url, "http://x").pathname);
    const base = join(dir, normalize(path).replace(/^(\.\.[/\\])+/, ""));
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
  return new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(port, "127.0.0.1", () => resolve(server));
  });
}

// The DOM of the page at url after a headless Chromium has loaded it and
// run it for ten seconds of virtual time; null when there is no such
// program.
function dumpDom(url, profile) {
  return new Promise((resolve, reject) => {
    const child = spawn(
      CHROME,
      [
        "--headless=new",
        "--disable-gpu",
        "--no-sandbox",
        "--incognito",
        `--user-data-dir=${profile}`,
        "--virtual-time-budget=10000",
        "--dump-dom",
        url,
      ],
      { stdio: ["ignore", "pipe", "pipe"] },
    );
    let out = "";
    let err = "";
    child.stdout.on("data", (chunk) => (out += chunk));
    child.stderr.on("data", (chunk) => (err += chunk));
    const timer = setTimeout(() => child.kill("SIGKILL"), 120_000);
    child.on("error", (e) => {
      clearTimeout(timer);
      if (e.code === "ENOENT") resolve(null);
      else reject(e);
    });
    child.on("close", (code, signal) => {
      clearTimeout(timer);
      if (code === 0) resolve(out);
      else {
        const tail = err.split("\n").slice(-20).join("\n");
        reject(
          new Error(
            `${CHROME} failed (status=${code}, signal=${signal})\n${tail}`,
          ),
        );
      }
    });
  });
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// The menu and bar links the page at url holds in its app config, as JSON
// text made inside the page, once the menu lists Four or after thirty
// seconds. The menu's entries are in the DOM only while it is open, so the
// config is read from a browser driven over the DevTools protocol. Null when
// there is no such program.
async function appConfigOf(url, profile) {
  const child = spawn(
    CHROME,
    [
      "--headless=new",
      "--disable-gpu",
      "--no-sandbox",
      "--incognito",
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "about:blank",
    ],
    { stdio: "ignore" },
  );
  const gone = new Promise((resolve) => child.on("error", resolve));
  try {
    // The browser writes its port and the path of its socket to this file.
    const active = join(profile, "DevToolsActivePort");
    for (let i = 0; !existsSync(active); i++) {
      if ((await Promise.race([gone, sleep(100)]))?.code === "ENOENT")
        return null;
      if (i > 300) throw new Error(`${CHROME} did not open a DevTools port`);
    }
    await sleep(100);
    const [port, path] = readFileSync(active, "utf8").split("\n");
    const ws = new WebSocket(`ws://127.0.0.1:${port}${path}`);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });
    let id = 0;
    const pending = new Map();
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
        pending.set(++id, { resolve, reject });
        ws.send(JSON.stringify({ id, method, params, sessionId }));
      });
    const { targetId } = await send("Target.createTarget", {
      url: "about:blank",
    });
    const { sessionId } = await send("Target.attachToTarget", {
      targetId,
      flatten: true,
    });
    await send("Page.navigate", { url }, sessionId);
    // Serialized in the page: a reactive object does not cross the protocol.
    const read = `(() => {
      const header = window.useNuxtApp?.()._appConfig?.header;
      return header ? JSON.stringify({ sites: header.sites, links: header.network?.links }) : "";
    })()`;
    let text = "";
    for (const deadline = Date.now() + 30_000; Date.now() < deadline; ) {
      const done = await send(
        "Runtime.evaluate",
        { expression: read, returnByValue: true },
        sessionId,
      ).catch(() => null);
      text = done?.result?.value ?? "";
      if (text.includes('"Four"')) break;
      await sleep(250);
    }
    ws.close();
    return text;
  } finally {
    child.kill("SIGKILL");
  }
}

// The member's page follows the root's sites.json. The two builds are copied
// to <dir>/serve (the root at the origin, the member at /one/), a site Four
// is added to the bar's links and the menu in the copy of sites.json, and a
// headless browser loads the member's page. The built page does not hold
// Four, so the bar in the dumped DOM shows it only if the refresh read it.
// The DOM is kept in <dir>/dom.html. Returns the failed conditions; null
// when there is no browser to run.
export async function checkRefresh({ origin, root, member, dir }) {
  const problems = [];
  const fail = (message) => problems.push(message);
  const four = { label: "Four", to: `${origin}/four/` };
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
  data.network.links.push({ ...four });
  data.sites.push({ ...four, description: "Added after the member built." });
  writeFileSync(file, `${JSON.stringify(data, null, 2)}\n`);

  const server = await serve(site, Number(new URL(origin).port));
  let html;
  let text;
  try {
    html = await dumpDom(`${origin}/one/`, mkdtempSync(join(dir, "chrome-")));
    if (html !== null)
      text = await appConfigOf(
        `${origin}/one/`,
        mkdtempSync(join(dir, "chrome-")),
      );
  } finally {
    server.close();
  }
  if (html === null || text === null) return null;
  writeFileSync(join(dir, "dom.html"), html);

  const shown = bar(html);
  if (!shown) fail("the member's page shows no bar after loading");
  else if (!shown.includes(">Four<") || !hrefs(shown).includes(four.to)) {
    fail(
      `the member's bar shows no ${quote(four.label)} linking ${four.to} after loading; its links are ${JSON.stringify(hrefs(shown))}`,
    );
  }

  // The menu holds Four as well, with the description the file gives it, and
  // the bar's links in the config are the file's.
  let config = {};
  try {
    config = JSON.parse(text);
  } catch {
    fail(
      `the member's app config could not be read in the page: ${quote(text)}`,
    );
  }
  const entry = (config.sites ?? []).find((x) => x.label === four.label);
  if (
    !entry ||
    entry.to !== four.to ||
    entry.description !== data.sites.at(-1).description
  ) {
    fail(
      `the member's menu in its app config has no ${quote(four.label)} as the file gives it: ${JSON.stringify(config.sites)}`,
    );
  }
  if (JSON.stringify(config.links) !== JSON.stringify(data.network.links)) {
    fail(
      `the member's bar links in its app config are ${JSON.stringify(config.links)}, want ${JSON.stringify(data.network.links)}`,
    );
  }
  return problems;
}

async function main() {
  const port = Number(process.env.PORT) || (await freePort());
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
  const refresh = await checkRefresh(family).catch((err) => [err.message]);
  if (refresh === null) {
    // No browser to run: the check is skipped, which CI must not do quietly.
    if (process.env.CI) problems.push(`${CHROME} is not installed (CI is set)`);
    else console.log("family: browser check skipped");
  } else {
    problems.push(...refresh);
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
