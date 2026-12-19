// Tests of the helpers of family.mjs that need no build: what the browser
// check does without a browser, how it ends a browser that stalls or dies,
// the static server, and the kept directory of a failed build.
//
//   node --test packages/docyard/test/e2e/family.test.mjs

import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createServer, get } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, describe, it } from "node:test";
import { pathToFileURL } from "node:url";

// The build of a family runs the program named by DOCYARD_BIN; one that
// always fails shows what a failed build leaves.
process.env.DOCYARD_BIN = "false";
const family = await import(
  pathToFileURL(join(import.meta.dirname, "family.mjs")).href
);

const dir = mkdtempSync(join(tmpdir(), "family-test-"));
after(() => rmSync(dir, { recursive: true, force: true }));

// A script standing in for the browser: it writes the DevTools port file in
// the directory named by --user-data-dir (with the port in FAKE_PORT, and no
// file when that is unset), starts a helper process whose pid it records,
// and then waits.
const fake = join(dir, "fake-browser");
writeFileSync(
  fake,
  `#!/bin/sh
for arg in "$@"; do
  case "$arg" in --user-data-dir=*) profile="\${arg#--user-data-dir=}" ;; esac
done
mkdir -p "$profile"
sleep 60 &
echo $! > "$profile/helper.pid"
if [ -n "$FAKE_PORT" ]; then
  printf '%s\\n/devtools/browser/fake\\n' "$FAKE_PORT" > "$profile/DevToolsActivePort"
fi
wait
`,
  { mode: 0o755 },
);

let profiles = 0;
const newProfile = () => join(dir, `profile-${++profiles}`);
const pid = (profile) =>
  Number(readFileSync(join(profile, "helper.pid"), "utf8").trim());
const alive = (n) => {
  try {
    process.kill(n, 0);
    return true;
  } catch {
    return false;
  }
};
// Whether the process is gone within two seconds.
async function ended(n) {
  for (let i = 0; i < 40 && alive(n); i++)
    await new Promise((resolve) => setTimeout(resolve, 50));
  return !alive(n);
}

// A DevTools endpoint that completes the WebSocket handshake and then does
// what mode says: "silent" never answers, "die" drops the connection when
// the first call arrives.
function devtools(mode) {
  const server = createServer();
  const sockets = new Set();
  // The browser never completes the close handshake, so a client's socket
  // stays open unless the server drops it.
  server.stop = () => {
    for (const socket of sockets) socket.destroy();
    server.close();
  };
  server.on("upgrade", (req, socket) => {
    sockets.add(socket);
    const accept = createHash("sha1")
      .update(
        `${req.headers["sec-websocket-key"]}258EAFA5-E914-47DA-95CA-C5AB0DC85B11`,
      )
      .digest("base64");
    socket.write(
      `HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ${accept}\r\n\r\n`,
    );
    if (mode === "die") socket.once("data", () => socket.destroy());
  });
  return new Promise((resolve) =>
    server.listen(0, "127.0.0.1", () => resolve(server)),
  );
}

describe("withoutBrowser", () => {
  it("fails when CI is set and skips otherwise", () => {
    const failed = family.withoutBrowser("chromium", { CI: "true" });
    assert.match(failed.problem, /chromium is not installed \(CI is set\)/);
    assert.equal(failed.skipped, undefined);
    for (const env of [{}, { CI: "" }]) {
      const skipped = family.withoutBrowser("chromium", env);
      assert.equal(skipped.skipped, "family: browser check skipped");
      assert.equal(skipped.problem, undefined);
    }
  });
});

