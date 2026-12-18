import { describe, expect, it } from "vitest";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { fromMarkdown } from "mdast-util-from-markdown";
import { componentSyntax } from "../../test/fixtures/markdown/componentSyntax";
import { bodyToMarkdown, type ConvertContext } from "./content";

function context(overrides: Partial<ConvertContext> = {}): ConvertContext {
  return {
    path: "/page",
    crossrefs: new Map(),
    bibliography: [],
    csl: null,
    bibliographyPath: "/references",
    link: (href) => href,
    ...overrides,
  };
}

function md(value: MinimarkChild[], ctx = context()): string {
  return bodyToMarkdown(value, ctx);
}

function base64(text: string): string {
  return Buffer.from(text, "utf8").toString("base64");
}

function pre(code: string, language: string): MinimarkChild {
  return ["pre", { code, language }, ["code", {}, code]];
}

function katex(tex: string, display: boolean): MinimarkChild {
  const inner: MinimarkChild = [
    "span",
    { className: ["katex"] },
    [
      "span",
      { className: ["katex-mathml"] },
      [
        "math",
        { xmlns: "http://www.w3.org/1998/Math/MathML" },
        [
          "semantics",
          {},
          ["mrow", {}, ["mi", {}, "e"]],
          ["annotation", { encoding: "application/x-tex" }, tex],
        ],
      ],
    ],
    [
      "span",
      { className: ["katex-html"], ariaHidden: "true" },
      ["span", { className: ["base"] }, "e", ["span", {}, "iπ"]],
    ],
  ];
  return display ? ["span", { className: ["katex-display"] }, inner] : inner;
}

