#!/usr/bin/env node
// `docyard` is a thin launcher for the Go `docyard` binary shipped by the
// @docyard/core platform packages. It forwards argv, signals, and exit status.
//
// Binary resolution is inlined (not imported from @docyard/core, which ships
// raw TypeScript that Node ESM cannot load) so this launcher stays dependency-
// free at runtime. packages/docyard-js/bin.mjs is the same file; a test keeps
// the two identical.
import { spawn } from "node:child_process";
import { existsSync, realpathSync } from "node:fs";
import { constants } from "node:os";
import { delimiter, join } from "node:path";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";

const require = createRequire(import.meta.url);
// Robust across Node 18+; import.meta.dirname only exists from Node 20.11.
const moduleDir = fileURLToPath(new URL(".", import.meta.url));

const PLATFORM_MAP = {
  "linux-x64": "@docyard/core-linux-x64",
  "linux-arm64": "@docyard/core-linux-arm64",
  "darwin-x64": "@docyard/core-darwin-x64",
  "darwin-arm64": "@docyard/core-darwin-arm64",
  "win32-x64": "@docyard/core-win32-x64",
};

// Each launcher start passes its depth on to the process it starts. A launcher
// that ends up starting itself (the command found on PATH is this very file)
// would otherwise spawn processes until the machine runs out of them, so it
// stops here instead. Real nesting (a hook that calls `docyard`) stays shallow.
const DEPTH_VAR = "DOCYARD_LAUNCHER_DEPTH";
const MAX_DEPTH = 8;

function realPath(path) {
  try {
    return realpathSync(path);
  } catch {
    return path;
  }
}

function resolveBinary() {
  if (process.env.DOCYARD_BIN && existsSync(process.env.DOCYARD_BIN)) {
    return process.env.DOCYARD_BIN;
  }
  const pkg = PLATFORM_MAP[`${process.platform}-${process.arch}`];
  if (pkg) {
    try {
      const searchPaths = [process.cwd(), moduleDir];
      try {
        const corePkgDir = require
          .resolve("@docyard/core/package.json", { paths: searchPaths })
          .replace(/package\.json$/, "");
        searchPaths.push(corePkgDir);
      } catch {
        // @docyard/core not resolvable, continue with default paths
      }
      const pkgDir = require
        .resolve(`${pkg}/package.json`, { paths: searchPaths })
        .replace(/package\.json$/, "");
      const bin = join(pkgDir, "bin", "docyard");
      if (existsSync(bin)) return bin;
      if (existsSync(bin + ".exe")) return bin + ".exe";
    } catch {
      // fall through to PATH lookup
    }
  }
  // A binary installed some other way (cargo install, pip, a release
  // download). This launcher itself is on PATH under the same name, so it
  // must never be taken for the binary.
  const self = realPath(fileURLToPath(import.meta.url));
  const exe = process.platform === "win32" ? "docyard.exe" : "docyard";
  for (const dir of (process.env.PATH ?? "").split(delimiter)) {
    if (!dir) continue;
    const candidate = join(dir, exe);
    if (existsSync(candidate) && realPath(candidate) !== self) return candidate;
  }
  return null;
}

const depth = Number(process.env[DEPTH_VAR] ?? "0") || 0;
if (depth >= MAX_DEPTH) {
  console.error(
    "docyard: the launcher started itself repeatedly and was stopped. " +
      "No Docyard binary is installed for this platform " +
      `(${process.platform}-${process.arch}); reinstall the package, ` +
      "or set DOCYARD_BIN to a docyard binary.",
  );
  process.exit(1);
}

const bin = resolveBinary();
if (!bin) {
  console.error(
    `docyard: no binary found for ${process.platform}-${process.arch}. ` +
      "The platform package (@docyard/core-" +
      `${process.platform}-${process.arch}) is not installed; ` +
      "reinstall with optional dependencies enabled, or set DOCYARD_BIN to a docyard binary.",
  );
  process.exit(1);
}

const child = spawn(bin, process.argv.slice(2), {
  stdio: "inherit",
  env: { ...process.env, [DEPTH_VAR]: String(depth + 1) },
});
// `kill` reaches only this launcher, so it passes the signal on: the binary
// then stops the server it runs. Ctrl-C reaches the binary from the terminal
// as well, and the binary stops at the first.
const forwarded = ["SIGINT", "SIGTERM", "SIGHUP"];
const relay = (signal) => child.kill(signal);
for (const signal of forwarded) process.on(signal, relay);
child.on("error", (error) => {
  console.error(`docyard: ${error.message}`);
  process.exit(1);
});
child.on("exit", (code, signal) => {
  if (signal) {
    // End by the same signal, so the caller sees what the binary saw.
    for (const s of forwarded) process.removeListener(s, relay);
    process.kill(process.pid, signal);
    // The signal may land a moment after kill returns. This process lives on
    // only when it ignores the signal.
    setTimeout(
      () => process.exit(128 + (constants.signals[signal] ?? 0)),
      1000,
    );
    return;
  }
  process.exit(code ?? 1);
});
