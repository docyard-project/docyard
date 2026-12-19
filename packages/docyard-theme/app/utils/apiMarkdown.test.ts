import { describe, expect, it } from "vitest";
import { parseMarkdown } from "@nuxtjs/mdc/runtime";
import {
  apiParserOptions,
  finalizeProse,
  firstParagraphPlain,
  guardMarkdown,
  inlineToPlain,
  parseProse,
  plainProse,
  proseKey,
  resolveProseHref,
  stripPrompts,
  type MdcNode,
  type MdcRoot,
} from "./apiMarkdown";
import type { ApiMount } from "./apiRoute";

const PKG: ApiMount = { name: "pkg", version: null, site: null };

async function render(text: string, api: ApiMount = PKG): Promise<MdcRoot> {
  const { body } = await parseMarkdown(
    guardMarkdown(text),
    apiParserOptions() as never,
  );
  return finalizeProse(body as MdcNode, api);
}

function walk(node: MdcNode, visit: (n: MdcNode) => void) {
  visit(node);
  for (const child of node.children ?? []) walk(child, visit);
}

function tags(root: MdcNode): string[] {
  const out: string[] = [];
  walk(root, (n) => n.tag && out.push(n.tag));
  return out;
}

function textOf(root: MdcNode): string {
  let out = "";
  walk(root, (n) => {
    if (n.type === "text") out += n.value;
  });
  return out;
}

describe("resolveProseHref", () => {
  it("maps docyard links to the API's routes and keeps fragments", () => {
    expect(resolveProseHref("docyard:pkg.Class.method", PKG)).toBe(
      "/api/pkg/Class/method",
    );
    expect(resolveProseHref("docyard:pkg", PKG)).toBe("/api/pkg");
    expect(resolveProseHref("docyard:pkg.A#m-b", PKG)).toBe("/api/pkg/A#m-b");
  });

  it("maps docyard links into the page's own API version", () => {
    const v20: ApiMount = { name: "pkg", version: "v2.0", site: null };
    expect(resolveProseHref("docyard:pkg.A", v20)).toBe("/api/pkg/v2.0/A");
    expect(resolveProseHref("docyard:pkg", v20)).toBe("/api/pkg/v2.0/");
    const past: ApiMount = { name: "pkg", version: null, site: "v1.0" };
    expect(resolveProseHref("docyard:pkg.A", past)).toBe("/v1.0/api/pkg/A");
  });

  // No build has a page for an item whose name holds a character no route
  // can carry (see apiLinkHref).
  it("leads a docyard link to an item without a page to its card", () => {
    const link = "docyard:pkg.A.%5BSymbol%2Eiterator%5D";
    const card = "/api/pkg/A#m-_5BSymbol_2Eiterator_5D";
    expect(resolveProseHref(link, PKG)).toBe(card);
    // The fragment named a place on the item's own page.
    expect(resolveProseHref(`${link}#x`, PKG)).toBe(card);
    expect(resolveProseHref("docyard:pkg.A#m-b", PKG)).toBe("/api/pkg/A#m-b");
  });

  it("keeps web, mail, and fragment links", () => {
    expect(resolveProseHref("https://example.org/x", PKG)).toBe(
      "https://example.org/x",
    );
    expect(resolveProseHref("mailto:a@b.c", PKG)).toBe("mailto:a@b.c");
    expect(resolveProseHref("#section", PKG)).toBe("#section");
  });

  it.each([
    "javascript:alert(1)",
    "  JaVa\tScRiPt:alert(1)",
    "data:text/html,<script>1</script>",
    "vbscript:x",
    "//evil.example/x",
    "./relative",
    "docyard:",
    "",
  ])("drops %j", (href) => {
    expect(resolveProseHref(href, PKG)).toBeNull();
  });
});