// Every input of this file, so the last test can check all their outputs.
const INPUTS = {
  calloutTitled: [
    [
      "docyard-callout",
      { type: "warning", title: "Mind the gap" },
      ["p", {}, "Body"],
    ],
  ],
  calloutPlain: [["docyard-callout", { type: "warning" }, ["p", {}, "Body"]]],
  calloutCollapsed: [
    [
      "docyard-callout",
      { type: "warning", collapse: "true" },
      ["p", {}, "Body"],
    ],
  ],
  calloutUnknown: [["docyard-callout", { type: "danger" }, ["p", {}, "Body"]]],
  code: [
    [
      "pre",
      {
        code: "print(1)\n",
        language: "python",
        filename: "run.py",
        className: "language-python shiki",
      },
      ["code", {}, "ignored"],
    ],
  ],
  codeWithFence: [pre("Write ```js\nin Markdown.\n", "md")],
  codeTabs: [
    [
      "code-tabs",
      { "match-label": "Python", "direct-label": "TypeScript" },
      ["template", { "v-slot:match": "" }, pre("a = 1\n", "python")],
      ["template", { "v-slot:direct": "" }, pre("const a = 1;\n", "ts")],
    ],
  ],
  tabs: [
    [
      "u-tabs",
      {
        ":items":
          '[{"label":"Overview","content":"Tabs switch."},{"label":"Install","content":"Run it."}]',
      },
    ],
  ],
  accordion: [
    [
      "u-accordion",
      {
        ":items":
          '[{"label":"Overview","content":"Tabs switch."},{"label":"Install","content":"Run it."}]',
      },
    ],
  ],
  steps: [
    [
      "docyard-steps",
      {},
      ["docyard-step", { title: "First" }, ["p", {}, "Body one"]],
      ["docyard-step", { title: "Second" }, ["p", {}, "Body two"]],
    ],
  ],
  inlineMath: [["p", {}, "Inline ", katex("e^{i\\pi}", false), " math."]],
  displayMath: [katex("e^{i\\pi} + 1 = 0", true)],
  mermaid: [pre("graph TD; A-->B\n", "mermaid")],
  footnote: [
    [
      "p",
      {},
      "Text",
      [
        "sup",
        {},
        [
          "a",
          {
            href: "#user-content-fn-1",
            id: "user-content-fnref-1",
            dataFootnoteRef: "",
            ariaDescribedBy: ["footnote-label"],
          },
          "1",
        ],
      ],
      " and more",
      [
        "sup",
        {},
        [
          "a",
          {
            href: "#user-content-fn-aside",
            id: "user-content-fnref-aside",
            dataFootnoteRef: "",
            ariaDescribedBy: ["footnote-label"],
          },
          "2",
        ],
      ],
      ".",
    ],
    [
      "section",
      { className: ["footnotes"], dataFootnotes: "" },
      ["h2", { className: ["sr-only"], id: "footnote-label" }, "Footnotes"],
      [
        "ol",
        {},
        [
          "li",
          { id: "user-content-fn-1" },
          [
            "p",
            {},
            "Note ",
            [
              "a",
              {
                href: "#user-content-fnref-1",
                dataFootnoteBackref: "",
                ariaLabel: "Back to reference 1",
                className: ["data-footnote-backref"],
              },
              "↩",
            ],
          ],
        ],
        [
          "li",
          { id: "user-content-fn-aside" },
          "Aside ",
          [
            "a",
            {
              href: "#user-content-fnref-aside",
              dataFootnoteBackref: "",
              className: ["data-footnote-backref"],
            },
            "↩",
          ],
        ],
      ],
    ],
  ],
  streamOutput: [
    ["docyard-notebook-output", { kind: "stream", data: base64("Hello,\n") }],
  ],
  htmlOutputPlain: [
    [
      "docyard-notebook-output",
      {
        kind: "html",
        data: base64("<table><tr><td>1</td></tr></table>"),
        plain: base64("   x\n0  1\n"),
      },
    ],
  ],
  htmlOutput: [
    [
      "docyard-notebook-output",
      { kind: "html", data: base64("<table><tr><td>1</td></tr></table>") },
    ],
  ],
  notebookMeta: [
    ["docyard-notebook-meta", { "last-run": "2026-12-01 09:30" }],
    ["docyard-notebook-badge", {}],
  ],
  notebookImage: [["img", { src: "/_nb/ab.png" }]],
  button: [["u-button", { label: "Go", to: "/guide" }]],
  buttonChildren: [["u-button", { to: "/guide" }, "Go"]],
  badge: [["u-badge", { label: "New" }]],
  kbd: [["p", {}, "Press ", ["u-kbd", { value: "K" }], "."]],
  separator: [["u-separator", { label: "End" }]],
  alert: [["u-alert", { title: "Heads up", description: "Text" }]],
  card: [
    [
      "u-card",
      {},
      ["template", { "v-slot:header": "" }, "Title"],
      ["p", {}, "Body"],
    ],
  ],
  cardTitle: [["u-card", { title: "Title" }, ["p", {}, "Body"]]],
  icon: [["u-icon", { name: "i-lucide-clock" }]],
  team: [
    ["docyard-team-grid", { ":members": '[{"name":"Ada","role":"Lead"}]' }],
  ],
  teamLinks: [
    [
      "docyard-team-grid",
      {
        ":members":
          '[{"name":"Ada","links":[{"icon":"i-x","href":"https://x.org/ada"},{"href":"/people/ada"}]}]',
      },
    ],
  ],
  timeline: [
    [
      "docyard-timeline",
      {
        ":milestones":
          '[{"date":"2024","title":"Start","description":"Began."}]',
      },
    ],
  ],
  contact: [
    [
      "docyard-contact-card",
      { ":contact": '{"email":"a@b.org","hours":"9 to 5"}' },
    ],
  ],
  blogCard: [
    [
      "docyard-blog-card",
      { path: "/blog/x", title: "X", description: "D", ":tags": '["a"]' },
    ],
  ],
  hero: [
    [
      "docyard-hero",
      {
        eyebrow: "E",
        title: "T",
        lead: "L",
        ":links": '[{"label":"Go","to":"/g"}]',
        terminal: "$ run",
      },
    ],
  ],
  licenses: [
    [
      "docyard-license-grid",
      {},
      ["docyard-license-card", { title: "Apache-2.0", link: "https://x/l" }],
    ],
  ],
  citeUs: [
    ["docyard-cite-us", { ":citation": '{"bibtex":"@misc{a, title={T}}"}' }],
  ],
  citeUsStructured: [
    [
      "docyard-cite-us",
      {
        ":citation":
          '{"structured":{"key":"doe2026","title":"Lorem","year":"2026"}}',
      },
    ],
  ],
  eyebrow: [["eyebrow", {}, "Label"]],
  eyebrowLabel: [["eyebrow", { label: "Label" }]],
  clientOnly: [["client-only", {}, ["p", {}, "Inside"]]],
  themePreset: [["theme-preset", {}]],
  rawHtml: [["div", { className: ["custom"] }, "x"]],
  rawDetails: [
    [
      "details",
      { open: true },
      ["summary", {}, "More"],
      ["p", {}, "A & B ", ["a", { href: "/x", dataTrack: "y" }, "x"]],
    ],
  ],
  rawDetailsCode: [
    [
      "details",
      {},
      ["summary", {}, "Show"],
      [
        "pre",
        {
          code: "a = 1\n\nb = 2\n",
          language: "python",
          className: "language-python shiki",
        },
        [
          "code",
          { __ignoreMap: "" },
          ["span", { class: "line" }, "a = 1"],
          "\n",
          ["span", { class: "line" }],
          "\n",
          ["span", { class: "line" }, "b = 2"],
        ],
      ],
    ],
  ],
  rawDivList: [
    [
      "div",
      { className: ["note"] },
      ["ul", {}, ["li", {}, "a"], ["li", {}, "b"]],
    ],
  ],
  rawInlinePre: [
    [
      "p",
      {},
      "See ",
      [
        "sup",
        {},
        ["pre", { code: "a < b\n\nc\n", language: "sh" }, ["code", {}, "x"]],
      ],
    ],
  ],
  rawWithComponents: [
    [
      "details",
      {},
      ["summary", {}, "More"],
      [
        "p",
        {},
        "Press ",
        ["u-kbd", { value: "K" }],
        " or ",
        ["u-badge", { label: "New" }],
        " and ",
        katex("e^{i\\pi} < 1", false),
        ".",
      ],
      katex("x", true),
    ],
  ],
  rawInline: [
    [
      "p",
      {},
      "Press ",
      ["kbd", {}, "Ctrl"],
      ", H",
      ["sub", {}, "2"],
      "O, x",
      ["sup", {}, "2"],
      ".",
    ],
  ],
  spacedInline: [
    [
      "p",
      {},
      "Press ",
      ["client-only", {}, ["u-kbd", { value: "meta" }]],
      " ",
      ["u-kbd", { value: "K" }],
      " to open search, a ",
      ["u-badge", { label: "New" }],
      " badge, and ",
      ["unknown-thing", {}],
      " more.",
    ],
  ],
  buttons: [
    ["u-button", { to: "/a" }, "A"],
    ["u-button", { to: "/b" }, "B"],
  ],
  links: [
    [
      "p",
      {},
      ["a", { href: "/guide#setup" }, "Guide"],
      " and ",
      ["img", { src: "/img/a.png", alt: "A" }],
    ],
  ],
} satisfies Record<string, MinimarkChild[]>;

