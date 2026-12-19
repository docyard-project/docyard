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
//
// The temporary directory is made in the system's (TMPDIR) and holds the
// source cache (XDG_CACHE_HOME), so on Linux, where Docyard reads
// XDG_CACHE_HOME, the user's cache is not touched. Git runs without the
// user's and the system's git configuration. A failed build keeps the
// directory and prints its path.
// buildFamily and checkFamily are exported for a check that serves the
// builds. No npm dependencies; plain Node ESM.

import { spawnSync } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { pathToFileURL } from "node:url";

const DOCYARD = process.env.DOCYARD_BIN || "docyard";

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
