/**
 * Convert Jupyter notebooks (`.ipynb`) into Markdown/MDC text so they flow
 * through the same remark pipeline as `.qmd`/`.md` content.
 *
 * The conversion runs in `content:file:beforeParse` (see `modules/ipynb.ts`):
 *  - `normalizeIpynbFile` rewrites `.ipynb`→`.md` so the file passes Nuxt
 *    Content's `extension` enum gate (`md|yaml|yml|json|csv|xml`), mirroring
 *    `normalizeQmdFile`.
 *  - `notebookToMarkdown` turns the notebook JSON into Markdown text: markdown
 *    cells pass through verbatim (so cite/callout/crossref/math apply
 *    downstream), code cells become fenced blocks, and outputs become MDC
 *    blocks (`::docyard-notebook-output`) or extracted `<img>` assets.
 *  - `metadata.docyard` sets the page keys (`unlisted`, `markdown`, `llms`,
 *    `page_actions`) as YAML front matter at the top of the text.
 *
 * Pre-executed notebooks only — no execution happens at build time.
 */

/** A minimal view of the `file` object passed to `content:file:beforeParse`. */
export interface IpynbFileLike {
  id?: string;
  extension?: string;
}

/**
 * Rewrite a `.ipynb` file descriptor so Nuxt Content treats it as Markdown.
 * Mutates `file` in place. Mirrors `normalizeQmdFile`.
 */
export function normalizeIpynbFile(file: IpynbFileLike): void {
  if (!file || typeof file !== "object") return;
  if (file.id?.endsWith(".ipynb")) {
    file.id = file.id.replace(/\.ipynb$/, ".md");
    file.extension = ".md";
  }
}

/** Minimal nbformat v4 shapes (only the fields we read). */
interface NbOutput {
  output_type: string;
  name?: string;
  text?: string | string[];
  data?: Record<string, string | string[]>;
  ename?: string;
  evalue?: string;
  traceback?: string[];
}
interface NbCell {
  cell_type: string;
  source: string | string[];
  outputs?: NbOutput[];
}
export interface Notebook {
  cells?: NbCell[];
  metadata?: Record<string, unknown>;
}

/**
 * Persist a binary output (decoded from base64) and return the URL path to
 * reference it from. Injected so `notebookToMarkdown` stays pure/testable; the
 * module wires a real filesystem-backed implementation.
 */
export type EmitAsset = (base64: string, ext: string) => string;

export interface NotebookToMarkdownOptions {
  emitAsset: EmitAsset;
}

/** Notebook `source`/`text` is either a single string or a list of lines. */
function joinSource(src: string | string[] | undefined): string {
  if (Array.isArray(src)) return src.join("");
  return src ?? "";
}

/** Base64-encode UTF-8 text for transport through an MDC attribute. */
function encode(text: string): string {
  return Buffer.from(text, "utf8").toString("base64");
}

