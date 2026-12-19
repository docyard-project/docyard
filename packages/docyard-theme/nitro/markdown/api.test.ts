import { describe, expect, it } from "vitest";
import type { DocyardFile, DocyardItem } from "../../app/types/docyard-api";
import { idSlug } from "../../app/utils/apiId";
import { groupMembers } from "../../app/utils/apiMembers";
import { buildApiView, indexApiFile } from "../../app/utils/apiView";
import { paramName } from "../../app/utils/apiParams";
import { apiIdHref, type ApiMount } from "../../app/utils/apiRoute";
import {
  makeFile,
  openApiLikeFile,
  pythonLikeFile,
} from "../../test/fixtures/apiFiles";
import { componentSyntax } from "../../test/fixtures/markdown/componentSyntax";
import {
  DEMO_APIS,
  demoApi,
  type DemoApi,
} from "../../test/fixtures/markdown/demoApis";
import { apiPageToMarkdown, escapeText, type ApiPageInput } from "./api";
import { linkRewriter } from "./links";

const md = (href: string) => {
  const hash = href.indexOf("#");
  return hash === -1
    ? `${href}.md`
    : `${href.slice(0, hash)}.md${href.slice(hash)}`;
};

function mountOf(file: DocyardFile, version: string | null = null): ApiMount {
  return { name: file.name, version, site: null };
}

function input(
  file: DocyardFile,
  slug: string[],
  overrides: Partial<ApiPageInput> = {},
): ApiPageInput {
  const index = indexApiFile(file);
  return {
    index,
    view: buildApiView(index, slug),
    mount: mountOf(file),
    versions: null,
    contentPage: null,
    specUrl: null,
    link: md,
    ...overrides,
  };
}

function page(
  file: DocyardFile,
  slug: string[],
  overrides: Partial<ApiPageInput> = {},
): string {
  const out = apiPageToMarkdown(input(file, slug, overrides));
  expect(out, slug.join("/")).not.toBeNull();
  return out!;
}

const files = new Map<DemoApi, DocyardFile>(
  DEMO_APIS.map((name) => [name, demoApi(name)]),
);
const demo = (name: DemoApi) => files.get(name)!;

function item(file: DocyardFile, test: (it: DocyardItem) => boolean) {
  const found = file.items.find(test);
  expect(found).toBeDefined();
  return found!;
}

const escapeRegExp = (text: string) =>
  text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// A list item one level or more below the top, linking `name` to `href`.
function nestedLine(name: string, href: string): RegExp {
  return new RegExp(
    `\\n {2,}- \\[${escapeRegExp(name)}\\]\\(${escapeRegExp(href)}\\)`,
  );
}

// Each part is in the output, and they come in the given order.
function inOrder(out: string, parts: string[]) {
  const at = parts.map((part) => {
    const position = out.indexOf(part);
    expect(position, part).toBeGreaterThanOrEqual(0);
    return position;
  });
  expect(at).toEqual([...at].sort((a, b) => a - b));
}

// The text of a `## <label>` section, up to the next `##` heading.
function section(out: string, label: string): string {
  const start = out.indexOf(`\n## ${label}\n`);
  expect(start, label).toBeGreaterThanOrEqual(0);
  const rest = out.slice(start + 1);
  const end = rest.indexOf("\n## ");
  return end === -1 ? rest : rest.slice(0, end);
}

