#!/usr/bin/env node
// Publishes the npm packages of a release: the five platform packages that
// carry the Go binary, @docyard/core, @docyard/theme, and docyard.
//
//   node .github/scripts/publish-npm.mjs
//
// Environment:
//   BINARIES_DIR  Directory the build-binaries jobs' artifacts were
//                 downloaded to (binary-<package directory>/ per platform).
//                 Required unless DRY_RUN_SKIP_BINARIES is set.
//   DRY_RUN       "true" packs and checks everything and runs `npm publish
//                 --dry-run`, publishing nothing.
//
// Why packs with bun and publishes with npm: `npm pack` and `npm publish`
// leave `workspace:*` ranges in the manifest, which makes a package that no
// installer can resolve; `bun pm pack` replaces them with the exact version.
// Publishing the resulting tarball with npm keeps npm's OIDC trusted
// publishing (npm 11.5.1 or newer) and provenance, which bun does not do.
//
// Publishing is idempotent: a package version that is already on the
// registry is skipped, so a release that failed half way can be re-run.
import { execFileSync, spawnSync } from "node:child_process";
import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { basename, join } from "node:path";

const root = process.cwd();
const dryRun = process.env.DRY_RUN === "true";

// Dependency order: a package is published after everything it depends on,
// so an install of any published version never sees a missing dependency.
const PLATFORM_DIRS = [
  "docyard-js-linux-x64",
  "docyard-js-linux-arm64",
  "docyard-js-darwin-x64",
  "docyard-js-darwin-arm64",
  "docyard-js-win32-x64",
];
const ORDER = [...PLATFORM_DIRS, "docyard-js", "docyard-theme", "docyard-npm"];

function manifest(dir) {
  return JSON.parse(
    readFileSync(join(root, "packages", dir, "package.json"), "utf8"),
  );
}

function placeBinaries() {
  const src = process.env.BINARIES_DIR;
  if (!src) throw new Error("BINARIES_DIR is not set");
  for (const entry of readdirSync(src, { withFileTypes: true })) {
    if (!entry.isDirectory() || !entry.name.startsWith("binary-")) continue;
    const pkg = entry.name.slice("binary-".length);
    if (!PLATFORM_DIRS.includes(pkg))
      throw new Error(`unexpected artifact ${entry.name}`);
    const binDir = join(root, "packages", pkg, "bin");
    mkdirSync(binDir, { recursive: true });
    for (const file of readdirSync(join(src, entry.name))) {
      const target = join(binDir, file);
      // Copy then remove: the download directory can be on another device,
      // where a rename fails.
      copyFileSync(join(src, entry.name, file), target);
      rmSync(join(src, entry.name, file));
      // Artifact upload and download drop the executable bit. Without it the
      // tarball ships bin/docyard as 0644, and an install that skips bin
      // linking fails with EACCES.
      chmodSync(target, 0o755);
    }
  }
  const missing = PLATFORM_DIRS.filter((pkg) => {
    const binDir = join(root, "packages", pkg, "bin");
    return (
      !existsSync(binDir) ||
      !readdirSync(binDir).some((f) => f.startsWith("docyard"))
    );
  });
  if (missing.length > 0) {
    throw new Error(
      `no binary for: ${missing.join(", ")} (an empty platform package would publish with a dangling bin)`,
    );
  }
}

function onRegistry(name, version) {
  const result = spawnSync(
    "npm",
    ["view", `${name}@${version}`, "version", "--json"],
    {
      encoding: "utf8",
    },
  );
  if (result.status === 0 && result.stdout.trim() !== "") return true;
  // npm exits 1 with E404 for an unknown version; anything else is a real
  // failure and must not be read as "not published".
  if (/E404|404 Not Found/.test(result.stderr + result.stdout)) return false;
  throw new Error(`npm view ${name}@${version} failed:\n${result.stderr}`);
}

function pack(dir, outDir) {
  execFileSync("bun", ["pm", "pack", "--destination", outDir], {
    cwd: join(root, "packages", dir),
    stdio: ["ignore", "inherit", "inherit"],
  });
  const tarballs = readdirSync(outDir).filter((f) => f.endsWith(".tgz"));
  const m = manifest(dir);
  const expected = `${m.name.replace(/^@/, "").replace("/", "-")}-${m.version}.tgz`;
  if (!tarballs.includes(expected)) {
    throw new Error(
      `packing ${dir}: expected ${expected}, found ${tarballs.join(", ")}`,
    );
  }
  return join(outDir, expected);
}

function checkTarball(dir, tarball) {
  const listing = execFileSync("tar", ["-tvzf", tarball], { encoding: "utf8" });
  const packed = JSON.parse(
    execFileSync("tar", ["-xzOf", tarball, "package/package.json"], {
      encoding: "utf8",
    }),
  );
  const text = JSON.stringify(packed);
  if (text.includes("workspace:")) {
    throw new Error(`${dir}: the packed manifest still has a workspace: range`);
  }
  if (PLATFORM_DIRS.includes(dir)) {
    const bin = Object.values(packed.bin ?? {})[0];
    const line = listing
      .split("\n")
      .find((l) => l.endsWith(`package/${bin.replace(/^\.\//, "")}`));
    if (!line) throw new Error(`${dir}: ${bin} is not in the tarball`);
    if (!line.startsWith("-rwx")) {
      throw new Error(
        `${dir}: ${bin} is not executable in the tarball (${line.split(/\s+/)[0]})`,
      );
    }
  }
  if (dir === "docyard-npm" || dir === "docyard-js") {
    if (
      !/^-rw?x/.test(
        listing.split("\n").find((l) => l.endsWith("package/bin.mjs")) ?? "",
      )
    ) {
      // bin.mjs is linked by the installer, which sets the mode; only its
      // presence matters.
      if (!listing.includes("package/bin.mjs"))
        throw new Error(`${dir}: bin.mjs is not in the tarball`);
    }
  }
}

function publish(tarball, version) {
  const args = ["publish", tarball, "--access", "public"];
  // A prerelease must not become `latest`.
  if (version.includes("-")) args.push("--tag", "next");
  if (dryRun) args.push("--dry-run");
  execFileSync("npm", args, { stdio: "inherit" });
}

if (!process.env.DRY_RUN_SKIP_BINARIES) placeBinaries();

const outDir = mkdtempSync(join(tmpdir(), "docyard-npm-"));
const plan = [];
for (const dir of ORDER) {
  const m = manifest(dir);
  if (m.private) continue;
  plan.push({ dir, name: m.name, version: m.version });
}

const versions = new Set(plan.map((p) => p.version));
if (versions.size !== 1) {
  throw new Error(
    `the npm packages must share one version, found: ${[...versions].join(", ")}`,
  );
}

let published = 0;
for (const { dir, name, version } of plan) {
  const already = onRegistry(name, version);
  if (already && !dryRun) {
    console.log(`${name}@${version} is already published; skipping`);
    continue;
  }
  const dest = join(outDir, basename(dir));
  mkdirSync(dest);
  const tarball = pack(dir, dest);
  checkTarball(dir, tarball);
  if (already) {
    // `npm publish --dry-run` refuses a version that exists, which says
    // nothing about the package; the tarball above was still packed and
    // checked. Before a release bumps the version this is every package
    // that was published earlier.
    console.log(
      `dry run: ${name}@${version} is already on the registry; packed and checked, not offered to npm`,
    );
    continue;
  }
  console.log(`${dryRun ? "dry run: " : ""}publishing ${name}@${version}`);
  publish(tarball, version);
  published++;
}
console.log(
  `${dryRun ? "dry run checked" : "published"} ${published} of ${plan.length} packages`,
);
