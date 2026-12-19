import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { readPublicDir } from "../../modules/runtime/server/publicDir";
import { readPublicFile } from "./publicFile";

let cwd: string;
let fetched: { path: string; baseURL?: string }[];

// A request whose Host header names another site.
const forged = (context: object = {}) => ({
  context,
  node: { req: { headers: { host: "attacker.example" } } },
});

beforeEach(() => {
  fetched = [];
  cwd = mkdtempSync(join(tmpdir(), "docyard-public-"));
  vi.spyOn(process, "cwd").mockReturnValue(cwd);
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => {
      throw new Error("the reader must not use the network");
    }),
  );
  vi.stubGlobal(
    "$fetch",
    vi.fn(async (path: string, options: { baseURL?: string } = {}) => {
      fetched.push({ path, baseURL: options.baseURL });
      if (path === "/docs/references.bib") return "served";
      throw new Error(`404 ${path}`);
    }),
  );
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  rmSync(cwd, { recursive: true, force: true });
});

describe("readPublicFile", () => {
  // The caller passes the public directory on disk where the server's own
  // fetch cannot reach the files: in development and while prerendering.
  it("reads the public directory on disk first when given it", async () => {
    mkdirSync(join(cwd, "public"));
    writeFileSync(join(cwd, "public", "references.bib"), "on disk");
    expect(
      await readPublicFile(
        forged(),
        "/references.bib",
        "/docs/",
        readPublicDir,
      ),
    ).toBe("on disk");
    expect(fetched).toEqual([]);
  });

  // Elsewhere a public folder in the working directory, such as a stale one
  // in an application's source root, is not the site's.
  it("reads no public directory on disk otherwise", async () => {
    mkdirSync(join(cwd, "public"));
    writeFileSync(join(cwd, "public", "references.bib"), "on disk");
    expect(await readPublicFile(forged(), "/references.bib", "/docs/")).toBe(
      "served",
    );
  });

  it("asks the server's own files by path, whatever the Host header says", async () => {
    expect(await readPublicFile(forged(), "/references.bib", "/docs/")).toBe(
      "served",
    );
    expect(fetched).toHaveLength(1);
    expect(fetched[0]!.path).toBe("/docs/references.bib");
    expect(JSON.stringify(fetched)).not.toContain("attacker");
  });

  it("reads Cloudflare's static assets at a fixed origin", async () => {
    const urls: string[] = [];
    const ASSETS = {
      fetch: async (url: URL) => {
        urls.push(url.href);
        return new Response("from assets");
      },
    };
    const event = forged({ cloudflare: { env: { ASSETS } } });
    expect(await readPublicFile(event, "/references.bib", "/")).toBe(
      "from assets",
    );
    expect(urls).toEqual(["https://assets.invalid/references.bib"]);
  });

  it("reads without a request", async () => {
    expect(await readPublicFile(undefined, "/references.bib", "/docs/")).toBe(
      "served",
    );
  });

  it("fails when no source has the file", async () => {
    await expect(
      readPublicFile(forged(), "/missing.bib", "/docs/"),
    ).rejects.toThrow("404 /docs/missing.bib");
  });
});
