// Dependency-free hydration smoke test for the demo site.
//
// Loads each route in headless Chromium and fails if the browser console emits
// a Vue hydration mismatch, an unresolved Markdown component, or an unresolved
// remark/rehype plugin — failure modes that a *successful* build does not
// surface (the build prints at most a warning, and unit tests never render a
// page). It also asserts a marker per route so a silently dropped transform
// (no error, just missing output) fails too.
//
// Run it against a `nuxt dev` server: Vue only emits hydration-mismatch
// warnings in development builds, so a production preview would pass silently.
//
//   SMOKE_BASE_URL  base URL of a running dev server (default http://localhost:3000)
//   CHROME_BIN      Chromium/Chrome binary (default "chromium"; CI sets google-chrome)
//
// No npm dependencies: it drives the Chromium binary directly and parses the
// console output it writes to stderr under --enable-logging.

import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const BASE = (process.env.SMOKE_BASE_URL ?? "http://localhost:3000").replace(
  /\/+$/,
  "",
);
const CHROME = process.env.CHROME_BIN ?? "chromium";

// Routes that exercise the Markdown, MDC, Markdoc, Quarto, and notebook
// pipelines end to end, the hero layouts, and an API reference.
const ROUTES = [
  "/",
  "/components",
  "/quarto",
  "/mdc",
  "/markdoc",
  "/notebook",
  "/heroes",
  "/api/docyard_demo_py",
];

// Console patterns that mean the page is broken even though the build passed.
const FATAL =
  /\[Vue warn\]: (Hydration|Property\b)|Hydration (node mismatch|completed but contains mismatches)|could not be resolved|Failed to resolve component/;

// Known-noisy, harmless development warnings to ignore.
const IGNORE = /<Suspense> is an experimental feature/;

// Markers proving each route's transform actually rendered, so a silently
// dropped transform (no console error, just missing output) also fails.
const REQUIRE = {
  "/components": [
    /class="[^"]*\bdocyard-callout\b/,
    /class="[^"]*\bcite-link\b/,
    /class="[^"]*\bsteps\b/,
    /class="katex\b/,
  ],
  // The Quarto page has no bibliography and the demo names no references
  // page, so its citation renders as a label without a link.
  "/quarto": [/class="[^"]*\bdocyard-callout\b/, /class="[^"]*\bcite-label\b/],
  "/mdc": [/class="[^"]*\bdocyard-callout\b/],
  "/markdoc": [/class="[^"]*\bdocyard-callout\b/, /class="katex\b/],
  "/heroes": [/class="[^"]*\bdy-hero-title\b/],
  "/api/docyard_demo_py": [/class="[^"]*\bdy-api-page\b/],
};

function loadRoute(route) {
  const profile = mkdtempSync(join(tmpdir(), "docyard-smoke-"));
  try {
    const res = spawnSync(
      CHROME,
      [
        "--headless=new",
        "--disable-gpu",
        "--no-sandbox",
        `--user-data-dir=${profile}`,
        "--virtual-time-budget=12000",
        "--run-all-compositor-stages-before-draw",
        "--enable-logging=stderr",
        "--v=1",
        "--dump-dom",
        BASE + route,
      ],
      // Generous timeout: the first route triggers a full cold client compile
      // (~1 min) on a fresh dev server before the page hydrates.
      { encoding: "utf8", timeout: 180_000, maxBuffer: 256 * 1024 * 1024 },
    );
    if (res.error) {
      throw new Error(`failed to launch ${CHROME}: ${res.error.message}`);
    }
    const dom = res.stdout ?? "";
    const consoleLines = (res.stderr ?? "")
      .split("\n")
      .filter((l) => /:CONSOLE:\d+\]/.test(l));
    return { dom, consoleLines };
  } finally {
    rmSync(profile, { recursive: true, force: true });
  }
}

// Nuxt renders its error page for an unknown route, and for a fatal error
// thrown on the client, and that page hydrates cleanly with a full DOM: two
// of these routes were 404s for weeks with every tick green. The theme's
// error.vue titles that page "<status> · <message>", which no content page
// does.
const ERROR_PAGE = /<title>(\d{3} · [^<]*)<\/title>/;

// Everything wrong with one route, as lines for the report; empty when the
// route is fine.
function check(route) {
  const { dom, consoleLines } = loadRoute(route);
  // An empty/truncated DOM means the page never rendered.
  if (!dom.includes("</html>"))
    return ["no rendered DOM (server unreachable, or Chromium timed out?)"];
  const errorPage = dom.match(ERROR_PAGE);
  if (errorPage) return [`error page: ${errorPage[1]}`];
  return [
    ...consoleLines
      .filter((l) => FATAL.test(l) && !IGNORE.test(l))
      .map((l) => `console: ${l.trim()}`),
    ...(REQUIRE[route] ?? [])
      .filter((re) => !re.test(dom))
      .map((re) => `missing expected content: ${re}`),
  ];
}

let failed = false;
for (const route of ROUTES) {
  const issues = check(route);
  if (issues.length) {
    failed = true;
    console.error(`\n✗ ${route}`);
    for (const issue of issues) console.error(`   ${issue}`);
  } else {
    console.log(`✓ ${route}`);
  }
}

if (failed) {
  console.error("\nHydration smoke test failed.");
  process.exit(1);
}
console.log("\nAll routes hydrated cleanly.");