describe("stripPrompts", () => {
  it("keeps what a reader would type", () => {
    const transcript = [
      ">>> q = JobQueue()",
      ">>> for j in q:",
      "...     print(j)",
      "job-1",
      "",
      ">>> q.size",
      "0",
    ].join("\n");
    expect(stripPrompts(transcript)).toBe(
      ["q = JobQueue()", "for j in q:", "    print(j)", "q.size", ""].join(
        "\n",
      ),
    );
  });

  it("leaves code without prompts alone", () => {
    expect(stripPrompts("a = 1\nb = 2\n")).toBe("a = 1\nb = 2\n");
  });
});

describe("safe rendering of hostile prose", () => {
  const hostile = [
    'Hello <script>alert(1)</script> <img src=x onerror=alert(1)> <a href="javascript:alert(1)">x</a>',
    '::callout\nboom\n::\n\n:docyard-hero{title="x"}',
    "[js](javascript:alert(1)) [ok](docyard:pkg.A) ![pic](https://example.org/p.png)",
  ].join("\n\n");

  it("emits no script, image, component, or inline handler", async () => {
    const root = await render(hostile);
    const seen = tags(root);
    expect(seen).not.toContain("script");
    expect(seen).not.toContain("img");
    expect(seen).not.toContain("callout");
    expect(seen).not.toContain("docyard-hero");
    walk(root, (n) => {
      for (const key of Object.keys(n.props ?? {})) {
        expect(key.toLowerCase().startsWith("on")).toBe(false);
      }
      expect(String(n.props?.href ?? "")).not.toMatch(/^javascript:/i);
    });
  });

  it("keeps component syntax as literal text", async () => {
    const root = await render("::callout\nboom\n::");
    expect(tags(root)).toEqual(["p"]);
    expect(textOf(root)).toContain("::callout");
  });

  it("rewrites docyard links and drops the unsafe ones", async () => {
    const root = await render("[js](javascript:alert(1)) [ok](docyard:pkg.A)");
    const links: Record<string, unknown>[] = [];
    walk(root, (n) => n.tag === "a" && links.push(n.props ?? {}));
    expect(links).toEqual([{}, { href: "/api/pkg/A" }]);
  });

  it("opens web links in a new tab safely", async () => {
    const root = await render("[x](https://example.org)");
    const link = root.children[0]?.children?.[0];
    expect(link?.props).toMatchObject({
      href: "https://example.org",
      target: "_blank",
      rel: "noopener noreferrer",
    });
  });

  it("turns the site's own syntax into plain text", async () => {
    const root = await render("Costs $5 and $10, see :smile: and @dataclass.");
    expect(textOf(root)).toBe("Costs $5 and $10, see :smile: and @dataclass.");
  });

  it("does not read a leading thematic break as front matter", async () => {
    const root = await render("---\ntitle: x\n---\nbody");
    expect(textOf(root)).toContain("title: x");
    expect(textOf(root)).toContain("body");
  });

  it("drops heading ids and shifts shallow headings to level 4", async () => {
    const root = await render("# One\n\n#### Notes");
    const headings: MdcNode[] = [];
    walk(root, (n) => /^h\d$/.test(n.tag ?? "") && headings.push(n));
    expect(headings.map((h) => h.tag)).toEqual(["h4", "h4"]);
    expect(headings.every((h) => !("id" in (h.props ?? {})))).toBe(true);
  });

  it("renders a generic type written the way the extractors escape it", async () => {
    // The Go schema package escapes a "<" that could start HTML with a backslash.
    const root = await render(
      "Returns `Vec<T>` and Foo\\<T>, then Box\\<dyn Area>.",
    );
    expect(textOf(root)).toBe("Returns Vec<T> and Foo<T>, then Box<dyn Area>.");
    expect(tags(root)).toEqual(["p", "code"]);
  });

  it("keeps fenced code with its language and strips prompts from the copy text", async () => {
    const root = await render("```pycon\n>>> a = 1\n>>> a\n1\n```");
    const pre = root.children.find((n) => n.tag === "pre");
    expect(pre?.props).toMatchObject({ language: "pycon", code: "a = 1\na\n" });
  });

  it("keeps tables", async () => {
    const root = await render("| a | b |\n| - | - |\n| 1 | 2 |");
    expect(tags(root)).toContain("table");
    expect(tags(root)).toContain("td");
  });
});

