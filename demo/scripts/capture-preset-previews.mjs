#!/usr/bin/env node
/**
 * Captures the preview images the preset picker shows: the card at
 * /preset-card (app/pages/preset-card.vue), once per preset and color mode,
 * written to public/preset-previews/<preset>-<light|dark>.png. The images
 * are committed; rerun this after changing a preset or the card.
 *
 * Usage, from the dev shell with the dev server running:
 *
 *   node scripts/capture-preset-previews.mjs            # every preset
 *   node scripts/capture-preset-previews.mjs chart buoy # some presets
 *   node scripts/capture-preset-previews.mjs --check    # report stale ones
 *   node scripts/capture-preset-previews.mjs --base http://127.0.0.1:3000
 *
 * manifest.json records a hash of the files each image depends on (the
 * preset, the base preset, and the card page). --check compares those
 * hashes with the current files and exits with status 1 when any preview
 * is missing or out of date.
 *
 * The browser is driven through the DevTools protocol directly (Node's
 * built-in WebSocket), so the script needs no packages. It uses the Chrome
 * binary in CHROME_BIN, which the dev shell sets.
 */
import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync } from "node:fs";
import {
  mkdir,
  mkdtemp,
  readdir,
  readFile,
  rm,
  writeFile,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const DESIGNS = resolve(ROOT, "../packages/docyard-theme/designs");
const CARD_PAGE = join(ROOT, "app/pages/preset-card.vue");
const OUT = join(ROOT, "public/preset-previews");
const MANIFEST = join(OUT, "manifest.json");
const BASE_PRESET = "base";
const MODES = ["light", "dark"];
const VIEWPORT = { width: 1440, height: 1000 };

const args = process.argv.slice(2);
const check = args.includes("--check");
const baseIndex = args.indexOf("--base");
const baseUrl = baseIndex >= 0 ? args[baseIndex + 1] : "http://127.0.0.1:3000";
const only = args.filter(
  (a, i) => !a.startsWith("--") && (baseIndex < 0 || i !== baseIndex + 1),
);

async function listPresets() {
  const entries = await readdir(DESIGNS, { withFileTypes: true });
  return entries
    .filter(
      (e) =>
        e.isDirectory() &&
        e.name !== BASE_PRESET &&
        existsSync(join(DESIGNS, e.name, "DESIGN.md")),
    )
    .map((e) => e.name)
    .sort();
}

async function readIfExists(path) {
  return existsSync(path) ? readFile(path) : Buffer.alloc(0);
}

// The files a preview depends on, hashed in a fixed order.
async function presetHash(name) {
  const hash = createHash("sha256");
  for (const path of [
    join(DESIGNS, BASE_PRESET, "DESIGN.md"),
    join(DESIGNS, BASE_PRESET, "extra.css"),
    join(DESIGNS, name, "DESIGN.md"),
    join(DESIGNS, name, "extra.css"),
    CARD_PAGE,
  ]) {
    hash.update(path.slice(path.lastIndexOf("designs/")));
    hash.update(await readIfExists(path));
  }
  return hash.digest("hex").slice(0, 16);
}

async function presetLabel(name) {
  const text = await readFile(join(DESIGNS, name, "DESIGN.md"), "utf-8");
  return text.match(/^name:\s*(.+)$/m)?.[1]?.trim() ?? name;
}

async function readManifest() {
  if (!existsSync(MANIFEST)) return { presets: {} };
  return JSON.parse(await readFile(MANIFEST, "utf-8"));
}

async function runCheck(presets) {
  const manifest = await readManifest();
  const stale = [];
  for (const name of presets) {
    const entry = manifest.presets?.[name];
    const missing = MODES.some(
      (mode) => !existsSync(join(OUT, `${name}-${mode}.png`)),
    );
    if (missing) stale.push(`${name} (missing)`);
    else if (entry?.hash !== (await presetHash(name)))
      stale.push(`${name} (changed)`);
  }
  if (stale.length) {
    console.log(`Stale preset previews: ${stale.join(", ")}`);
    console.log(
      "Regenerate them with: node scripts/capture-preset-previews.mjs",
    );
    process.exit(1);
  }
  console.log(`All ${presets.length} preset previews are current.`);
}

// --- A minimal DevTools protocol client -------------------------------

async function launchChrome() {
  const bin = process.env.CHROME_BIN;
  if (!bin)
    throw new Error("CHROME_BIN is not set; run this from the dev shell.");
  const profile = await mkdtemp(join(tmpdir(), "preset-previews-"));
  const chrome = spawn(
    bin,
    [
      "--headless=new",
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "--no-first-run",
      "--no-default-browser-check",
      "--hide-scrollbars",
      `--window-size=${VIEWPORT.width},${VIEWPORT.height}`,
      "about:blank",
    ],
    { stdio: ["ignore", "ignore", "pipe"] },
  );
  const wsUrl = await new Promise((resolveUrl, reject) => {
    let buffer = "";
    const timer = setTimeout(
      () => reject(new Error("Chrome did not start within 30 seconds.")),
      30_000,
    );
    chrome.stderr.on("data", (chunk) => {
      buffer += chunk;
      const match = buffer.match(/DevTools listening on (ws:\/\/\S+)/);
      if (match) {
        clearTimeout(timer);
        resolveUrl(match[1]);
      }
    });
    chrome.on("exit", (code) => reject(new Error(`Chrome exited (${code}).`)));
  });
  return { chrome, profile, wsUrl };
}

function connect(wsUrl) {
  const socket = new WebSocket(wsUrl);
  let nextId = 1;
  const pending = new Map();
  const listeners = new Set();
  socket.addEventListener("message", (event) => {
    const message = JSON.parse(event.data);
    if (message.id && pending.has(message.id)) {
      const { resolveCall, reject } = pending.get(message.id);
      pending.delete(message.id);
      if (message.error) reject(new Error(message.error.message));
      else resolveCall(message.result);
    } else if (message.method) {
      for (const listener of listeners) listener(message);
    }
  });
  const ready = new Promise((resolveOpen, reject) => {
    socket.addEventListener("open", resolveOpen);
    socket.addEventListener("error", reject);
  });
  return {
    ready,
    send(method, params = {}, sessionId) {
      const id = nextId++;
      socket.send(JSON.stringify({ id, method, params, sessionId }));
      return new Promise((resolveCall, reject) =>
        pending.set(id, { resolveCall, reject }),
      );
    },
    waitFor(method, sessionId) {
      return new Promise((resolveEvent) => {
        const listener = (message) => {
          if (message.method === method && message.sessionId === sessionId) {
            listeners.delete(listener);
            resolveEvent(message.params);
          }
        };
        listeners.add(listener);
      });
    },
    close: () => socket.close(),
  };
}

async function capture(presets) {
  const { chrome, profile, wsUrl } = await launchChrome();
  const cdp = connect(wsUrl);
  await cdp.ready;
  try {
    const { targetId } = await cdp.send("Target.createTarget", {
      url: "about:blank",
    });
    const { sessionId } = await cdp.send("Target.attachToTarget", {
      targetId,
      flatten: true,
    });
    const send = (method, params) => cdp.send(method, params, sessionId);
    await send("Page.enable");
    await send("Emulation.setDeviceMetricsOverride", {
      ...VIEWPORT,
      deviceScaleFactor: 1,
      mobile: false,
    });

    await mkdir(OUT, { recursive: true });
    const manifest = await readManifest();
    manifest.presets ??= {};

    for (const name of presets) {
      for (const mode of MODES) {
        await send("Emulation.setEmulatedMedia", {
          features: [{ name: "prefers-color-scheme", value: mode }],
        });
        const loaded = cdp.waitFor("Page.loadEventFired", sessionId);
        await send("Page.navigate", {
          url: `${baseUrl}/preset-card?preset=${encodeURIComponent(name)}`,
        });
        await loaded;
        const { result } = await send("Runtime.evaluate", {
          expression: `document.fonts.ready
            .then(() => new Promise((r) => setTimeout(r, 800)))
            .then(() => {
              const card = document.querySelector("[data-preset-card]");
              if (!card) return null;
              const box = card.getBoundingClientRect();
              return { x: box.x, y: box.y, width: box.width, height: box.height,
                dark: document.documentElement.classList.contains("dark") };
            })`,
          awaitPromise: true,
          returnByValue: true,
        });
        const box = result.value;
        if (!box) throw new Error(`No card rendered for "${name}".`);
        if (box.dark !== (mode === "dark"))
          throw new Error(`"${name}" did not render in ${mode} mode.`);
        const { data } = await send("Page.captureScreenshot", {
          format: "png",
          clip: {
            x: Math.round(box.x),
            y: Math.round(box.y),
            width: Math.round(box.width),
            height: Math.round(box.height),
            scale: 1,
          },
        });
        await writeFile(
          join(OUT, `${name}-${mode}.png`),
          Buffer.from(data, "base64"),
        );
      }
      manifest.presets[name] = {
        label: await presetLabel(name),
        hash: await presetHash(name),
      };
      console.log(`captured ${name}`);
    }

    const sorted = Object.fromEntries(
      Object.entries(manifest.presets).sort(([a], [b]) => a.localeCompare(b)),
    );
    await writeFile(
      MANIFEST,
      `${JSON.stringify({ presets: sorted }, null, 2)}\n`,
    );
  } finally {
    cdp.close();
    // Chrome writes to its profile until it exits, so removing the profile
    // any sooner fails and hides the error that ended the capture.
    const exited = new Promise((done) => chrome.once("exit", done));
    chrome.kill();
    await exited;
    await rm(profile, { recursive: true, force: true, maxRetries: 3 });
  }
}

const all = await listPresets();
const unknown = only.filter((name) => !all.includes(name));
if (unknown.length) {
  console.error(
    `Unknown presets: ${unknown.join(", ")}. Known: ${all.join(", ")}.`,
  );
  process.exit(2);
}
const selected = only.length ? only : all;
if (check) await runCheck(selected);
else await capture(selected);