describe("bodyToMarkdown", () => {
  it("writes a callout as a GitHub alert", () => {
    expect(md(INPUTS.calloutTitled)).toBe(
      "> [!WARNING]\n> **Mind the gap**\n>\n> Body\n",
    );
    expect(md(INPUTS.calloutPlain)).toBe("> [!WARNING]\n>\n> Body\n");
    expect(md(INPUTS.calloutCollapsed)).toBe(md(INPUTS.calloutPlain));
    expect(md(INPUTS.calloutUnknown)).toBe("> [!NOTE]\n>\n> Body\n");
    for (const type of ["note", "tip", "important", "warning", "caution"]) {
      expect(md([["docyard-callout", { type }, ["p", {}, "Body"]]])).toBe(
        `> [!${type.toUpperCase()}]\n>\n> Body\n`,
      );
    }
  });

  it("writes a code block with its language and filename", () => {
    expect(md(INPUTS.code)).toBe("`run.py`\n\n```python\nprint(1)\n```\n");
    expect(md(INPUTS.codeWithFence)).toBe(
      "````md\nWrite ```js\nin Markdown.\n````\n",
    );
  });

  it("writes every tab and item in order", () => {
    expect(md(INPUTS.codeTabs)).toBe(
      "**Python**\n\n```python\na = 1\n```\n\n**TypeScript**\n\n```ts\nconst a = 1;\n```\n",
    );
    expect(md(INPUTS.tabs)).toBe(
      "**Overview**\n\nTabs switch.\n\n**Install**\n\nRun it.\n",
    );
    expect(md(INPUTS.accordion)).toBe(
      "**Overview**\n\nTabs switch.\n\n**Install**\n\nRun it.\n",
    );
  });

  it("writes steps as an ordered list", () => {
    expect(md(INPUTS.steps)).toBe(
      "1. **First**\n\n   Body one\n\n2. **Second**\n\n   Body two\n",
    );
  });

  it("writes math from the TeX annotation", () => {
    expect(md(INPUTS.inlineMath)).toBe("Inline $e^{i\\pi}$ math.\n");
    expect(md(INPUTS.displayMath)).toBe("$$\ne^{i\\pi} + 1 = 0\n$$\n");
    for (const value of [INPUTS.inlineMath, INPUTS.displayMath]) {
      expect(md(value)).not.toContain("katex");
      expect(md(value)).not.toContain("<span");
    }
  });

  it("writes a mermaid diagram as a fence", () => {
    expect(md(INPUTS.mermaid)).toBe("```mermaid\ngraph TD; A-->B\n```\n");
  });

  it("writes footnotes as GFM footnotes", () => {
    const out = md(INPUTS.footnote);
    expect(out).toContain("Text[^1] and more[^aside].");
    expect(out).toContain("[^1]: Note\n");
    expect(out).toContain("[^aside]: Aside\n");
    expect(out).not.toContain("Footnotes");
    expect(out).not.toContain("↩");
  });

  it("writes notebook outputs", () => {
    expect(md(INPUTS.streamOutput)).toBe("```text\nHello,\n```\n");
    expect(md(INPUTS.htmlOutputPlain)).toBe("```text\n   x\n0  1\n```\n");
    expect(md(INPUTS.htmlOutput)).toBe(
      "```html\n<table><tr><td>1</td></tr></table>\n```\n",
    );
    expect(md(INPUTS.notebookMeta)).toBe("Last run: 2026-12-01 09:30\n");
    expect(md(INPUTS.notebookImage)).toBe("![](/_nb/ab.png)\n");
  });

  it("writes the Nuxt UI elements", () => {
    expect(md(INPUTS.button)).toBe("[Go](/guide)\n");
    expect(md(INPUTS.buttonChildren)).toBe("[Go](/guide)\n");
    expect(md(INPUTS.badge)).toBe("New\n");
    expect(md(INPUTS.kbd)).toBe("Press `K`.\n");
    expect(md(INPUTS.separator)).toBe("---\n");
    expect(md(INPUTS.alert)).toBe("> [!NOTE]\n> **Heads up**\n>\n> Text\n");
    expect(md(INPUTS.card)).toBe("**Title**\n\nBody\n");
    expect(md(INPUTS.cardTitle)).toBe("**Title**\n\nBody\n");
    expect(md(INPUTS.icon)).toBe("");
  });

  it("keeps the spaces around elements without content", () => {
    expect(md(INPUTS.spacedInline)).toBe(
      "Press `meta` `K` to open search, a New badge, and more.\n",
    );
    expect(md(INPUTS.buttons)).toBe("[A](/a) [B](/b)\n");
  });

  it("writes the template blocks of a body as headings and lists", () => {
    expect(md(INPUTS.team)).toContain("- Ada, Lead");
    expect(md(INPUTS.timeline)).toContain("- 2024: Start. Began.");
    const contact = md(INPUTS.contact);
    expect(contact).toContain("- Email: <a@b.org>");
    expect(contact).toContain("- Hours: 9 to 5");
    expect(md(INPUTS.blogCard)).toBe("[X](/blog/x): D\n");
    expect(md(INPUTS.hero)).toBe(
      "## T\n\nE\n\nL\n\n- [Go](/g)\n\n```text\n$ run\n```\n",
    );
    expect(md(INPUTS.licenses)).toContain("- [Apache-2.0](https://x/l)");
    expect(md(INPUTS.citeUs)).toBe("```bibtex\n@misc{a, title={T}}\n```\n");
    expect(md(INPUTS.citeUsStructured)).toContain("```bibtex\n@misc{doe2026,");
  });

  it("keeps the children of unknown elements", () => {
    expect(md(INPUTS.eyebrow)).toBe("Label\n");
    expect(md(INPUTS.eyebrowLabel)).toBe("Label\n");
    expect(md(INPUTS.clientOnly)).toBe("Inside\n");
    expect(md(INPUTS.themePreset)).toBe("");
  });

  it("keeps raw HTML", () => {
    expect(md(INPUTS.rawHtml)).toBe('<div class="custom">x</div>\n');
    expect(md(INPUTS.rawDetails)).toBe(
      "<details open>\n<summary>More</summary>\n\nA & B [x](/x)\n\n</details>\n",
    );
    expect(md(INPUTS.rawInline)).toBe(
      "Press <kbd>Ctrl</kbd>, H<sub>2</sub>O, x<sup>2</sup>.\n",
    );
    expect(md(INPUTS.rawWithComponents)).toBe(
      "<details>\n<summary>More</summary>\n\nPress `K` or New and $e^{i\\pi} < 1$.\n\n$$\nx\n$$\n\n</details>\n",
    );
    expect(md(INPUTS.rawInlinePre)).toBe(
      'See<sup><pre><code class="language-sh">a &lt; b&#10;&#10;c</code></pre></sup>\n',
    );
  });

  it("writes Markdown between the tags of a raw HTML block", () => {
    const details = md(INPUTS.rawDetailsCode);
    expect(details).toBe(
      "<details>\n<summary>Show</summary>\n\n```python\na = 1\n\nb = 2\n```\n\n</details>\n",
    );
    const parsed = fromMarkdown(details).children;
    expect(parsed.map((n) => n.type)).toEqual(["html", "code", "html"]);
    expect(parsed[1]).toMatchObject({
      lang: "python",
      value: "a = 1\n\nb = 2",
    });

    const div = md(INPUTS.rawDivList);
    expect(div).toBe('<div class="note">\n\n- a\n- b\n\n</div>\n');
    expect(fromMarkdown(div).children.map((n) => n.type)).toEqual([
      "html",
      "list",
      "html",
    ]);
  });

  it("passes every site address through the link function", () => {
    const ctx = context({ link: (href) => `@${href}` });
    expect(md(INPUTS.links, ctx)).toBe(
      "[Guide](@/guide#setup) and ![A](@/img/a.png)\n",
    );
    expect(md(INPUTS.button, ctx)).toBe("[Go](@/guide)\n");
    expect(md(INPUTS.blogCard, ctx)).toBe("[X](@/blog/x): D\n");
    expect(md(INPUTS.hero, ctx)).toContain("- [Go](@/g)");
    expect(md(INPUTS.notebookImage, ctx)).toBe("![](@/_nb/ab.png)\n");
    expect(md(INPUTS.teamLinks)).toBe(
      "- Ada (<https://x.org/ada>, [/people/ada](/people/ada))\n",
    );
    expect(md(INPUTS.teamLinks, ctx)).toBe(
      "- Ada ([https://x.org/ada](@https://x.org/ada), [/people/ada](@/people/ada))\n",
    );
    // Footnote links stay in the page.
    expect(md(INPUTS.footnote, ctx)).not.toContain("@");
  });

  it("writes only GitHub-flavored Markdown", () => {
    for (const [name, value] of Object.entries(INPUTS)) {
      const out = md(value);
      expect(componentSyntax(out), name).toEqual([]);
      expect(out, name).not.toMatch(
        /<docyard-|<u-|<object|data-docyard|katex|<span| code=|__ignoremap/i,
      );
    }
  });
});

describe("componentSyntax", () => {
  it("finds MDC blocks and component tags outside fenced code", () => {
    expect(componentSyntax("::docyard-callout\nx\n::\n")).toEqual([
      "::docyard-callout",
    ]);
    expect(componentSyntax("a <u-button> b\n")).toEqual(["a <u-button> b"]);
    expect(componentSyntax("Write `<u-button>` or ``<docyard-x>``.\n")).toEqual(
      [],
    );
    expect(
      componentSyntax("Use `a::b::C`.\n\n```rust\n::std::fmt\n```\n"),
    ).toEqual([]);
  });
});
