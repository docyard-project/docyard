import { readFileSync } from "node:fs";
import type { Nodes } from "mdast";
import { describe, expect, it } from "vitest";
import { parseBibTeX, type BibEntry } from "../../app/utils/bibtex";
import {
  collectCrossrefs,
  type CrossrefEntry,
} from "../../app/utils/crossrefIndex";
import {
  DEFAULT_BIBLIOGRAPHY_PATH,
  formatBibEntry,
  formatInlineCite,
} from "../../app/utils/csl";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { fromMarkdown } from "mdast-util-from-markdown";
import { componentSyntax } from "../../test/fixtures/markdown/componentSyntax";
import { bodyToMarkdown, type ConvertContext } from "./content";
import { linkRewriter } from "./links";

function context(overrides: Partial<ConvertContext> = {}): ConvertContext {
  return {
    path: "/page",
    crossrefs: new Map(),
    bibliographies: new Map(),
    csl: null,
    bibliographyPath: "/references",
    link: (href) => href,
    familySites: [],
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
  familySites: [["docyard-family-sites", {}]],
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
  crossRefFigure: [
    ["p", {}, "See ", ["docyard-cross-ref", { target: "fig-flow" }], "."],
  ],
  crossRefEquation: [["docyard-cross-ref", { target: "eq-euler" }]],
  crossRefUnknown: [["docyard-cross-ref", { target: "fig-none" }]],
  equation: [
    ["docyard-equation", { id: "eq-euler" }, katex("e^{i\\pi} + 1 = 0", true)],
  ],
  figure: [
    [
      "docyard-figure",
      { id: "fig-flow", src: "/img/flow.svg", alt: "The flow" },
    ],
  ],
  tableFloat: [
    [
      "docyard-table",
      { id: "tbl-formats", caption: "Formats" },
      [
        "table",
        {},
        ["thead", {}, ["tr", {}, ["th", {}, "Format"], ["th", {}, "Use"]]],
        ["tbody", {}, ["tr", {}, ["td", {}, "md"], ["td", {}, "prose"]]],
      ],
    ],
  ],
  citeSmith: [
    ["p", {}, "As shown ", ["docyard-cite", { bib: "smith2023" }], "."],
  ],
  citeTwice: [
    ["p", {}, "First ", ["docyard-cite", { bib: "jones2020" }], "."],
    ["p", {}, "Then ", ["docyard-cite", { bib: "smith2023 jones2020" }], "."],
  ],
  bibliography: [
    ["p", {}, "First ", ["docyard-cite", { bib: "jones2020" }], "."],
    ["p", {}, "Then ", ["docyard-cite", { bib: "smith2023" }], "."],
    ["bibliography", {}],
  ],
  fullBibliography: [
    ["p", {}, "Only ", ["docyard-cite", { bib: "jones2020" }], "."],
    ["full-bibliography", {}],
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

  describe("the sites of the family", () => {
    const sites = (items: ConvertContext["familySites"]) =>
      md(INPUTS.familySites, context({ familySites: items }));

    it("lists the members in file order, a description after a colon", () => {
      expect(
        sites([
          {
            label: "Laco",
            to: "https://docs.khws.io/laco/",
            description: "Flexible configuration system.",
            icon: "i-lucide-box",
          },
          { label: "Expath", to: "https://docs.khws.io/expath/" },
        ]),
      ).toBe(
        "- [Laco](https://docs.khws.io/laco/): Flexible configuration system.\n- [Expath](https://docs.khws.io/expath/)\n",
      );
    });

    it("writes an address as the root's docyard.toml has it", () => {
      expect(sites([{ label: "A", to: "https://docs.khws.io/a" }])).toBe(
        "- [A](https://docs.khws.io/a)\n",
      );
    });

    it("writes nothing without members", () => {
      expect(md(INPUTS.familySites)).toBe("");
      expect(sites([])).toBe("");
      expect(
        sites([
          { label: "", to: "https://docs.khws.io/a/" },
          { label: "B", to: "" },
        ]),
      ).toBe("");
    });

    it("keeps the surrounding body", () => {
      expect(
        md(
          [["p", {}, "Before"], ...INPUTS.familySites, ["p", {}, "After"]],
          context({ familySites: [{ label: "A", to: "https://x.org/a/" }] }),
        ),
      ).toBe("Before\n\n- [A](https://x.org/a/)\n\nAfter\n");
    });

    it("escapes what would break the link or the line", () => {
      const out = sites([
        {
          label: "A [b] *c*",
          to: "https://example.org/a b/(c)/<d>/é",
          description: "Line one\n  line *two* [x](y)",
        },
        { label: "Two\nlines", to: "https://example.org/b%20c/" },
      ]);
      expect(out).toBe(
        "- [A \\[b\\] \\*c\\*](https://example.org/a%20b/%28c%29/%3Cd%3E/%C3%A9): Line one line \\*two\\* \\[x]\\(y)\n- [Two lines](https://example.org/b%20c/)\n",
      );
      const tree = fromMarkdown(out);
      const list = tree.children[0] as Extract<Nodes, { type: "list" }>;
      expect(list.children).toHaveLength(2);
      const first = (
        list.children[0]!.children[0] as Extract<Nodes, { type: "paragraph" }>
      ).children[0] as Extract<Nodes, { type: "link" }>;
      expect(first.url).toBe(
        "https://example.org/a%20b/%28c%29/%3Cd%3E/%C3%A9",
      );
    });
  });

  // A block's props as a page writes them, of another shape than the
  // component reads: the Markdown leaves them out rather than failing.
  it("writes template blocks whose props have another shape", () => {
    const blocks: MinimarkChild[] = [
      ["docyard-team-grid", { ":members": '{"name":"Ada"}' }],
      ["docyard-team-grid", { ":members": '[null,"Ada",{"links":"x"}]' }],
      ["docyard-timeline", { ":milestones": '{"title":"Start"}' }],
      ["docyard-timeline", { ":milestones": "[null,3]" }],
      ["docyard-contact-card", { ":contact": '{"links":"x"}' }],
      ["docyard-contact-card", { ":contact": '{"links":{"to":"/x"}}' }],
      ["docyard-hero", { ":links": '{"to":"/x"}', ":specs": '{"a":1}' }],
      ["docyard-hero", { ":image": "[1]", ":badge": '{"to":"/b"}' }],
      ["docyard-cite-us", { ":citation": '{"bibtex":5}' }],
    ];
    for (const block of blocks) {
      const out = md([block, ["p", {}, "After"]]);
      expect(out, JSON.stringify(block)).toContain("After");
      expect(out, JSON.stringify(block)).not.toContain("undefined");
      expect(out, JSON.stringify(block)).not.toContain("[object Object]");
    }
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

const SMITH: BibEntry = {
  key: "smith2023",
  type: "book",
  author: "Smith, John",
  title: "Dolor Sit Amet",
  publisher: "Example Press",
  year: "2023",
};
const JONES: BibEntry = {
  key: "jones2020",
  type: "article",
  author: "Jones, Jane",
  title: "Graphs of things",
  journal: "Journal of Graphs",
  volume: "3",
  pages: "1--9",
  year: "2020",
};

// A site with three numbered floats on /guide, a bibliography in file order
// smith2023 then jones2020, and Markdown for every page.
function floatsContext(overrides: Partial<ConvertContext> = {}) {
  return context({
    path: "/other",
    crossrefs: new Map<string, CrossrefEntry>([
      ["fig-flow", { kind: "fig", number: 2, path: "/guide" }],
      ["eq-euler", { kind: "eq", number: 3, path: "/guide" }],
      ["tbl-formats", { kind: "tbl", number: 1, path: "/guide" }],
    ]),
    bibliographies: new Map([[DEFAULT_BIBLIOGRAPHY_PATH, [SMITH, JONES]]]),
    bibliographyPath: "",
    link: linkRewriter({
      base: "/",
      origin: "",
      markdownLink: (path: string) => ({ path, api: path.startsWith("/api/") }),
      isPage: () => false,
    }),
    ...overrides,
  });
}

// A body followed by a bibliography block, so its citations have targets.
function listed(value: MinimarkChild[]): MinimarkChild[] {
  return [...value, ["bibliography", {}]];
}

// The text of a Markdown document as a reader sees it, escapes resolved.
function texts(markdown: string): string {
  const out: string[] = [];
  const walk = (node: Nodes) => {
    if (node.type === "text") out.push(node.value);
    if ("children" in node) node.children.forEach(walk);
  };
  walk(fromMarkdown(markdown));
  return out.join("");
}

// The text and target of every link in a Markdown document.
function links(markdown: string): { text: string; url: string }[] {
  const out: { text: string; url: string }[] = [];
  const plain = (node: Nodes): string =>
    "value" in node
      ? node.value
      : "children" in node
        ? node.children.map(plain).join("")
        : "";
  const walk = (node: Nodes) => {
    if (node.type === "link") out.push({ text: plain(node), url: node.url });
    if ("children" in node) node.children.forEach(walk);
  };
  walk(fromMarkdown(markdown));
  return out;
}

describe("numbers, citations, and bibliographies", () => {
  it("writes a cross-reference with the HTML's text", () => {
    const ctx = floatsContext();
    expect(md(INPUTS.crossRefFigure, ctx)).toBe(
      "See [Figure 2](/guide.md#fig-flow).\n",
    );
    expect(md(INPUTS.crossRefEquation, ctx)).toBe(
      "[Equation 3](/guide.md#eq-euler)\n",
    );
    expect(md(INPUTS.crossRefUnknown, ctx)).toBe("?@fig-none\n");
    // A target in the page itself stays in the page.
    expect(md(INPUTS.crossRefFigure, floatsContext({ path: "/guide" }))).toBe(
      "See [Figure 2](#fig-flow).\n",
    );
  });

  it("numbers an equation", () => {
    // The anchor is a block of its own before the formula, so it does not
    // join the math, and links reach it.
    expect(md(INPUTS.equation, floatsContext())).toBe(
      '<a id="eq-euler"></a>\n\n$$\ne^{i\\pi} + 1 = 0 \\tag{3}\n$$\n',
    );
    expect(md(INPUTS.equation, context())).toBe(
      '<a id="eq-euler"></a>\n\n$$\ne^{i\\pi} + 1 = 0 \\tag{?}\n$$\n',
    );
  });

  it("writes a figure and its caption", () => {
    expect(md(INPUTS.figure, floatsContext())).toBe(
      '![The flow](/img/flow.svg)\n\n<a id="fig-flow"></a>*Figure 2: The flow*\n',
    );
    expect(
      md(
        [["docyard-figure", { id: "fig-flow", src: "/img/flow.svg" }]],
        floatsContext(),
      ),
    ).toBe('![](/img/flow.svg)\n\n<a id="fig-flow"></a>*Figure 2*\n');
    expect(
      md(INPUTS.figure, floatsContext({ link: (href) => `@${href}` })),
    ).toContain("(@/img/flow.svg)");
  });

  it("writes a table float", () => {
    const out = md(INPUTS.tableFloat, floatsContext());
    expect(
      out.startsWith('<a id="tbl-formats"></a>*Table 1: Formats*\n\n|'),
    ).toBe(true);
    expect(out).toContain("| md");
  });

  it("writes citations in the site's style", () => {
    const plain = md(listed(INPUTS.citeSmith), floatsContext({ csl: null }));
    expect(plain).toContain("(#ref-smith2023)");
    expect(links(plain)).toEqual([
      { text: "[smith2023]", url: "#ref-smith2023" },
    ]);

    const ieee = md(listed(INPUTS.citeTwice), floatsContext({ csl: "ieee" }));
    expect(links(ieee)).toEqual([
      { text: "[1]", url: "#ref-jones2020" },
      { text: "[2]", url: "#ref-smith2023" },
      { text: "[1]", url: "#ref-jones2020" },
    ]);
    // Keys of one citation are separated as in the HTML.
    expect(ieee).toMatch(/\(#ref-smith2023\), \[/);

    const apa = md(listed(INPUTS.citeSmith), floatsContext({ csl: "apa" }));
    expect(links(apa)).toEqual([
      { text: formatInlineCite(SMITH, "apa", 1), url: "#ref-smith2023" },
    ]);

    // A key missing from the bibliography reads as its key, without a link:
    // the bibliography block lists no entry for it.
    const missing = md(
      listed([["docyard-cite", { bib: "nobody" }]]),
      floatsContext({ csl: "apa" }),
    );
    expect(links(missing)).toEqual([]);
    expect(texts(missing)).toBe("[nobody]");
    // A references page of the site keeps the link.
    expect(
      links(
        md(
          [["docyard-cite", { bib: "nobody" }]],
          floatsContext({ bibliographyPath: "/references" }),
        ),
      ),
    ).toEqual([{ text: "[nobody]", url: "/references.md#ref-nobody" }]);

    // A references page of its own goes through the link function.
    const page = md(
      INPUTS.citeSmith,
      floatsContext({ bibliographyPath: "/references" }),
    );
    expect(page).toContain("(/references.md#ref-smith2023)");
  });

  it("writes a citation without a link when nothing lists its entry", () => {
    // No bibliography block on the page and no references page:
    // `#ref-smith2023` would have no target.
    const plain = md(INPUTS.citeSmith, floatsContext({ csl: null }));
    expect(links(plain)).toEqual([]);
    expect(texts(plain)).toBe("As shown [smith2023].");

    const ieee = md(INPUTS.citeTwice, floatsContext({ csl: "ieee" }));
    expect(links(ieee)).toEqual([]);
    expect(texts(ieee)).toBe("First [1].Then [2], [1].");
  });

  it("writes the bibliography of the page", () => {
    const ieee = md(INPUTS.bibliography, floatsContext({ csl: "ieee" }));
    expect(ieee).toContain(
      "## References\n\n" +
        `- <a id="ref-jones2020"></a>[1] ${formatBibEntry(JONES, "ieee")}\n` +
        `- <a id="ref-smith2023"></a>[2] ${formatBibEntry(SMITH, "ieee")}\n`,
    );
    expect(ieee.endsWith(formatBibEntry(SMITH, "ieee") + "\n")).toBe(true);
    // The number shows once, in the label.
    expect(ieee).toContain(
      '- <a id="ref-jones2020"></a>[1] J. Jones, "Graphs of things,"',
    );

    // Styles without numbers label each entry with its key.
    const apa = md(INPUTS.bibliography, floatsContext({ csl: "apa" }));
    expect(apa).toContain(
      `- <a id="ref-jones2020"></a>[jones2020] ${formatBibEntry(JONES, "apa")}\n`,
    );

    // The full bibliography lists the file in its order, cited entries
    // keeping their numbers and the others numbered after them.
    const full = md(INPUTS.fullBibliography, floatsContext({ csl: "ieee" }));
    expect(full).toContain(
      `- <a id="ref-smith2023"></a>[2] ${formatBibEntry(SMITH, "ieee")}\n` +
        `- <a id="ref-jones2020"></a>[1] ${formatBibEntry(JONES, "ieee")}\n`,
    );
    expect(full).not.toContain("## ");
    const fullPlain = md(INPUTS.fullBibliography, floatsContext());
    expect(fullPlain).toContain(
      `- <a id="ref-smith2023"></a>[smith2023] ${formatBibEntry(SMITH, null)}\n` +
        `- <a id="ref-jones2020"></a>[jones2020] ${formatBibEntry(JONES, null)}\n`,
    );
  });

  it("follows the title and path of a bibliography", () => {
    const cite: MinimarkChild = ["p", {}, ["docyard-cite", { bib: "x2" }]];
    const other: BibEntry = { key: "x2", type: "misc", title: "Other" };
    const ctx = floatsContext({
      bibliographies: new Map([
        [DEFAULT_BIBLIOGRAPHY_PATH, [SMITH, JONES]],
        ["/other.bib", [other]],
      ]),
    });
    // A key found only in the block's own file links to its entry there.
    expect(
      links(md([cite, ["bibliography", { path: "/other.bib" }]], ctx)),
    ).toEqual([{ text: "[x2]", url: "#ref-x2" }]);
    // A block whose file did not load lists nothing to link to.
    expect(
      links(md([cite, ["bibliography", { path: "/gone.bib" }]], ctx)),
    ).toEqual([]);
    expect(
      md([cite, ["bibliography", { path: "/other.bib", title: "Works" }]], ctx),
    ).toContain(
      `## Works\n\n- <a id="ref-x2"></a>[x2] ${formatBibEntry(other, null)}\n`,
    );
    expect(
      md([cite, ["bibliography", { path: "/other.bib", title: "" }]], ctx),
    ).not.toContain("## ");
    // A file that did not load reads as in the HTML.
    expect(md([cite, ["bibliography", { path: "/gone.bib" }]], ctx)).toContain(
      "The references failed to load.",
    );
    // A page that cites nothing has no bibliography.
    expect(md([["bibliography", {}]], ctx)).toBe("");
  });

  it("escapes the HTML and links of a bibliography entry", () => {
    const odd: BibEntry = {
      key: "odd",
      type: "misc",
      title: "Use <b>tags</b> and [x](y) with a\\b",
    };
    const out = md(
      [
        ["p", {}, ["docyard-cite", { bib: "odd" }]],
        ["full-bibliography", {}],
      ],
      floatsContext({
        bibliographies: new Map([[DEFAULT_BIBLIOGRAPHY_PATH, [odd]]]),
      }),
    );
    const tree = fromMarkdown(out);
    const item = tree.children.at(-1);
    expect(item?.type).toBe("list");
    expect(links(out).map((l) => l.url)).toEqual(["#ref-odd"]);
    const html: string[] = [];
    const texts: string[] = [];
    const walk = (node: Nodes) => {
      if (node.type === "html") html.push(node.value);
      if (node.type === "text") texts.push(node.value);
      if ("children" in node) node.children.forEach(walk);
    };
    walk(item!);
    expect(html).toEqual(['<a id="ref-odd">', "</a>"]);
    expect(texts.join("")).toContain('"Use <b>tags</b> and [x](y) with a\\b."');
  });
});

// The stored bodies of four demo pages, exported from a demo build.
const DEMO_PAGES = ["components", "quarto", "notebook", "markdoc"] as const;

function demoPage(name: string): MinimarkChild[] {
  const url = new URL(
    `../../test/fixtures/markdown/${name}.json`,
    import.meta.url,
  );
  return JSON.parse(readFileSync(url, "utf8")) as MinimarkChild[];
}

// The anchors GitHub gives the headings of a document.
function headingSlugs(markdown: string): string[] {
  const out: string[] = [];
  const plain = (node: Nodes): string =>
    "value" in node
      ? node.value
      : "children" in node
        ? node.children.map(plain).join("")
        : "";
  const walk = (node: Nodes) => {
    if (node.type === "heading") {
      out.push(
        plain(node)
          .toLowerCase()
          .replace(/[^\p{L}\p{N}\s_-]/gu, "")
          .replace(/\s/g, "-"),
      );
    }
    if ("children" in node) node.children.forEach(walk);
  };
  walk(fromMarkdown(markdown));
  return out;
}

// Text outside fenced code, so a code sample may show MDC block syntax.
function outsideFences(markdown: string): string {
  return markdown.replace(/^(`{3,}|~{3,}).*\n[\s\S]*?^\1[ \t]*$/gm, "");
}

describe("demo pages", () => {
  it("converts the demo's pages", () => {
    const crossrefs: Record<string, CrossrefEntry> = {};
    const bodies = Object.fromEntries(
      DEMO_PAGES.map((name) => [name, demoPage(name)]),
    );
    for (const name of DEMO_PAGES) {
      collectCrossrefs(bodies[name], {}, `/${name}`, crossrefs);
    }
    const bib = parseBibTeX(
      readFileSync(
        new URL("../../test/fixtures/markdown/references.bib", import.meta.url),
        "utf8",
      ),
    );
    const out: Record<string, string> = {};
    const fragmentCount: Record<string, number> = {};
    for (const name of DEMO_PAGES) {
      out[name] = bodyToMarkdown(bodies[name]!, {
        path: `/${name}`,
        crossrefs: new Map(Object.entries(crossrefs)),
        bibliographies: new Map([[DEFAULT_BIBLIOGRAPHY_PATH, bib]]),
        csl: null,
        bibliographyPath: "",
        familySites: [],
        link: linkRewriter({
          base: "/",
          origin: "",
          markdownLink: (path: string) => ({
            path,
            api: path.startsWith("/api/"),
          }),
          isPage: () => false,
        }),
      });
      expect(componentSyntax(out[name]), name).toEqual([]);
      expect(out[name], name).not.toMatch(/<docyard-|<u-|katex|<span/);
      expect(outsideFences(out[name]), name).not.toMatch(/^::/m);
      // Every link into the page itself reaches an anchor or a heading.
      const targets = new Set([
        ...[...out[name].matchAll(/ id="([^"]+)"/g)].map((m) => m[1]),
        ...headingSlugs(out[name]),
      ]);
      const fragments = links(out[name])
        .map((l) => l.url)
        .filter((url) => url.startsWith("#"))
        .map((url) => decodeURIComponent(url.slice(1)));
      fragmentCount[name] = fragments.length;
      expect(
        fragments.filter((id) => !targets.has(id)),
        name,
      ).toEqual([]);
    }
    expect(fragmentCount.components).toBeGreaterThan(5);
    expect(fragmentCount.markdoc).toBeGreaterThan(2);
    expect(out.components).toContain("> [!NOTE]");
    expect(out.components).toContain("```mermaid\n");
    expect(out.components).toContain("[Figure 1](#fig-placeholder)");
    expect(out.markdoc).toContain("[Figure 1](#fig-markdoc)");
    // Quarto cites without a bibliography block, so its labels are text.
    expect(out.quarto).not.toContain("#ref-");
    expect(texts(out.quarto)).toContain("[docyard2026]");
    expect(out.notebook).toContain("```text\n");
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
