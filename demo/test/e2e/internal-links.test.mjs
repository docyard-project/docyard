// Tests of the internal link check (internal-links.mjs).
//
//   node --test demo/test/e2e/internal-links.test.mjs
//
// No npm dependencies; plain Node ESM.

import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import {
  brokenLinks,
  linkDestination,
  markdownPageProblems,
  pageLinks,
} from "./internal-links.mjs";

// A build at a new folder; `put` writes one of its files.
function build() {
  const dir = mkdtempSync(join(tmpdir(), "internal-links-"));
  const put = (file, text) => {
    mkdirSync(dirname(join(dir, file)), { recursive: true });
    writeFileSync(join(dir, file), text);
  };
  return { dir, put };
}

test("reads a Markdown destination with balanced or escaped parentheses", () => {
  assert.equal(
    linkDestination("](/api/pkg/count(pets)) x", 2),
    "/api/pkg/count(pets)",
  );
  assert.equal(linkDestination("](/a_(b)_(c)#d)", 2), "/a_(b)_(c)#d");
  assert.equal(linkDestination("](/a\\)b)", 2), "/a)b");
  assert.equal(linkDestination("](<a b>)", 2), "a b");
  assert.deepEqual(
    pageLinks(
      "See [count](/api/pets/count(pets).md) and [x][r].\n\n[r]: /r.md\n",
      true,
    ),
    ["/api/pets/count(pets).md", "/r.md"],
  );
});

test("leaves out the links in fenced code", () => {
  assert.deepEqual(pageLinks("```md\n[a](/nowhere)\n```\n[b](/b)\n", true), [
    "/b",
  ]);
});

test("reports a link to no file, and a fragment to no place of an HTML page", () => {
  const dir = mkdtempSync(join(tmpdir(), "internal-links-"));
  const put = (file, text) => {
    mkdirSync(dirname(join(dir, file)), { recursive: true });
    writeFileSync(join(dir, file), text);
  };
  try {
    put(
      "api/pets/default.html",
      `<h3 id="m-sum_2Epets">sum.pets</h3><span id="m-a_2Eb/c"></span>` +
        `<a href="/api/pets/default#m-sum_2Epets">card</a>` +
        `<a href="/api/pets/default#m-a_2Eb/c">below</a>` +
        `<a href="/api/pets/default#m-gone">gone</a>` +
        `<a href="/api/pets/default/sum%2Epets">page</a>` +
        `<a href="/api/pets/JsonObject/%5Bkey%3A%20string%5D">signature</a>`,
    );
    put("api/pets/JsonObject/[key: string].html", "<p>signature</p>");
    // A Markdown file has no ids, so its fragments are not checked.
    put("api/pets/default.md", "[card](/api/pets/default.md#m-x)\n");
    const { broken, checked } = brokenLinks(dir);
    assert.equal(checked, 6);
    assert.deepEqual(broken.sort(), [
      "api/pets/default.html: /api/pets/default#m-gone (no id)",
      "api/pets/default.html: /api/pets/default/sum%2Epets",
    ]);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});

test("reads the links of the LLM files as Markdown", () => {
  const { dir, put } = build();
  try {
    put("guide.html", "<p>guide</p>");
    put("guide.md", "# Guide\n");
    put("llms.txt", "# Site\n\n- [Guide](/guide.md)\n- [Gone](/gone.md)\n");
    put("llms-full.txt", "# Guide\n\n[Away](/away)\n");
    const { broken } = brokenLinks(dir);
    assert.deepEqual(broken.sort(), [
      "llms-full.txt: /away",
      "llms.txt: /gone.md",
    ]);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});

test("reports Markdown that is HTML, and a page that does not link its Markdown", () => {
  const { dir, put } = build();
  const alternate = (href) =>
    `<link rel="alternate" type="text/markdown" href="${href}">`;
  try {
    put("index.html", alternate("https://x.org/docs/index.md"));
    put("index.md", "# Home\n");
    put("guide.html", alternate("https://x.org/docs/guide.md"));
    put("guide.md", "<!DOCTYPE html><html></html>");
    // Linked under another address.
    put("other.html", alternate("https://x.org/docs/guide.md"));
    put("other.md", "# Other\n");
    // A page at an address ending in a slash, and a name the address escapes.
    put("api/w/2.0/index.html", alternate("https://x.org/docs/api/w/2.0.md"));
    put("api/w/2.0.md", "# 2.0\n");
    put("api/a&b.html", alternate("https://x.org/docs/api/a%26b.md"));
    put("api/a&b.md", "# a&b\n");
    // An item named index below it, at an address of its own ending in a
    // slash: api/w/2.0/index.html is the version's page, not the item's.
    put(
      "api/w/2.0/index/index.html",
      alternate("https://x.org/docs/api/w/2.0/index.md"),
    );
    put("api/w/2.0/index.md", "# index\n");
    // No page has this file's address: a file of the project.
    put("notes.md", "# Notes\n");
    // A page that links Markdown the build did not write.
    put("lost.html", alternate("https://x.org/docs/lost.md"));
    assert.deepEqual(
      markdownPageProblems(dir, {
        base: "/docs/",
        origin: "https://x.org",
      }).sort(),
      [
        "guide.md: starts with <, not Markdown",
        "lost.html: alternate link to https://x.org/docs/lost.md, which is no file",
        "other.html: no alternate link to other.md",
      ],
    );
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