/** Strip ANSI escape sequences (notebook error tracebacks are colorized). */
// eslint-disable-next-line no-control-regex
const ANSI_RE = /\x1b\[[0-9;]*m/g;

/** Detect the code-cell language from notebook metadata; default `python`. */
function detectLang(nb: Notebook): string {
  const meta = nb.metadata ?? {};
  const kernelspec = meta.kernelspec as { language?: string } | undefined;
  const langInfo = meta.language_info as { name?: string } | undefined;
  return kernelspec?.language || langInfo?.name || "python";
}

/** Read an optional "last run" timestamp from known metadata locations. */
function lastRun(nb: Notebook): string | undefined {
  const meta = nb.metadata ?? {};
  const papermill = meta.papermill as { end_time?: string } | undefined;
  const execution = meta.execution as { last_run?: string } | undefined;
  const v = papermill?.end_time || execution?.last_run;
  return typeof v === "string" ? v : undefined;
}

/** Parse leading `#| key: value` Quarto execution directives from cell source. */
function parseDirectives(source: string): {
  echo: boolean;
  output: boolean;
  code: string;
} {
  const lines = source.split(/\r?\n/);
  let echo = true;
  let output = true;
  let i = 0;
  for (; i < lines.length; i++) {
    // `[\w-]+` so hyphenated keys (fig-cap, code-fold, …) are recognized as
    // directives rather than breaking the scan and leaking into the code.
    const m = /^#\|\s*([\w-]+)\s*:\s*(.+?)\s*$/.exec(lines[i]!);
    if (!m) break;
    // Accept YAML `false`/`true` and Python-style `False`/`True`.
    const raw = m[2]!.toLowerCase();
    const value = raw === "false" ? false : raw === "true" ? true : m[2];
    if (m[1] === "echo") echo = value !== false;
    else if (m[1] === "output") output = value !== false;
  }
  return { echo, output, code: lines.slice(i).join("\n").replace(/^\n+/, "") };
}

/** Pick a fence length longer than any backtick run inside the code. */
function fenceFor(code: string): string {
  const longest = code.match(/`+/g)?.reduce((n, r) => Math.max(n, r.length), 0);
  return "`".repeat(Math.max(3, (longest ?? 0) + 1));
}

/** An MDC block component with no slot content. */
function outputBlock(kind: string, text: string, plain?: string): string {
  const plainAttr = plain === undefined ? "" : ` plain="${encode(plain)}"`;
  return `::docyard-notebook-output{kind="${kind}" data="${encode(text)}"${plainAttr}}\n::`;
}

/** The page keys a notebook sets under `metadata.docyard`, in output order. */
const PAGE_KEYS = ["unlisted", "markdown", "llms", "page_actions"] as const;

/**
 * The error for `metadata.docyard` that is not an object of page keys. The
 * notebook module fails the build with it, naming the notebook.
 */
export class NotebookMetadataError extends Error {}

/**
 * The YAML front matter block (`---`, the keys, `---`, a blank line) holding
 * each page key that `metadata.docyard` sets, or an empty string when it sets
 * none. A notebook has no front matter of its own, so this is how it sets the
 * keys a Markdown page sets there. Values are written as JSON, which is valid
 * YAML, so a value that is not a boolean, `null` included, stays visible to
 * the key check, as in a Markdown page. A key the notebook leaves out is
 * omitted. Throws NotebookMetadataError when `metadata.docyard` is not an
 * object.
 */
export function notebookFrontMatter(nb: Notebook): string {
  const metadata = nb?.metadata as Record<string, unknown> | undefined;
  if (!metadata || typeof metadata !== "object" || !("docyard" in metadata))
    return "";
  const docyard = metadata.docyard;
  if (!docyard || typeof docyard !== "object" || Array.isArray(docyard)) {
    throw new NotebookMetadataError(
      'metadata.docyard must be an object of page keys, such as {"markdown": false}',
    );
  }
  const lines: string[] = [];
  for (const key of PAGE_KEYS) {
    const value = (docyard as Record<string, unknown>)[key];
    if (value === undefined) continue;
    const json = JSON.stringify(value);
    if (json !== undefined) lines.push(`${key}: ${json}`);
  }
  return lines.length ? `---\n${lines.join("\n")}\n---\n\n` : "";
}

/** Render one code-cell output to a Markdown/MDC block (or null to skip). */
function renderOutput(out: NbOutput, emitAsset: EmitAsset): string | null {
  if (!out || typeof out !== "object") return null;
  switch (out.output_type) {
    case "stream":
      return outputBlock("stream", joinSource(out.text));
    case "error":
      return outputBlock(
        "error",
        `${out.ename ?? "Error"}: ${out.evalue ?? ""}\n${(out.traceback ?? [])
          .join("\n")
          .replace(ANSI_RE, "")}`,
      );
    case "execute_result":
    case "display_data": {
      const data = out.data ?? {};
      // Raster image outputs are stored base64-encoded; extract each to a
      // cacheable asset and reference it by path.
      for (const [mime, ext] of [
        ["image/png", "png"],
        ["image/jpeg", "jpg"],
        ["image/jpg", "jpg"],
        ["image/gif", "gif"],
        ["image/webp", "webp"],
      ] as const) {
        if (data[mime]) {
          const b64 = joinSource(data[mime]).replace(/\s+/g, "");
          return `![](${emitAsset(b64, ext)})`;
        }
      }
      // SVG outputs are raw XML text (not base64) — encode before extracting.
      if (data["image/svg+xml"]) {
        const svg = joinSource(data["image/svg+xml"]);
        return `![](${emitAsset(encode(svg), "svg")})`;
      }
      if (data["text/html"])
        return outputBlock(
          "html",
          joinSource(data["text/html"]),
          data["text/plain"] ? joinSource(data["text/plain"]) : undefined,
        );
      if (data["text/plain"])
        return outputBlock("result", joinSource(data["text/plain"]));
      return null;
    }
    default:
      return null;
  }
}

/** Convert notebook JSON into a Markdown/MDC string. Pure aside from `emitAsset`. */
export function notebookToMarkdown(
  nb: Notebook,
  { emitAsset }: NotebookToMarkdownOptions,
): string {
  if (!nb || typeof nb !== "object") return "";
  const lang = detectLang(nb);
  const blocks: string[] = [];

  const ts = lastRun(nb);
  if (ts) blocks.push(`::docyard-notebook-meta{last-run="${ts}"}\n::`);

  for (const cell of nb.cells ?? []) {
    if (!cell || typeof cell !== "object") continue;
    if (cell.cell_type === "markdown") {
      blocks.push(joinSource(cell.source));
      continue;
    }
    if (cell.cell_type !== "code") continue; // ignore raw cells in v1

    const { echo, output, code } = parseDirectives(joinSource(cell.source));
    if (echo && code.trim()) {
      const fence = fenceFor(code);
      blocks.push(`${fence}${lang}\n${code}\n${fence}`);
    }
    if (output) {
      for (const out of cell.outputs ?? []) {
        const rendered = renderOutput(out, emitAsset);
        if (rendered) blocks.push(rendered);
      }
    }
  }

  return notebookFrontMatter(nb) + blocks.join("\n\n") + "\n";
}

/** Parsed-content shape relevant to metadata stripping. */
export interface ParsedContentLike {
  meta?: Record<string, unknown>;
  [key: string]: unknown;
}

const NOTEBOOK_ONLY_KEYS = [
  "kernelspec",
  "language_info",
  "papermill",
] as const;

/**
 * Drop notebook-only metadata keys that may leak into parsed frontmatter.
 * Mutates in place. Mirrors `stripQuartoMeta`.
 */
export function stripIpynbMeta(content: ParsedContentLike): void {
  if (!content || typeof content !== "object") return;
  for (const key of NOTEBOOK_ONLY_KEYS) {
    Reflect.deleteProperty(content, key);
    if (content.meta && typeof content.meta === "object") {
      Reflect.deleteProperty(content.meta, key);
    }
  }
}
