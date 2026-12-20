#!/usr/bin/env node
// The version of Docyard lives in several files because each registry reads
// its own: eight npm packages, the Python package, the Rust crate, and the
// lockfiles that record them. The docyard.lock of each project the
// repository builds or ships names it too. This script sets them all to one
// number and checks that they agree.
//
//   node scripts/version.mjs set 0.3.0     set every file to 0.3.0
//   node scripts/version.mjs check         fail unless every file agrees
//   node scripts/version.mjs check v0.3.0  also fail unless it equals the tag
//   node scripts/version.mjs get           print the version (after a check)
//
// A release is a tag `vX.Y.Z` on a commit whose files all say X.Y.Z.
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");

// Plain X.Y.Z only: PyPI, npm, and crates.io spell prereleases differently.
const VERSION = /^\d+\.\d+\.\d+$/;

const NPM_PACKAGES = [
  "docyard-npm",
  "docyard-js",
  "docyard-theme",
  "docyard-js-linux-x64",
  "docyard-js-linux-arm64",
  "docyard-js-darwin-x64",
  "docyard-js-darwin-arm64",
  "docyard-js-win32-x64",
];

const DOCYARD_LOCKS = [
  "demo/docyard.lock",
  "nix/fixture/docyard.lock",
  "nix/fixture-design/docyard.lock",
  "nix/fixture-locks/other-url/docyard.lock",
  "nix/fixture-locks/pinned-git-api/docyard.lock",
  "nix/fixture-member/docyard.lock",
  "nix/fixture-root/docyard.lock",
  "templates/combined/docyard.lock",
  "templates/nix/docyard.lock",
  "templates/node/docyard.lock",
  "templates/python/docyard.lock",
  "templates/rust/docyard.lock",
];

// Each place is a file, a pattern whose first group is the text before the
// version and whose second group is the text after it, and a label. A place
// may match several times (bun.lock lists every workspace package).
const PLACES = [
  ...NPM_PACKAGES.map((dir) => ({
    file: `packages/${dir}/package.json`,
    pattern: /^(\s*"version": ")[^"]+(",?)$/m,
    label: `packages/${dir}/package.json`,
  })),
  {
    file: "bun.lock",
    // A workspace entry names the package and gives its version on the next
    // line; the packages that are not ours are left alone.
    pattern:
      /^(\s*"name": "(?:docyard|@docyard\/[a-z-]+)",\n\s*"version": ")[^"]+(",)$/gm,
    label: "bun.lock (workspace packages)",
    many: true,
  },
  {
    file: "packages/docyard-python/pyproject.toml",
    pattern: /^(version = ")[^"]+(")$/m,
    label: "pyproject.toml",
  },
  {
    file: "packages/docyard-python/uv.lock",
    pattern: /^(name = "docyard"\nversion = ")[^"]+(")$/m,
    label: "uv.lock",
  },
  {
    file: "packages/docyard-rs/Cargo.toml",
    pattern: /^(version = ")[^"]+(")$/m,
    label: "Cargo.toml",
  },
  {
    file: "packages/docyard-rs/Cargo.lock",
    pattern: /^(name = "docyard"\nversion = ")[^"]+(")$/m,
    label: "Cargo.lock",
  },
  // The Docyard each project the repository builds or ships is locked to.
  // nix/fixture-locks/other-version names another release on purpose.
  ...DOCYARD_LOCKS.map((file) => ({
    file,
    pattern: /^(  "docyard": ")[^"]+(",)$/m,
    label: file,
  })),
];

function read(place) {
  return readFileSync(join(root, place.file), "utf8");
}

function versionsIn(place) {
  const text = read(place);
  const flags = place.pattern.flags.includes("g")
    ? place.pattern.flags
    : place.pattern.flags + "g";
  const matches = [...text.matchAll(new RegExp(place.pattern.source, flags))];
  if (matches.length === 0) throw new Error(`${place.label}: no version found`);
  return matches.map((m) => m[0].match(/"([^"]+)"[,]?$/)[1]);
}

function check(expectedTag) {
  const found = new Map();
  for (const place of PLACES) {
    for (const version of versionsIn(place)) {
      if (!found.has(version)) found.set(version, []);
      found.get(version).push(place.label);
    }
  }
  if (found.size !== 1) {
    const lines = [...found].map(
      ([v, where]) => `  ${v}: ${[...new Set(where)].join(", ")}`,
    );
    throw new Error(
      `the version differs between files:\n${lines.join("\n")}\nrun: node scripts/version.mjs set <version>`,
    );
  }
  const [version] = [...found.keys()];
  if (!VERSION.test(version)) throw new Error(`${version} is not X.Y.Z`);
  if (expectedTag !== undefined && expectedTag !== `v${version}`) {
    throw new Error(
      `the tag ${expectedTag} does not match the files, which say ${version}`,
    );
  }
  return version;
}

function set(version) {
  if (!VERSION.test(version ?? ""))
    throw new Error(`usage: set X.Y.Z (got ${version})`);
  for (const place of PLACES) {
    const text = read(place);
    const next = text.replace(place.pattern, `$1${version}$2`);
    if (next === text && !versionsIn(place).every((v) => v === version)) {
      throw new Error(`${place.label}: could not update the version`);
    }
    writeFileSync(join(root, place.file), next);
  }
  check();
  console.log(`every file now says ${version}`);
}

const [command, argument] = process.argv.slice(2);
try {
  if (command === "set") set(argument);
  else if (command === "check") console.log(check(argument));
  else if (command === "get") console.log(check());
  else throw new Error("usage: version.mjs set X.Y.Z | check [vX.Y.Z] | get");
} catch (error) {
  console.error(`version.mjs: ${error.message}`);
  process.exit(1);
}
