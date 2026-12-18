import { spawn, spawnSync } from "node:child_process";
import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { describe, expect, it } from "vitest";

const launcherPath = new URL("../bin.mjs", import.meta.url).pathname;
const posix = process.platform !== "win32";

// The launcher is run from a copy in an empty directory, so no platform
// package (and no workspace-linked one with a binary built locally) can be
// resolved from it: only the cases below decide what it finds.
function sandbox() {
  const dir = mkdtempSync(join(tmpdir(), "docyard-launcher-"));
  const copy = join(dir, "bin.mjs");
  copyFileSync(launcherPath, copy);
  return { dir, copy };
}

function run(
  copy: string,
  cwd: string,
  env: Record<string, string>,
  args: string[] = [],
) {
  return spawnSync(process.execPath, [copy, ...args], {
    cwd,
    env: { ...env, HOME: cwd },
    encoding: "utf8",
    timeout: 10_000,
  });
}

describe("docyard launcher", () => {
  it("is the same file in both packages", () => {
    const other = new URL("../../docyard-js/bin.mjs", import.meta.url);
    expect(readFileSync(other, "utf8")).toBe(
      readFileSync(launcherPath, "utf8"),
    );
  });

  // The failure this guards: no platform package, and the command on PATH is
  // the launcher itself (how bunx and npx expose it), so it started itself
  // over and over until the machine froze.
  it.skipIf(!posix)(
    "does not start itself when it is the docyard on PATH",
    () => {
      const { dir, copy } = sandbox();
      const shims = join(dir, "shims");
      mkdirSync(shims);
      symlinkSync(copy, join(shims, "docyard"));
      chmodSync(copy, 0o755);
      const result = run(copy, dir, { PATH: shims });
      expect(result.error).toBeUndefined();
      expect(result.status).toBe(1);
      expect(result.stderr).toContain("no binary found");
      expect(result.stderr).toContain("@docyard/core-");
    },
  );

  it("stops when it has already started itself too many times", () => {
    const { dir, copy } = sandbox();
    const result = run(copy, dir, {
      PATH: "",
      DOCYARD_LAUNCHER_DEPTH: "8",
      DOCYARD_BIN: copy,
    });
    expect(result.status).toBe(1);
    expect(result.stderr).toContain("started itself repeatedly");
  });

  it.skipIf(!posix)("forwards arguments and the exit status", () => {
    const { dir, copy } = sandbox();
    const fake = join(dir, "fake-docyard");
    writeFileSync(
      fake,
      '#!/bin/sh\necho "args:$*"\necho "depth:$DOCYARD_LAUNCHER_DEPTH"\nexit 7\n',
    );
    chmodSync(fake, 0o755);
    const result = run(copy, dir, { PATH: "", DOCYARD_BIN: fake }, [
      "init",
      "--ci",
    ]);
    expect(result.status).toBe(7);
    expect(result.stdout).toContain("args:init --ci");
    expect(result.stdout).toContain("depth:1");
  });

  it.skipIf(!posix)("uses a binary installed elsewhere on PATH", () => {
    const { dir, copy } = sandbox();
    const shims = join(dir, "shims");
    const real = join(dir, "real");
    mkdirSync(shims);
    mkdirSync(real);
    symlinkSync(copy, join(shims, "docyard"));
    writeFileSync(join(real, "docyard"), '#!/bin/sh\necho "real:$*"\n');
    chmodSync(join(real, "docyard"), 0o755);
    chmodSync(copy, 0o755);
    // The launcher's own shim comes first and is skipped.
    const result = run(copy, dir, { PATH: [shims, real].join(delimiter) }, [
      "version",
    ]);
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("real:version");
  });

  // `kill <launcher>` reaches only the launcher, as when docyard runs through
  // npx or bunx. It passes the signal on, so the binary (and the server it
  // runs) stops, and then ends by that signal itself.
  it.skipIf(!posix)(
    "passes SIGTERM on to the binary and ends by it",
    async () => {
      const { dir, copy } = sandbox();
      const pidFile = join(dir, "pid");
      const fake = join(dir, "fake-docyard");
      writeFileSync(fake, `#!/bin/sh\necho $$ > "${pidFile}"\nexec sleep 30\n`);
      chmodSync(fake, 0o755);
      const launcher = spawn(process.execPath, [copy, "preview"], {
        cwd: dir,
        env: { PATH: process.env.PATH ?? "", HOME: dir, DOCYARD_BIN: fake },
        stdio: "ignore",
      });
      const ended = new Promise<NodeJS.Signals | null>((resolve) =>
        launcher.on("exit", (_code, signal) => resolve(signal)),
      );
      for (let i = 0; i < 100 && !existsSync(pidFile); i++) await sleep(50);
      const pid = Number(readFileSync(pidFile, "utf8"));

      launcher.kill("SIGTERM");
      const alive = () => {
        try {
          process.kill(pid, 0);
          return true;
        } catch {
          return false;
        }
      };
      for (let i = 0; i < 100 && alive(); i++) await sleep(50);
      const binaryAlive = alive();
      if (binaryAlive) process.kill(pid, "SIGKILL");
      expect(binaryAlive).toBe(false);
      expect(await ended).toBe("SIGTERM");
    },
    15_000,
  );
});