describe("serve", () => {
  const site = join(dir, "site");
  mkdirSync(join(site, "docs"), { recursive: true });
  writeFileSync(join(site, "index.html"), "root");
  writeFileSync(join(site, "docs", "index.html"), "docs");
  writeFileSync(join(site, "page.html"), "page");
  writeFileSync(join(dir, "outside.html"), "outside");

  it("answers as a static host does", async () => {
    const server = await family.serve(site, 0);
    const { port } = server.address();
    const ask = (path) =>
      new Promise((resolve, reject) =>
        get({ host: "127.0.0.1", port, path }, (res) => {
          let body = "";
          res.on("data", (chunk) => (body += chunk));
          res.on("end", () => resolve([res.statusCode, body]));
        }).on("error", reject),
      );
    try {
      assert.deepEqual(await ask("/"), [200, "root"]);
      assert.deepEqual(await ask("/docs/"), [200, "docs"]);
      assert.deepEqual(await ask("/page"), [200, "page"]);
      assert.deepEqual(await ask("/missing"), [404, "not found"]);
      assert.deepEqual(await ask("/%2e%2e/outside"), [404, "not found"]);
      // A malformed escape is a bad request, not a crash.
      assert.deepEqual(await ask("/%E0%A4%A"), [400, "bad request"]);
      assert.deepEqual(await ask("/page"), [200, "page"]);
    } finally {
      server.close();
    }
  });
});

describe("dumpDom", () => {
  it("gives null when there is no such program", async () => {
    assert.equal(
      await family.dumpDom("about:blank", newProfile(), {
        chrome: join(dir, "missing"),
      }),
      null,
    );
  });

  it("fails after the cap and ends the browser's processes", async () => {
    const profile = newProfile();
    const start = Date.now();
    await assert.rejects(
      family.dumpDom("about:blank", profile, {
        chrome: fake,
        timeoutMs: 1000,
      }),
      /did not finish within 1000 ms/,
    );
    assert.ok(Date.now() - start < 10_000);
    assert.ok(await ended(pid(profile)), "the helper process is still running");
  });
});

describe("inBrowser", () => {
  const options = { chrome: fake, timeoutMs: 1500 };

  it("gives null when there is no such program", async () => {
    const answer = await family.inBrowser(newProfile(), async () => "unused", {
      chrome: join(dir, "missing"),
    });
    assert.equal(answer, null);
  });

  it("returns what the session returns", async () => {
    const server = await devtools("silent");
    process.env.FAKE_PORT = String(server.address().port);
    const profile = newProfile();
    try {
      const answer = await family.inBrowser(profile, async () => "done", {
        chrome: fake,
        timeoutMs: 5000,
      });
      assert.equal(answer, "done");
      assert.ok(await ended(pid(profile)));
    } finally {
      delete process.env.FAKE_PORT;
      server.stop();
    }
  });

  it("fails after the cap when the browser never answers", async () => {
    const server = await devtools("silent");
    process.env.FAKE_PORT = String(server.address().port);
    const profile = newProfile();
    const start = Date.now();
    try {
      await assert.rejects(
        family.inBrowser(
          profile,
          (send) => send("Target.createTarget"),
          options,
        ),
        /did not finish within 1500 ms/,
      );
      assert.ok(Date.now() - start < 10_000);
      assert.ok(await ended(pid(profile)));
    } finally {
      delete process.env.FAKE_PORT;
      server.stop();
    }
  });

  it("fails at once when the browser drops the connection", async () => {
    const server = await devtools("die");
    process.env.FAKE_PORT = String(server.address().port);
    const profile = newProfile();
    const start = Date.now();
    try {
      await assert.rejects(
        family.inBrowser(profile, (send) => send("Target.createTarget"), {
          chrome: fake,
          timeoutMs: 20_000,
        }),
        /(closed its DevTools socket|DevTools socket failed)/,
      );
      assert.ok(Date.now() - start < 10_000);
      assert.ok(await ended(pid(profile)));
    } finally {
      delete process.env.FAKE_PORT;
      server.stop();
    }
  });

  it("fails after the cap when the browser opens no port", async () => {
    const profile = newProfile();
    await assert.rejects(
      family.inBrowser(profile, async () => "unused", options),
      /did not finish within 1500 ms/,
    );
    assert.ok(await ended(pid(profile)));
  });
});

describe("buildFamily", () => {
  it("keeps the directory of a failed build and names it in the error", () => {
    let error;
    try {
      family.buildFamily(0, () => {});
    } catch (err) {
      error = err;
    }
    assert.ok(error, "the build did not fail");
    assert.match(error.message, /lock .* failed/);
    try {
      assert.ok(error.dir && existsSync(error.dir));
      assert.ok(existsSync(join(error.dir, "root", "docyard.toml")));
    } finally {
      if (error?.dir) rmSync(error.dir, { recursive: true, force: true });
    }
  });
});
