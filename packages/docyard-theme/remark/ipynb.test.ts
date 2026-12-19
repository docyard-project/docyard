import { describe, it, expect, vi } from "vitest";
import {
  NotebookMetadataError,
  normalizeIpynbFile,
  notebookFrontMatter,
  notebookToMarkdown,
  stripIpynbMeta,
  type Notebook,
} from "./ipynb";

const decode = (b64: string) => Buffer.from(b64, "base64").toString("utf8");
const dataAttr = (md: string) => /data="([^"]*)"/.exec(md)?.[1] ?? "";
const noop = () => "/_nb/x.png";

describe("normalizeIpynbFile", () => {
  it("rewrites a .ipynb id and extension to .md", () => {
    const file = { id: "content:nb/demo.ipynb", extension: ".ipynb" };
    normalizeIpynbFile(file);
    expect(file).toEqual({ id: "content:nb/demo.md", extension: ".md" });
  });

  it("leaves non-notebook files unchanged", () => {
    const file = { id: "content:docs/x.md", extension: ".md" };
    normalizeIpynbFile(file);
    expect(file).toEqual({ id: "content:docs/x.md", extension: ".md" });
  });
});

describe("notebookToMarkdown", () => {
  const codeCell = (source: string, outputs: unknown[] = []): Notebook => ({
    cells: [{ cell_type: "code", source, outputs: outputs as never }],
  });

  it("emits a fenced code block with the detected language", () => {
    const nb: Notebook = {
      metadata: { kernelspec: { language: "r" } },
      cells: [{ cell_type: "code", source: "1 + 1" }],
    };
    const md = notebookToMarkdown(nb, { emitAsset: noop });
    expect(md).toContain("```r\n1 + 1\n```");
  });

  it("defaults to python when language metadata is absent", () => {
    const md = notebookToMarkdown(codeCell("x = 1"), { emitAsset: noop });
    expect(md).toContain("```python\nx = 1\n```");
  });

  it("hides the code when #| echo: false", () => {
    const md = notebookToMarkdown(
      codeCell("#| echo: false\nsecret()", [
        { output_type: "stream", name: "stdout", text: "hi" },
      ]),
      { emitAsset: noop },
    );
    expect(md).not.toContain("secret()");
    expect(md).toContain('kind="stream"');
  });

  it("honors directives with Windows (CRLF) line endings", () => {
    const md = notebookToMarkdown(
      codeCell("#| echo: false\r\nsecret()", [
        { output_type: "stream", name: "stdout", text: "hi" },
      ]),
      { emitAsset: noop },
    );
    expect(md).not.toContain("secret()");
    expect(md).toContain('kind="stream"');
  });

  it("scans past hyphenated directives to honor echo/output", () => {
    const md = notebookToMarkdown(
      codeCell('#| fig-cap: "a plot"\n#| echo: false\nsecret()', [
        { output_type: "stream", name: "stdout", text: "hi" },
      ]),
      { emitAsset: noop },
    );
    expect(md).not.toContain("secret()");
    expect(md).not.toContain("fig-cap");
    expect(md).toContain('kind="stream"');
  });

  it("accepts Python-style capitalized directive values", () => {
    const md = notebookToMarkdown(
      codeCell("#| echo: False\nsecret()", [
        { output_type: "stream", name: "stdout", text: "hi" },
      ]),
      { emitAsset: noop },
    );
    expect(md).not.toContain("secret()");
  });

  it("extracts gif/webp image outputs as base64 assets", () => {
    const emitAsset = vi.fn(() => "/_nb/x.gif");
    notebookToMarkdown(
      codeCell("anim()", [
        { output_type: "display_data", data: { "image/gif": "R0lG" } },
      ]),
      { emitAsset },
    );
    expect(emitAsset).toHaveBeenCalledWith("R0lG", "gif");
  });

  it("extracts svg outputs as raw XML (base64-encoded), not as base64 input", () => {
    const emitAsset = vi.fn(() => "/_nb/x.svg");
    const svg = "<svg><rect/></svg>";
    notebookToMarkdown(
      codeCell("plot()", [
        { output_type: "display_data", data: { "image/svg+xml": svg } },
      ]),
      { emitAsset },
    );
    expect(emitAsset).toHaveBeenCalledWith(
      Buffer.from(svg, "utf8").toString("base64"),
      "svg",
    );
  });

  it("returns an empty string for a null/non-object notebook", () => {
    expect(notebookToMarkdown(null as never, { emitAsset: noop })).toBe("");
  });

  it("hides outputs when #| output: false", () => {
    const md = notebookToMarkdown(
      codeCell("#| output: false\nplot()", [
        { output_type: "stream", name: "stdout", text: "noise" },
      ]),
      { emitAsset: noop },
    );
    expect(md).toContain("plot()");
    expect(md).not.toContain("docyard-notebook-output");
  });

  it("renders a stream output with a base64 round-trip", () => {
    const md = notebookToMarkdown(
      codeCell("print('hi')", [
        { output_type: "stream", name: "stdout", text: ["hello\n", "world"] },
      ]),
      { emitAsset: noop },
    );
    expect(md).toContain('kind="stream"');
    expect(decode(dataAttr(md))).toBe("hello\nworld");
  });

  it("extracts an image output via emitAsset and emits an <img>", () => {
    const emitAsset = vi.fn(() => "/_nb/abc.png");
    const md = notebookToMarkdown(
      codeCell("plot()", [
        { output_type: "display_data", data: { "image/png": "Zm9v" } },
      ]),
      { emitAsset },
    );
    expect(emitAsset).toHaveBeenCalledWith("Zm9v", "png");
    expect(md).toContain("![](/_nb/abc.png)");
  });

  it("prefers html over plain text and tags it kind=html", () => {
    const md = notebookToMarkdown(
      codeCell("df", [
        {
          output_type: "execute_result",
          data: { "text/html": "<table></table>", "text/plain": "<table>" },
        },
      ]),
      { emitAsset: noop },
    );
    expect(md).toContain('kind="html"');
    expect(decode(dataAttr(md))).toBe("<table></table>");
  });

  it("falls back to text/plain as kind=result", () => {
    const md = notebookToMarkdown(
      codeCell("2 + 2", [
        { output_type: "execute_result", data: { "text/plain": "4" } },
      ]),
      { emitAsset: noop },
    );
    expect(md).toContain('kind="result"');
    expect(decode(dataAttr(md))).toBe("4");
  });

  it("passes markdown cells through verbatim", () => {
    const md = notebookToMarkdown(
      { cells: [{ cell_type: "markdown", source: "# Title\n\nSee @fig-a." }] },
      { emitAsset: noop },
    );
    expect(md).toContain("# Title\n\nSee @fig-a.");
  });

  it("ignores raw cells", () => {
    const md = notebookToMarkdown(
      { cells: [{ cell_type: "raw", source: "raw stuff" }] },
      { emitAsset: noop },
    );
    expect(md).not.toContain("raw stuff");
  });

  it("emits a last-run meta block when a timestamp is present", () => {
    const md = notebookToMarkdown(
      {
        metadata: { papermill: { end_time: "2026-06-17T10:00:00Z" } },
        cells: [],
      },
      { emitAsset: noop },
    );
    expect(md).toContain(
      '::docyard-notebook-meta{last-run="2026-06-17T10:00:00Z"}',
    );
  });

  it("omits the meta block when no timestamp is present", () => {
    const md = notebookToMarkdown({ cells: [] }, { emitAsset: noop });
    expect(md).not.toContain("docyard-notebook-meta");
  });

  it("copies the page keys from notebook metadata", () => {
    const off = notebookToMarkdown(
      { metadata: { docyard: { markdown: false, llms: false } }, cells: [] },
      { emitAsset: noop },
    );
    expect(off.startsWith("---\nmarkdown: false\nllms: false\n---\n\n")).toBe(
      true,
    );
    const on = notebookToMarkdown(
      { metadata: { docyard: { llms: true, unlisted: true } }, cells: [] },
      { emitAsset: noop },
    );
    expect(on.startsWith("---\nunlisted: true\nllms: true\n---\n\n")).toBe(
      true,
    );
    const all = notebookFrontMatter({
      metadata: {
        docyard: {
          page_actions: false,
          llms: true,
          markdown: true,
          unlisted: false,
        },
      },
    });
    expect(all).toBe(
      "---\nunlisted: false\nmarkdown: true\nllms: true\npage_actions: false\n---\n\n",
    );
  });

  it("keeps a key that is not a boolean, so the check can name it", () => {
    const md = notebookToMarkdown(
      { metadata: { docyard: { markdown: "no" } }, cells: [] },
      { emitAsset: noop },
    );
    expect(md).toContain('markdown: "no"');
  });

  // A Markdown page that sets a key to null fails the build; so does a
  // notebook, through the same check of the front matter.
  it("omits a key the notebook does not set, and keeps one set to null", () => {
    const md = notebookFrontMatter({
      metadata: { docyard: { llms: false, markdown: null } },
    });
    expect(md).toBe("---\nmarkdown: null\nllms: false\n---\n\n");
  });

  it("rejects docyard metadata that is not an object", () => {
    for (const docyard of ["no", [], null, 5, true]) {
      expect(
        () => notebookFrontMatter({ metadata: { docyard } }),
        String(docyard),
      ).toThrow(NotebookMetadataError);
      expect(() => notebookFrontMatter({ metadata: { docyard } })).toThrow(
        'metadata.docyard must be an object of page keys, such as {"markdown": false}',
      );
    }
  });

  it("writes no front matter without docyard metadata", () => {
    const md = notebookToMarkdown({ cells: [] }, { emitAsset: noop });
    expect(md.startsWith("---")).toBe(false);
    expect(notebookFrontMatter({})).toBe("");
  });

  it("ignores other docyard keys", () => {
    const md = notebookToMarkdown(
      { metadata: { docyard: { title: "x" } }, cells: [] },
      { emitAsset: noop },
    );
    expect(md.startsWith("---")).toBe(false);
  });

  it("keeps the plain text of an HTML output", () => {
    const md = notebookToMarkdown(
      codeCell("1", [
        {
          output_type: "execute_result",
          data: { "text/html": "<b>1</b>", "text/plain": "1" },
        },
      ]),
      { emitAsset: noop },
    );
    expect(md).toContain('kind="html"');
    expect(decode(dataAttr(md))).toBe("<b>1</b>");
    const plain = /plain="([^"]*)"/.exec(md)?.[1] ?? "";
    expect(decode(plain)).toBe("1");
  });

  it("adds no plain attribute to an HTML output without text/plain", () => {
    const md = notebookToMarkdown(
      codeCell("1", [
        { output_type: "display_data", data: { "text/html": "<b>1</b>" } },
      ]),
      { emitAsset: noop },
    );
    expect(md).not.toContain("plain=");
  });
});

describe("stripIpynbMeta", () => {
  it("removes notebook-only keys at the top level and under meta", () => {
    const content = {
      title: "T",
      kernelspec: { name: "python3" },
      meta: { language_info: { name: "python" }, papermill: {} },
    };
    stripIpynbMeta(content);
    expect(content).toEqual({ title: "T", meta: {} });
  });
});