describe("apiParserOptions", () => {
  it("switches off every plugin that reads site syntax and keeps the highlighter", () => {
    const options = apiParserOptions();
    expect(options.remark.plugins).toMatchObject({
      "remark-mdc": false,
      "remark-math": false,
      "docyard-cite": false,
    });
    expect(options.rehype.plugins).toMatchObject({
      "rehype-raw": false,
      "rehype-katex": false,
    });
    expect(options.rehype.plugins).not.toHaveProperty("highlight");
    expect(options.rehype.options.allowDangerousHtml).toBe(false);
  });

  it("passes a highlighter through", () => {
    const highlighter = async () => ({});
    expect(apiParserOptions(highlighter).highlight?.highlighter).toBe(
      highlighter,
    );
    expect(apiParserOptions()).not.toHaveProperty("highlight");
  });
});

describe("finalizeProse", () => {
  it("unwraps unknown elements and drops dangerous ones", () => {
    const tree: MdcNode = {
      type: "root",
      children: [
        {
          type: "element",
          tag: "section",
          props: { onClick: "x()", id: "a" },
          children: [
            { type: "text", value: "kept" },
            {
              type: "element",
              tag: "script",
              props: {},
              children: [{ type: "text", value: "gone" }],
            },
          ],
        },
        {
          type: "element",
          tag: "style",
          props: {},
          children: [{ type: "text", value: "css" }],
        },
      ],
    };
    const out = finalizeProse(tree, PKG);
    expect(out.children.map((c) => c.tag ?? c.value)).toEqual([
      "kept",
      "style",
    ]);
  });

  it("removes a nested style element", () => {
    const out = finalizeProse(
      {
        type: "root",
        children: [
          {
            type: "element",
            tag: "p",
            props: {},
            children: [
              { type: "element", tag: "style", props: {}, children: [] },
            ],
          },
        ],
      },
      PKG,
    );
    expect(tags(out)).toEqual(["p"]);
  });
});

describe("parseProse", () => {
  it("parses each distinct string once and falls back to text on failure", async () => {
    let calls = 0;
    const out = await parseProse(
      ["a", "a", "boom", "  "],
      PKG,
      async (text) => {
        calls += 1;
        if (text === "boom") throw new Error("nope");
        return { body: plainProse(text) };
      },
    );
    expect(calls).toBe(2);
    expect(Object.keys(out).sort()).toEqual(
      [proseKey("a"), proseKey("boom")].sort(),
    );
    expect(textOf(out[proseKey("boom")]!)).toBe("boom");
  });
});

describe("proseKey", () => {
  it("is stable and separates different strings", () => {
    expect(proseKey("abc")).toBe(proseKey("abc"));
    expect(proseKey("abc")).not.toBe(proseKey("abd"));
    expect(proseKey("")).not.toBe(proseKey(" "));
  });
});

describe("plain text of Markdown", () => {
  it("strips inline markup and decodes the extractors' entities", () => {
    expect(
      inlineToPlain(
        "Plan a run of `job` with **care**, see [Queue](docyard:p.Q).",
      ),
    ).toBe("Plan a run of job with care, see Queue.");
    expect(inlineToPlain("A &lt;b&gt; &amp; c")).toBe("A <b> & c");
  });

  it("takes the first prose paragraph", () => {
    expect(
      firstParagraphPlain("#### Notes\n\nFirst *one*\nstill.\n\nSecond."),
    ).toBe("First one still.");
    expect(firstParagraphPlain("```py\nx\n```")).toBe("");
  });
});