describe("apiPageToMarkdown", () => {
  it("writes a Python function", () => {
    const file = demo("docyard_demo_py");
    const fn = item(
      file,
      (it) => it.kind === "function" && (it.params?.length ?? 0) >= 2,
    );
    const out = page(file, idSlug(fn.id));
    expect(out.startsWith(`# ${fn.path.join(".")}\n`)).toBe(true);
    expect(out).toContain("```python\n" + fn.signature + "\n```");
    const params = section(out, "Parameters");
    expect(params).toContain("| Name | Type | Default | Description |");
    for (const p of fn.params!) {
      expect(params).toContain(`| \`${paramName(p)}\` |`);
    }
    const rows = params.split("\n").filter((l) => l.startsWith("| `"));
    expect(rows).toHaveLength(fn.params!.length);
  });

  it("uses the API's fence language", () => {
    const rust = demo("docyard_demo_rs");
    const rs = item(rust, (it) => it.kind === "function" && !!it.signature);
    expect(page(rust, idSlug(rs.id))).toContain("```rust\n");

    const ts = demo("docyard-demo-ts");
    const fn = item(ts, (it) => it.kind === "function" && !!it.signature);
    expect(page(ts, idSlug(fn.id))).toContain("```ts\n");

    const widgets = demo("widgets");
    const op = item(widgets, (it) => it.kind === "operation");
    expect(page(widgets, idSlug(op.id))).toContain(
      `\`\`\`http\n${op.http!.method} ${op.http!.route}\n\`\`\``,
    );
  });

  it("links members to their pages", () => {
    const file = demo("docyard-demo-ts");
    const index = indexApiFile(file);
    const cls = item(
      file,
      (it) =>
        it.kind === "class" &&
        (index.children.get(it.id) ?? []).length >= 3 &&
        (index.children.get(it.id) ?? []).every((m) =>
          /^[A-Za-z0-9]+$/.test(m.name),
        ),
    );
    const mount = mountOf(file);
    const out = page(file, idSlug(cls.id));
    const view = buildApiView(index, idSlug(cls.id));
    const groups = groupMembers(cls.kind, view.members);
    expect(groups.length).toBeGreaterThan(0);
    for (const group of groups) {
      const text = section(out, group.label);
      for (const m of group.items) {
        expect(text).toContain(`- [${m.name}](${md(apiIdHref(mount, m.id))})`);
      }
    }
  });

  it("escapes Markdown in member names", () => {
    const file = pythonLikeFile();
    const out = page(file, ["Queue"]);
    expect(out).toContain(
      `- [\\_\\_init\\_\\_](${md(apiIdHref(mountOf(file), "pkg.Queue.__init__"))})`,
    );
  });

  // No build has a page for an item whose name holds a character no route
  // can carry (see apiLinkHref), so the Markdown links to the Markdown of
  // its parent's page, which lists it, as the HTML links to its card there.
  // A Markdown file has no card anchors, so the fragment goes.
  it("links a member without a page of its own to its parent's Markdown", () => {
    const file = makeFile("typescript", "pkg", [
      { id: "pkg", kind: "module" },
      { id: "pkg.Iterable", kind: "interface" },
      { id: "pkg.Iterable.%5BSymbol%2Eiterator%5D", kind: "method" },
      { id: "pkg.Iterable.%5Bkey%3A%20string%5D", kind: "field" },
      {
        id: "pkg.use",
        kind: "function",
        summary: "See [it](docyard:pkg.Iterable.%5BSymbol%2Eiterator%5D).",
      },
    ]);
    const link = linkRewriter({
      base: "/",
      origin: "",
      markdownLink: (path: string) => ({ path, api: path.startsWith("/api/") }),
      isPage: () => true,
    });
    const own = (slug: string[]) =>
      apiPageToMarkdown(input(file, slug, { link }))!;
    const card = "/api/pkg/Iterable.md";
    const members = own(["Iterable"]);
    expect(members).toContain(`(${card})`);
    expect(members).not.toContain("/api/pkg/Iterable/%5BSymbol%2Eiterator%5D");
    // An index signature has a page of its own.
    expect(members).toContain("(/api/pkg/Iterable/%5Bkey%3A%20string%5D.md)");
    expect(members).not.toContain("#m-");
    expect(own(["use"])).toContain(`[it](${card})`);
  });

  it("rewrites docyard links", () => {
    const file = makeFile("python", "pkg", [
      { id: "pkg", kind: "module" },
      { id: "pkg.Queue", kind: "class", summary: "A queue." },
      {
        id: "pkg.use",
        kind: "function",
        description: [
          "See [the queue](docyard:pkg.Queue).",
          "Also [this](<docyard:pkg.Queue>) and <docyard:pkg.Queue>.",
          "Code `[x](docyard:pkg.Queue)` stays.",
          "Call [put](docyard:pkg.Queue#m-put(x)) (then more).",
          "",
          "```md",
          "[y](docyard:pkg.Queue)",
          "```",
          "",
          "[ref]: docyard:pkg.Queue",
        ].join("\n"),
        params: [
          {
            name: "q",
            kind: "positional",
            type: "Queue",
            doc: "A [queue](docyard:pkg.Queue#m-put).",
          },
        ],
        sections: [{ kind: "notes", markdown: "Bad [link](docyard:) stays." }],
      },
    ]);
    const out = page(file, ["use"]);
    expect(out).toContain("See [the queue](/api/pkg/Queue.md).");
    expect(out).toContain(
      "Also [this](/api/pkg/Queue.md) and [docyard:pkg.Queue](/api/pkg/Queue.md).",
    );
    expect(out).toContain("Code `[x](docyard:pkg.Queue)` stays.");
    expect(out).toContain(
      "Call [put](</api/pkg/Queue.md#m-put(x)>) (then more).",
    );
    expect(out).toContain("```md\n[y](docyard:pkg.Queue)\n```");
    expect(out).toContain("[ref]: /api/pkg/Queue.md");
    expect(out).toContain("A [queue](/api/pkg/Queue.md#m-put).");
    expect(out).toContain("Bad [link](docyard:) stays.");
  });

  it("links the names inside a type", () => {
    const file = makeFile("python", "pkg", [
      { id: "pkg", kind: "module" },
      { id: "pkg.Job", kind: "class" },
      {
        id: "pkg.run",
        kind: "function",
        params: [{ name: "jobs", kind: "positional", type: "list[Job]" }],
        returns: { type: "Job | None" },
        refs: [{ text: "Job", id: "pkg.Job" }],
      },
    ]);
    const out = page(file, ["run"]);
    expect(out).toContain("| `jobs` | `list[`[`Job`](/api/pkg/Job.md)`]` |");
    expect(out).toContain("| [`Job`](/api/pkg/Job.md)` \\| None` |");
  });

  it("shows each member's signature on an item page, not under the index's modules", () => {
    const file = demo("docyard_demo_py");
    const index = indexApiFile(file);
    const cls = item(
      file,
      (it) =>
        it.kind === "class" &&
        (index.children.get(it.id) ?? []).some((m) => m.signature),
    );
    const mount = mountOf(file);
    const out = page(file, idSlug(cls.id));
    for (const m of index.children.get(cls.id)!.filter((m) => m.signature)) {
      const line = out
        .split("\n")
        .findIndex((l) =>
          l.startsWith(
            `- [${escapeText(m.name)}](${md(apiIdHref(mount, m.id))})`,
          ),
        );
      expect(line, m.id).toBeGreaterThan(0);
      expect(out.split("\n")[line + 1]!.startsWith("  `")).toBe(true);
    }
    // On the index, the items listed under a module have no signature line.
    const lines = page(file, []).split("\n");
    const nested = lines.findIndex((l) => /^ {2}- \[/.test(l));
    expect(nested).toBeGreaterThan(0);
    for (const [i, l] of lines.entries()) {
      if (/^ {2,}- \[/.test(l)) expect(lines[i + 1] ?? "").not.toMatch(/^ +`/);
    }
  });

  it("lists an index", () => {
    const file = demo("docyard_demo_py");
    const mount = mountOf(file);
    const out = page(file, []);
    expect(out.startsWith(`# ${file.title || file.name}\n`)).toBe(true);
    const modules = file.items.filter(
      (it) => it.kind === "module" && it.id !== file.root,
    );
    expect(modules.length).toBeGreaterThan(1);
    for (const m of modules) {
      expect(out).toContain(`](${md(apiIdHref(mount, m.id))})`);
    }
    // A module's items are listed under it, one level deeper.
    const nested = modules.find((m) => m.parent !== file.root)!;
    expect(out).toMatch(
      nestedLine(nested.name, md(apiIdHref(mount, nested.id))),
    );
    const fn = item(
      file,
      (it) =>
        it.kind === "function" &&
        it.parent !== file.root &&
        file.items.find((p) => p.id === it.parent)?.kind === "module",
    );
    expect(out).toMatch(nestedLine(fn.name, md(apiIdHref(mount, fn.id))));
  });

  it("links an item named index at its own Markdown address", () => {
    const file = demo("docyard_demo_rs");
    const named = item(file, (it) => it.name === "index");
    const mount = mountOf(file);
    expect(apiIdHref(mount, named.id)).toMatch(/\/index\/$/);
    const link = linkRewriter({
      base: "/",
      origin: "",
      markdownLink: (path: string) => ({ path, api: path.startsWith("/api/") }),
      isPage: () => true,
    });
    const out = page(file, [], { link });
    expect(out).toContain(`](/api/${file.name}/index.md)`);
    expect(out).not.toMatch(/\/index\/(?:\.md)?\)/);
  });

  it("names the archived site version under the title", () => {
    const file = demo("docyard_demo_py");
    const mount = { name: file.name, version: null, site: "v1" };
    const link = linkRewriter({
      base: "/",
      origin: "",
      markdownLink: (path: string) => ({ path, api: path.startsWith("/api/") }),
      isPage: () => true,
    });
    const line = `You are viewing archived docs for **v1**. [View latest](/api/${file.name}.md)`;
    const archived = { slug: "v1", latestPath: `/api/${file.name}` };
    const index = page(file, [], { mount, link, archived });
    expect(index.split("\n\n").slice(1, 2)).toEqual([line]);
    const cls = item(file, (it) => it.kind === "class");
    const itemPage = page(file, idSlug(cls.id), { mount, link, archived });
    expect(itemPage.split("\n\n")[1]).toBe(line);
    // With a hand-written page, the line follows its description.
    const written = page(file, [], {
      mount,
      link,
      archived,
      contentPage: "Intro.",
      contentTitle: "Overview",
      contentDescription: "About it.",
    });
    expect(written).toContain(`# Overview\n\n> About it.\n\n${line}\n\nIntro.`);
    expect(page(file, [], { mount, link })).not.toContain("archived docs");
  });

  it("lists an OpenAPI index by tag", () => {
    const file = demo("widgets");
    const out = page(file, [], { specUrl: "/docyard/widgets.openapi.yaml" });
    expect(out.startsWith(`# ${file.title}\n`)).toBe(true);
    expect(out).toContain("](/docyard/widgets.openapi.yaml)");
    const tags = file.items
      .filter((it) => it.kind === "module" && it.subkind === "tag")
      .map((it) => it.name);
    expect(tags.length).toBeGreaterThan(1);
    const at = tags.map((tag) => out.indexOf(`\n## ${tag}\n`));
    for (const position of at) expect(position).toBeGreaterThan(0);
    expect(at).toEqual([...at].sort((a, b) => a - b));
    const op = item(file, (it) => it.kind === "operation");
    expect(out).toContain(
      `[\`${op.http!.method} ${op.http!.route}\`](${md(apiIdHref(mountOf(file), op.id))})`,
    );
    // A server's description stays in its list item: its first paragraph
    // on the item's line, any further one (such as the text of the server's
    // variables) indented below it, so paragraphs do not run together.
    const servers = section(out, "Servers");
    expect(servers.match(/^- `/gm)).toHaveLength(file.servers!.length);
    expect(servers).toContain(
      "- `https://api.example.com/v1`: Production\n\n  The API version segment. `version` is one of `v1` (default), `v2`.\n",
    );
    expect(servers).toContain(
      "- `https://staging.example.com/v1`: Staging, reset every night\n",
    );
  });

  it("writes an operation's request, responses, and authentication", () => {
    const file = demo("widgets");
    const op = item(
      file,
      (it) =>
        !!it.http?.request &&
        !!it.http.responses?.length &&
        !!it.http.security?.length,
    );
    const out = page(file, idSlug(op.id));
    inOrder(out, [
      "## Request body",
      `\`${op.http!.request!.content![0]!.mediaType}\``,
      "## Responses",
      `### ${op.http!.responses![0]!.status}`,
      "## Authentication",
      `- \`${op.http!.security![0]!.schemes[0]!.name}\``,
    ]);
  });

  it("writes a deprecation and where an alias is defined", () => {
    const file = demo("docyard_demo_rs");
    const old = item(file, (it) => !!it.deprecated?.message && !!it.signature);
    const out = page(file, idSlug(old.id));
    inOrder(out, ["> **Deprecated**", "```rust\n"]);
    const alias = item(file, (it) => !!it.aliasOf && !!it.signature);
    expect(page(file, idSlug(alias.id))).toContain(`Defined in [\``);
  });

  it("gives an untagged operation a heading of its own", () => {
    const out = page(openApiLikeFile(), [], { specUrl: "/spec.yaml" });
    const other = out.indexOf("\n## Other operations\n");
    expect(other).toBeGreaterThan(out.indexOf("\n## Admin Tools\n"));
    expect(out.indexOf("`GET /ping`")).toBeGreaterThan(other);
  });

  it("puts a hand-written page first", () => {
    // The hand-written page replaces the header's kind, summary, and facts;
    // the root's description and the blocks follow the rule.
    const file = makeFile("python", "pkg", [
      {
        id: "pkg",
        kind: "module",
        subkind: "package",
        summary: "The package.",
        description: "Root description.",
        source: { file: "pkg/__init__.py", line: 1 },
      },
      { id: "pkg.Queue", kind: "class", summary: "A queue." },
    ]);
    const out = page(file, [], {
      contentPage: "Intro text\n",
      contentTitle: "Overview",
    });
    expect(
      out.startsWith("# Overview\n\nIntro text\n\n---\n\nRoot description.\n"),
    ).toBe(true);
    expect(out).toContain("\n## Classes\n");
    expect(out).not.toContain("The package.");
    expect(out).not.toContain("Package");
    expect(out).not.toContain("Source:");
    // Without a title of its own, the page keeps the API's.
    expect(page(file, [], { contentPage: "Intro text" })).toMatch(
      /^# pkg\n\nIntro text\n/,
    );
  });

  it("quotes a hand-written page's description under its title", () => {
    const file = pythonLikeFile();
    const out = page(file, [], {
      contentPage: "Intro text",
      contentTitle: "Overview",
      contentDescription: "One *line*",
    });
    expect(
      out.startsWith("# Overview\n\n> One \\*line\\*\n\nIntro text\n\n---\n"),
    ).toBe(true);
    // Only a hand-written page brings its description.
    expect(page(file, [], { contentDescription: "One line" })).not.toContain(
      "One line",
    );
    expect(
      page(file, [], { contentPage: "Intro text", contentDescription: " " }),
    ).toMatch(/^# pkg\n\nIntro text\n/);
  });

  it("shows no hand-written page on an OpenAPI index", () => {
    const file = demo("widgets");
    const out = page(file, [], {
      contentPage: "Intro text",
      contentTitle: "Overview",
      contentDescription: "One line",
      specUrl: "/spec.yaml",
    });
    expect(out.startsWith(`# ${file.title}\n`)).toBe(true);
    expect(out).not.toContain("Intro text");
    expect(out).not.toContain("One line");
    expect(out).not.toContain("\n---\n");
  });

  it("names the version", () => {
    const file = pythonLikeFile();
    const out = page(file, ["Queue"], {
      mount: { name: "pkg", version: "2.0", site: null },
    });
    expect(out.split("\n")[2]).toBe("Class in pkg, version 2.0");
    expect(page(file, ["Queue"]).split("\n")[2]).toBe("Class in pkg");
  });

  it("names a version as the version selector does", () => {
    const file = pythonLikeFile();
    const out = page(file, [], {
      mount: { name: "pkg", version: "v3.0", site: null },
      versions: {
        latest: "v2.0",
        versions: [
          {
            slug: "v3.0",
            version: "v3.0.0-rc.1",
            unreleased: false,
            prerelease: true,
          },
          { slug: "v2.0", version: "v2.0.3", unreleased: false },
        ],
      },
    });
    expect(out.split("\n")[2]).toBe("Package, version v3.0 · pre-release");
  });

  it("stays small", () => {
    let longest = 0;
    for (const name of DEMO_APIS) {
      const file = demo(name);
      const index = indexApiFile(file);
      const slugs = [[], ...file.items.map((it) => idSlug(it.id))];
      for (const slug of slugs) {
        const out = apiPageToMarkdown({
          ...input(file, slug),
          index,
          specUrl: "/spec.yaml",
        });
        expect(out, `${name} ${slug.join("/")}`).not.toBeNull();
        longest = Math.max(longest, new TextEncoder().encode(out!).length);
        expect(out).not.toContain("<span");
        expect(out).not.toContain("](docyard:");
        expect(componentSyntax(out!), `${name} ${slug.join("/")}`).toEqual([]);
      }
    }
    expect(longest).toBeLessThan(20_000);
  });

  it("returns null for an unknown item", () => {
    expect(apiPageToMarkdown(input(pythonLikeFile(), ["nope"]))).toBeNull();
  });
});
