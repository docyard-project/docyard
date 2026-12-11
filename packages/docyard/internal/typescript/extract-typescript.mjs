#!/usr/bin/env node
// Extract a TypeScript library's public API for the Docyard schema (version 2).
//
// Usage:
//
//   node extract-typescript.mjs --name <api> --src <entry.ts | dir> --out <file.json>
//                               [--tsconfig <tsconfig.json>]
//
// The script walks what the entry module exports, with the TypeScript compiler
// API, and writes a flat list of items, parents first, in source order. It
// does not allocate ids: every item carries a `key` (and its parent's), and
// prose links to other items read `docyard-key:<key>`. The Go side turns keys
// into ids, resolves the names in signatures, and validates the result.
//
// Exit codes: 1 failure, 2 bad input (no entry, no tsconfig), 3 no usable
// TypeScript compiler.
//
// The `typescript` package is resolved from (in order) the target project, the
// current working directory, the install of a `tsc` on PATH, and NODE_PATH.
// It must be TypeScript 5.

import { createRequire } from "node:module";
import {
  existsSync,
  statSync,
  readFileSync,
  writeFileSync,
  realpathSync,
} from "node:fs";
import { delimiter, dirname, join, resolve } from "node:path";

function fatal(code, message) {
  console.error(`extract-typescript: ${message}`);
  process.exit(code);
}

function arg(flag, required = true) {
  const i = process.argv.indexOf(flag);
  if (i < 0 || i + 1 >= process.argv.length) {
    if (required) fatal(2, `missing required argument ${flag}`);
    return "";
  }
  return process.argv[i + 1];
}

const NAME = arg("--name");
const SRC = resolve(arg("--src"));
const OUT = arg("--out");
const TSCONFIG = arg("--tsconfig", false);

// ---------------------------------------------------------------------------
// Locating the compiler
// ---------------------------------------------------------------------------

function tscLibCandidates() {
  // A `tsc` on PATH (for example Nix's pkgs.typescript) sits next to
  // ../lib/node_modules/typescript, relative to the real binary.
  const out = [];
  for (const dir of (process.env.PATH ?? "").split(delimiter)) {
    try {
      const real = realpathSync(join(dir, "tsc"));
      out.push(join(dirname(real), "..", "lib", "node_modules", "noop.js"));
    } catch {
      /* no tsc here */
    }
  }
  return out;
}

// A module named "typescript" is not necessarily the compiler: a stub, a
// partial install, or TypeScript 7 (which has no compiler API) resolves
// cleanly and then fails deep inside program construction. Check the API the
// extractor uses, so a bad candidate is skipped with a reason.
function compilerProblem(mod) {
  if (!mod) return "it exports nothing";
  const major = Number.parseInt(String(mod.version ?? ""), 10);
  if (
    typeof mod.createProgram !== "function" ||
    !mod.ScriptTarget ||
    !mod.ModuleKind
  ) {
    return `it does not expose the compiler API (version ${mod.version ?? "unknown"}; TypeScript 7 and later have none)`;
  }
  if (!(major >= 5)) return `version ${mod.version} is older than 5`;
  return "";
}

function loadTypescript(fromDir) {
  const bases = [
    ["the target project", join(fromDir, "noop.js")],
    ["the working directory", join(process.cwd(), "noop.js")],
    ...tscLibCandidates().map((b) => ["a tsc on PATH", b]),
    ["NODE_PATH or the extractor's own install", import.meta.url],
  ];
  const rejected = [];
  for (const [label, base] of bases) {
    let mod;
    let where;
    try {
      const req = createRequire(base);
      where = req.resolve("typescript");
      mod = req("typescript");
    } catch {
      continue;
    }
    const problem = compilerProblem(mod);
    if (!problem) return mod;
    rejected.push(`${where} (${label}) was rejected: ${problem}`);
  }
  const lines = [
    "no usable TypeScript compiler found.",
    "Install TypeScript 5 in the project (npm install --save-dev typescript@5)," +
      " or put a TypeScript 5 tsc on PATH.",
    ...rejected,
  ];
  fatal(3, lines.join("\n  "));
}

function resolveEntry(src) {
  if (existsSync(src) && statSync(src).isFile()) return src;
  for (const candidate of [
    "index.ts",
    "index.tsx",
    "index.mts",
    "index.js",
    "index.mjs",
    "index.d.ts",
    join("src", "index.ts"),
    join("src", "index.tsx"),
    join("src", "index.js"),
  ]) {
    const p = join(src, candidate);
    if (existsSync(p)) return p;
  }
  fatal(
    2,
    `no entry point found at ${src} (expected a .ts or .d.ts file, or a directory containing index.ts, index.d.ts, or src/index.ts)`,
  );
}

function findPackage(fromDir) {
  let dir = fromDir;
  for (let i = 0; i < 6; i++) {
    const p = join(dir, "package.json");
    if (existsSync(p)) {
      try {
        const json = JSON.parse(readFileSync(p, "utf8"));
        return {
          dir,
          version: String(json.version ?? ""),
          description: String(json.description ?? ""),
        };
      } catch {
        return { dir, version: "", description: "" };
      }
    }
    const parent = dirname(dir);
    if (parent === dir) break;
    dir = parent;
  }
  return { dir: fromDir, version: "", description: "" };
}

const entry = resolveEntry(SRC);
const ts = loadTypescript(dirname(entry));

// ---------------------------------------------------------------------------
// Diagnostics
// ---------------------------------------------------------------------------

const MAX_DIAGNOSTICS = 100;
const diagnostics = [];
let droppedDiagnostics = 0;

function diag(level, message, file, line) {
  if (diagnostics.length >= MAX_DIAGNOSTICS) {
    droppedDiagnostics++;
    return;
  }
  const d = { level, message };
  if (file) d.file = file;
  if (line) d.line = line;
  diagnostics.push(d);
}

function tsDiagnostic(level, d) {
  const text = ts.flattenDiagnosticMessageText(d.messageText, " ");
  let line = 0;
  if (d.file && d.start !== undefined) {
    line = d.file.getLineAndCharacterOfPosition(d.start).line + 1;
  }
  diag(level, `TS${d.code}: ${text}`, d.file?.fileName, line);
}

// ---------------------------------------------------------------------------
// Program
// ---------------------------------------------------------------------------

function compilerOptions() {
  let options = {
    target: ts.ScriptTarget.ES2022,
    module: ts.ModuleKind.ESNext,
    moduleResolution: ts.ModuleResolutionKind.Bundler,
    allowJs: true,
  };
  let configPath = TSCONFIG;
  if (configPath) {
    configPath = resolve(configPath);
    if (!existsSync(configPath)) fatal(2, `tsconfig not found: ${configPath}`);
  } else {
    configPath =
      ts.findConfigFile(dirname(entry), ts.sys.fileExists, "tsconfig.json") ??
      "";
  }
  if (configPath) {
    const read = ts.readConfigFile(configPath, ts.sys.readFile);
    if (read.error) {
      tsDiagnostic("warning", read.error);
    } else {
      const parsed = ts.parseJsonConfigFileContent(
        read.config,
        ts.sys,
        dirname(configPath),
        undefined,
        configPath,
      );
      for (const e of parsed.errors) {
        // 18003: the config lists no input files; the entry is given directly.
        if (e.code !== 18003) tsDiagnostic("warning", e);
      }
      options = { ...parsed.options };
    }
  }
  // Nothing is emitted and library typings are not checked; JavaScript entry
  // files need allowJs to load at all.
  return {
    ...options,
    noEmit: true,
    skipLibCheck: true,
    declaration: false,
    emitDeclarationOnly: false,
    composite: false,
    incremental: false,
    allowJs: options.allowJs || /\.[cm]?jsx?$/.test(entry),
    checkJs: false,
  };
}

const program = ts.createProgram([entry], compilerOptions());
const checker = program.getTypeChecker();
const sourceFile = program.getSourceFile(entry);
if (!sourceFile) fatal(1, `failed to load ${entry}`);

const pkg = findPackage(dirname(entry));

function isProjectFile(sf) {
  return (
    !program.isSourceFileDefaultLibrary(sf) &&
    !program.isSourceFileFromExternalLibrary(sf) &&
    !/[\\/]node_modules[\\/]/.test(sf.fileName)
  );
}

// Syntax errors in project files: the parser recovers, but items near the
// error may be wrong or missing.
for (const sf of program.getSourceFiles()) {
  if (!isProjectFile(sf)) continue;
  for (const d of program.getSyntacticDiagnostics(sf)) tsDiagnostic("error", d);
}

const TF = ts.TypeFormatFlags.NoTruncation;

// ---------------------------------------------------------------------------
// Text helpers
// ---------------------------------------------------------------------------

// The text of a node as written, without comments.
function textOf(node) {
  const sf = node.getSourceFile();
  const start = node.getStart(sf);
  const end = node.end;
  const ranges = [];
  const scanner = ts.createScanner(
    ts.ScriptTarget.Latest,
    false,
    ts.LanguageVariant.Standard,
  );
  const visit = (n) => {
    const children = n.getChildren(sf);
    if (children.length === 0) {
      const from = n.pos;
      const to = n.getStart(sf);
      if (to > from) {
        scanner.setText(sf.text, from, to - from);
        for (;;) {
          const t = scanner.scan();
          if (t === ts.SyntaxKind.EndOfFileToken) break;
          if (
            t === ts.SyntaxKind.SingleLineCommentTrivia ||
            t === ts.SyntaxKind.MultiLineCommentTrivia
          ) {
            ranges.push([scanner.getTokenStart(), scanner.getTokenEnd()]);
          }
        }
      }
      return;
    }
    for (const c of children) {
      if (c.end >= start && c.pos <= end) visit(c);
    }
  };
  visit(node);
  ranges.sort((a, b) => a[0] - b[0]);
  let out = "";
  let at = start;
  for (const [a, b] of ranges) {
    if (b <= start || a >= end) continue;
    if (a > at) out += sf.text.slice(at, a);
    out += " ";
    at = Math.max(at, b);
  }
  out += sf.text.slice(at, end);
  return out;
}

// Collapse a piece of source to one line: whitespace runs become one space,
// padding inside brackets and trailing commas go. String contents are kept.
function oneLine(text) {
  const quoted = [];
  let masked = "";
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (c === '"' || c === "'" || c === "`") {
      let j = i + 1;
      while (j < text.length && text[j] !== c) {
        if (text[j] === "\\") j++;
        j++;
      }
      quoted.push(text.slice(i, j + 1));
      masked += `\u0001${quoted.length - 1}\u0001`;
      i = j;
    } else {
      masked += c;
    }
  }
  masked = masked
    .replace(/\s+/g, " ")
    .trim()
    .replace(/([([]) /g, "$1")
    .replace(/ ([)\]])/g, "$1")
    .replace(/,([)\]])/g, "$1")
    .replace(/[,;] ?\}/g, " }");
  return masked.replace(/\u0001(\d+)\u0001/g, (_, n) => quoted[Number(n)]);
}

function written(node) {
  return oneLine(textOf(node));
}

function typeText(type, atNode) {
  return oneLine(checker.typeToString(type, atNode, TF));
}

// A union or intersection written with a leading operator.
function dropLeadingOperator(text) {
  return text.replace(/^[|&]\s*/, "");
}

function hasModifier(node, kind) {
  const mods = ts.canHaveModifiers(node) ? (ts.getModifiers(node) ?? []) : [];
  return mods.some((m) => m.kind === kind);
}

function modifierTexts(node, skip) {
  const mods = ts.canHaveModifiers(node) ? (ts.getModifiers(node) ?? []) : [];
  return mods.map((m) => m.getText()).filter((t) => !skip.has(t));
}

const SKIP_MODS = new Set(["export", "default", "declare", "public", "const"]);

function decoratorsOf(node) {
  const decorators = ts.canHaveDecorators(node)
    ? (ts.getDecorators(node) ?? [])
    : [];
  return decorators.map((d) => {
    const text = written(d);
    const m = /^@\s*([\w$.]+)/.exec(text);
    return { name: m ? m[1] : text, text };
  });
}

function locationOf(decl) {
  const sf = decl.getSourceFile();
  if (!isProjectFile(sf)) return undefined;
  const { line } = sf.getLineAndCharacterOfPosition(decl.getStart(sf));
  return { file: sf.fileName, line: line + 1 };
}

function canonical(symbol) {
  if (symbol && symbol.flags & ts.SymbolFlags.Alias) {
    try {
      const target = checker.getAliasedSymbol(symbol);
      if (target && target !== symbol) return target;
    } catch {
      /* unresolved */
    }
  }
  return symbol;
}

function isResolved(symbol) {
  return !!symbol && (symbol.declarations?.length ?? 0) > 0;
}

// ---------------------------------------------------------------------------
// Doc comments: TSDoc and JSDoc to Markdown
// ---------------------------------------------------------------------------

// Symbol -> entities that document it, filled during discovery. Doc links
// resolve through it.
const documented = new Map();

// Declaration -> entities, for symbols the checker hands out as transient
// copies (members of a generic class, for example).
const byDeclaration = new Map();

function entityOfSymbol(symbol) {
  const target = canonical(symbol);
  if (!target) return null;
  const list = documented.get(target);
  if (list) return list[0];
  for (const d of target.declarations ?? []) {
    const found = byDeclaration.get(d);
    if (found) return found[0];
  }
  return null;
}

// The documented item a link name stands for: what the checker resolves it to,
// else the public path of that name from the library root (a doc comment may
// name an export of the library that its own file does not import).
function linkTarget(name) {
  if (!name) return null;
  const id = name.right ?? name;
  let symbol;
  try {
    symbol =
      checker.getSymbolAtLocation(id) ?? checker.getSymbolAtLocation(name);
  } catch {
    return null;
  }
  return (
    entityOfSymbol(symbol) ??
    publicEntity(name.getText().replace(/#/g, ".").split("."))
  );
}

function publicEntity(parts) {
  let cur = root;
  for (const part of parts) {
    const next = cur.children.find((c) => c.name === part);
    if (!next) return null;
    cur = next.aliasOf ?? next;
  }
  return cur === root ? null : cur;
}

function fenceLanguage(info) {
  const lang = (info.split(/[\s,{]/)[0] ?? "").toLowerCase();
  switch (lang) {
    case "":
      return "";
    case "ts":
    case "mts":
    case "cts":
    case "typescript":
      return "typescript";
    case "js":
    case "mjs":
    case "cjs":
    case "javascript":
      return "javascript";
    case "sh":
    case "shell":
    case "console":
    case "zsh":
      return "bash";
    default:
      return lang;
  }
}

function linkToMarkdown(node, sf) {
  const label = (node.text ?? "").replace(/^\s*\|?\s*/, "").trim();
  if (node.name) {
    // A bare name reads as code, as does {@linkcode}; an explicit label is
    // text unless the tag says otherwise.
    const asCode =
      node.kind === ts.SyntaxKind.JSDocLinkCode ||
      (!label && node.kind !== ts.SyntaxKind.JSDocLinkPlain);
    const text = label || node.name.getText(sf);
    const shown = asCode ? `\`${text}\`` : text;
    const target = linkTarget(node.name);
    return target ? `[${shown}](docyard-key:${target.key})` : shown;
  }
  // {@link https://example.com label} has no name node; the text holds both.
  const m = /^(https?:\/\/\S+)\s*(?:\|\s*)?([\s\S]*)$/.exec(label);
  if (m) return `[${m[2].trim() || m[1]}](${m[1]})`;
  return label ? `\`${label}\`` : "";
}

// Markdown for a comment, a string or a list of text and link nodes.
function commentToMarkdown(comment, sf) {
  if (!comment) return "";
  if (typeof comment === "string") return comment;
  let out = "";
  for (const part of comment) {
    if (part.kind === ts.SyntaxKind.JSDocText) out += part.text;
    else if (isLinkNode(part)) out += linkToMarkdown(part, sf);
    else out += part.getText?.(sf) ?? "";
  }
  return out;
}

// The source text of a comment, links as written (for code examples).
function commentToRaw(comment, sf) {
  if (!comment) return "";
  if (typeof comment === "string") return comment;
  return comment
    .map((p) =>
      p.kind === ts.SyntaxKind.JSDocText ? p.text : (p.getText?.(sf) ?? ""),
    )
    .join("");
}

function defaultFence(sf) {
  return /\.[cm]?jsx?$/.test(sf.fileName) ? "javascript" : "typescript";
}

// Fences without a language get the file's language; the rest is left to the
// Go side's CleanMarkdown.
function fillFences(markdown, sf) {
  const lang = defaultFence(sf);
  let open = "";
  return markdown
    .split("\n")
    .map((line) => {
      const m = /^(\s{0,3})(`{3,}|~{3,})\s*(.*)$/.exec(line);
      if (!m) return line;
      if (open) {
        if (
          m[2][0] === open[0] &&
          m[2].length >= open.length &&
          m[3].trim() === ""
        )
          open = "";
        return line;
      }
      open = m[2];
      const info = fenceLanguage(m[3]);
      return info === "" && m[3].trim() === "" ? `${m[1]}${m[2]}${lang}` : line;
    })
    .join("\n");
}

function stripDash(text) {
  return text.replace(/^\s*[-\u2013\u2014:]\s+/, "").trim();
}

function paragraphs(markdown) {
  return markdown
    .replace(/\r\n/g, "\n")
    .trim()
    .split(/\n[ \t]*\n/)
    .map((p) => p.trim())
    .filter(Boolean);
}

function parseExamples(raw, sf) {
  let text = raw.replace(/\r\n/g, "\n").trim();
  if (!text) return [];
  let title;
  const caption = /^<caption>([\s\S]*?)<\/caption>\s*/.exec(text);
  if (caption) {
    title = caption[1].trim();
    text = text.slice(caption[0].length);
  }
  const examples = [];
  let prose = [];
  let code = null;
  let fence = "";
  let lang = "";
  let flags = [];
  for (const line of text.split("\n")) {
    const m = /^\s{0,3}(`{3,}|~{3,})\s*(.*)$/.exec(line);
    if (code === null) {
      if (m) {
        fence = m[1];
        const words = m[2].split(/[\s,]+/).filter(Boolean);
        lang = fenceLanguage(words[0] ?? "") || defaultFence(sf);
        flags = words
          .slice(1)
          .filter((w) =>
            ["no-run", "ignore", "should-panic", "compile-fail"].includes(w),
          );
        code = [];
      } else prose.push(line);
    } else if (
      m &&
      m[1][0] === fence[0] &&
      m[1].length >= fence.length &&
      m[2].trim() === ""
    ) {
      const ex = { code: code.join("\n"), language: lang };
      const intro = prose.join("\n").trim();
      if (intro) ex.text = intro;
      if (flags.length) ex.flags = flags;
      if (ex.code.trim()) examples.push(ex);
      prose = [];
      code = null;
    } else code.push(line);
  }
  const rest = prose.join("\n").trim();
  if (code !== null && code.length) {
    examples.push({ code: code.join("\n"), language: lang });
  } else if (rest && examples.length === 0) {
    examples.push({ code: rest, language: defaultFence(sf) });
  } else if (rest) {
    const last = examples[examples.length - 1];
    last.text = last.text ? `${last.text}\n\n${rest}` : rest;
  }
  if (title && examples.length) examples[0].title = title;
  return examples;
}

// Whether a declaration's doc comment hides it from the documentation
// (@internal, @private, @protected, @hidden, @ignore).
function isHiddenDecl(decl) {
  const host = declHost(decl);
  const blocks = host.jsDoc;
  if (!blocks || blocks.length === 0) return false;
  return (blocks[blocks.length - 1].tags ?? []).some((t) =>
    HIDDEN_TAGS.has(t.tagName.text),
  );
}

// The node that carries the doc comment of a declaration.
function declHost(decl) {
  if (ts.isVariableDeclaration(decl) || ts.isBindingElement(decl)) {
    let list = decl;
    while (list && !ts.isVariableDeclarationList(list)) list = list.parent;
    const statement = list?.parent;
    if (
      statement &&
      ts.isVariableStatement(statement) &&
      list.declarations.length === 1
    )
      return statement;
  }
  if (ts.isParameter(decl)) return decl.parent;
  return decl;
}

function emptyDoc() {
  return {
    body: "",
    params: new Map(),
    typeParams: new Map(),
    returns: "",
    raises: [],
    examples: [],
    deprecated: null,
    see: [],
    since: "",
    remarks: "",
    defaultValue: "",
    sealed: false,
  };
}

const HIDDEN_TAGS = new Set([
  "private",
  "protected",
  "internal",
  "hidden",
  "ignore",
]);

// The JSDoc block attached to a declaration, as a structured value, or null.
function parseDoc(decl) {
  if (!decl) return null;
  const blocks = declHost(decl).jsDoc;
  if (!blocks || blocks.length === 0) return null;
  return parseBlock(blocks[blocks.length - 1], decl.getSourceFile());
}

function parseBlock(block, sf) {
  const doc = emptyDoc();
  doc.body = fillFences(commentToMarkdown(block.comment, sf).trim(), sf);
  for (const tag of block.tags ?? []) {
    const tagName = tag.tagName.text;
    const markdown = () =>
      fillFences(commentToMarkdown(tag.comment, sf).trim(), sf);
    switch (tagName) {
      case "param":
      case "arg":
      case "argument": {
        const name = tag.name?.getText(sf) ?? "";
        if (name) doc.params.set(name, stripDash(markdown()));
        break;
      }
      case "returns":
      case "return":
        doc.returns = markdown();
        break;
      case "throws":
      case "exception": {
        let typeName = "";
        let target = null;
        const typeNode = tag.typeExpression?.type;
        if (typeNode) {
          typeName = written(typeNode);
          const ref = ts.isTypeReferenceNode(typeNode)
            ? typeNode.typeName
            : null;
          if (ref) target = linkTarget(ref);
        }
        doc.raises.push({
          type: typeName || "Error",
          key: target?.key ?? "",
          doc: stripDash(markdown()),
        });
        break;
      }
      case "example":
        doc.examples.push(...parseExamples(commentToRaw(tag.comment, sf), sf));
        break;
      case "deprecated": {
        let replacement = "";
        const parts = Array.isArray(tag.comment) ? tag.comment : [];
        for (const p of parts) {
          if (p.kind === ts.SyntaxKind.JSDocLink && p.name) {
            replacement = linkTarget(p.name)?.key ?? "";
            if (replacement) break;
          }
        }
        doc.deprecated = { message: markdown(), replacementKey: replacement };
        break;
      }
      case "see":
        doc.see.push(seeFrom(tag, sf));
        break;
      case "since":
        doc.since = commentToRaw(tag.comment, sf).trim();
        break;
      case "remarks":
        doc.remarks = markdown();
        break;
      case "defaultValue":
      case "default":
        doc.defaultValue = commentToRaw(tag.comment, sf)
          .trim()
          .replace(/^`+|`+$/g, "")
          .trim();
        break;
      case "typeParam":
      case "typeparam":
      case "template": {
        if (ts.isJSDocTemplateTag(tag)) {
          const text = stripDash(markdown());
          for (const tp of tag.typeParameters)
            doc.typeParams.set(tp.name.text, text);
        } else {
          const m = /^(\S+)\s*([\s\S]*)$/.exec(markdown());
          if (m) doc.typeParams.set(m[1], stripDash(m[2]));
        }
        break;
      }
      case "sealed":
        doc.sealed = true;
        break;
    }
  }
  return doc;
}

// The text of a tag after its name, as written, without the comment margin.
function rawTagText(tag, sf) {
  return sf.text
    .slice(tag.tagName.end, tag.end)
    .replace(/\n[ \t]*\*[ \t]?/g, "\n")
    .trim();
}

function isLinkNode(p) {
  return (
    p.kind === ts.SyntaxKind.JSDocLink ||
    p.kind === ts.SyntaxKind.JSDocLinkCode ||
    p.kind === ts.SyntaxKind.JSDocLinkPlain
  );
}

// An @see tag. The result is a link target (key or url, with a label), and
// prose that follows the target; or prose alone.
function seeFrom(tag, sf) {
  const parts = Array.isArray(tag.comment) ? tag.comment : [];
  const link = parts.find(isLinkNode);
  if (link) {
    const rest = parts
      .filter((p) => p !== link)
      .map((p) => (p.kind === ts.SyntaxKind.JSDocText ? p.text : ""))
      .join("")
      .trim();
    const raw = (link.text ?? "").replace(/^\s*\|?\s*/, "").trim();
    if (link.name) {
      const target = linkTarget(link.name);
      if (target)
        return {
          text: raw || link.name.getText(sf),
          key: target.key,
          prose: rest,
        };
    } else {
      const m = /^(https?:\/\/\S+)\s*(?:\|\s*)?([\s\S]*)$/.exec(raw);
      if (m) return { text: m[2].trim() || m[1], url: m[1], prose: rest };
    }
    return { text: "", prose: commentToMarkdown(tag.comment, sf).trim() };
  }
  // Without a {@link}: `@see https://example.com label`, `@see Name`, or prose.
  const raw = rawTagText(tag, sf);
  const url = /^(https?:\/\/\S+)\s*(?:\|\s*)?([\s\S]*)$/.exec(raw);
  if (url) return { text: url[2].trim() || url[1], url: url[1], prose: "" };
  if (tag.name) {
    const target = linkTarget(tag.name.name ?? tag.name);
    const rest = commentToMarkdown(tag.comment, sf).trim();
    if (target)
      return { text: tag.name.getText(sf), key: target.key, prose: rest };
  }
  return { text: "", prose: raw };
}

function mergeDocs(docs) {
  const list = docs.filter(Boolean);
  if (list.length === 0) return null;
  if (list.length === 1) return list[0];
  const out = emptyDoc();
  out.body = list
    .map((d) => d.body)
    .filter(Boolean)
    .join("\n\n");
  out.remarks = list
    .map((d) => d.remarks)
    .filter(Boolean)
    .join("\n\n");
  for (const d of list) {
    for (const [k, v] of d.params) if (!out.params.has(k)) out.params.set(k, v);
    for (const [k, v] of d.typeParams)
      if (!out.typeParams.has(k)) out.typeParams.set(k, v);
    out.returns ||= d.returns;
    out.raises.push(...d.raises);
    out.examples.push(...d.examples);
    out.deprecated ||= d.deprecated;
    out.see.push(...d.see);
    out.since ||= d.since;
    out.defaultValue ||= d.defaultValue;
    out.sealed ||= d.sealed;
  }
  return out;
}

// summary and description of a doc, with @remarks appended to the description.
function proseOf(doc) {
  if (!doc) return { summary: "", description: "" };
  const paras = paragraphs(doc.body);
  let summary = "";
  if (paras.length > 0 && !/^(```|~~~|#|[-*+>|]\s|\d+[.)]\s)/.test(paras[0])) {
    summary = paras.shift().replace(/\s+/g, " ");
  }
  const description = [...paras, ...paragraphs(doc.remarks)].join("\n\n");
  return { summary, description };
}

// Apply the tags of a doc that every kind of item shares.
function applyDoc(out, doc) {
  if (!doc) return;
  const { summary, description } = proseOf(doc);
  if (summary) out.summary = summary;
  if (description) out.description = description;
  if (doc.examples.length) out.examples = doc.examples;
  if (doc.deprecated) {
    // "@deprecated since 2.1.0, use X" names the version the item was
    // deprecated in.
    let message = doc.deprecated.message;
    const since =
      /^(?:since|as of|from)\s+v?(\d+(?:\.\d+)*(?:[-+][\w.]+)?)(?:\s*[,:;.-]\s*|\s+|$)([\s\S]*)$/i.exec(
        message,
      );
    out.deprecated = {};
    if (since) {
      out.deprecated.since = since[1];
      message = since[2];
    }
    if (message) out.deprecated.message = message;
    if (doc.deprecated.replacementKey)
      out.deprecated.replacementKey = doc.deprecated.replacementKey;
  }
  if (doc.since) out.since = doc.since;
  const see = [];
  const sections = [];
  for (const s of doc.see) {
    if (s.text && !s.prose)
      see.push(
        s.url ? { text: s.text, url: s.url } : { text: s.text, key: s.key },
      );
    else if (s.prose || s.text) {
      const body =
        s.text && s.key
          ? `[\`${s.text}\`](docyard-key:${s.key}) ${s.prose}`.trim()
          : s.prose || s.text;
      if (body) sections.push({ kind: "see-also", markdown: body });
    }
  }
  if (see.length) out.see = see;
  if (sections.length) out.sections = sections;
  if (doc.sealed) addModifier(out, "sealed");
}

function addModifier(out, modifier) {
  out.modifiers ??= [];
  if (!out.modifiers.includes(modifier)) out.modifiers.push(modifier);
}

// ---------------------------------------------------------------------------
// Entities: what will become items
// ---------------------------------------------------------------------------

let nextKey = 1;

class Entity {
  constructor(init) {
    Object.assign(
      this,
      { children: [], aliasOf: null, exportDefault: false },
      init,
    );
    this.key = String(nextKey++);
  }
}

function register(symbol, entity) {
  for (const d of entity.decls ?? []) {
    const list = byDeclaration.get(d) ?? [];
    list.push(entity);
    byDeclaration.set(d, list);
  }
  if (!symbol) return;
  const list = documented.get(symbol) ?? [];
  list.push(entity);
  documented.set(symbol, list);
}

function facetsOf(symbol) {
  const facets = [];
  const byCategory = new Map();
  const add = (category, decl) => {
    let facet = byCategory.get(category);
    if (!facet) {
      facet = { category, decls: [] };
      byCategory.set(category, facet);
      facets.push(facet);
    }
    facet.decls.push(decl);
  };
  for (const d of symbol.declarations ?? []) {
    if (ts.isClassDeclaration(d)) add("class", d);
    else if (ts.isInterfaceDeclaration(d)) add("interface", d);
    else if (ts.isEnumDeclaration(d)) add("enum", d);
    else if (ts.isTypeAliasDeclaration(d)) add("typealias", d);
    else if (ts.isFunctionDeclaration(d)) add("function", d);
    else if (
      (ts.isVariableDeclaration(d) || ts.isBindingElement(d)) &&
      ts.isIdentifier(d.name)
    )
      add("variable", d);
    else if (ts.isExportAssignment(d)) add("variable", d);
    else if (ts.isModuleDeclaration(d) && ts.isIdentifier(d.name))
      add("namespace", d);
    else if (ts.isSourceFile(d)) add("module", d);
    else {
      const loc = locationOf(d);
      diag(
        "warning",
        `${symbol.getName()}: a ${ts.SyntaxKind[d.kind]} declaration is not documented`,
        loc?.file,
        loc?.line,
      );
    }
  }
  // An interface that merges into a class documents the class.
  const cls = byCategory.get("class");
  const iface = byCategory.get("interface");
  if (cls && iface) {
    cls.decls.push(...iface.decls);
    facets.splice(facets.indexOf(iface), 1);
  }
  return facets;
}

// ---- component detection (React function components, Vue components) -----

const FC_TYPE_RE = /(^|\.)(FC|VFC|FunctionComponent|FunctionalComponent)$/;
const JSX_RETURN_RE =
  /\b(JSX\.Element|React\.JSX\.Element|ReactElement|ReactNode|VNode)\b/;

function unwrapFunction(node) {
  if (!node) return null;
  if (
    ts.isParenthesizedExpression(node) ||
    ts.isAsExpression(node) ||
    ts.isNonNullExpression(node) ||
    ts.isTypeAssertionExpression(node) ||
    ts.isSatisfiesExpression(node)
  ) {
    return unwrapFunction(node.expression);
  }
  if (ts.isArrowFunction(node) || ts.isFunctionExpression(node)) return node;
  if (ts.isCallExpression(node)) {
    const callee = node.expression.getText();
    if (/(^|\.)(memo|forwardRef)$/.test(callee) && node.arguments[0]) {
      return unwrapFunction(node.arguments[0]);
    }
  }
  return null;
}

function isCallTo(node, name) {
  if (!node || !ts.isCallExpression(node)) return false;
  const text = node.expression.getText();
  return text === name || text.endsWith(`.${name}`);
}

// Unquoted name of a property or binding key.
function propertyName(node) {
  if (!node) return "";
  if (
    ts.isIdentifier(node) ||
    ts.isStringLiteral(node) ||
    ts.isNumericLiteral(node)
  )
    return node.text;
  return node.getText();
}

function findDefinePropsTypeArg(node) {
  let found = null;
  const visit = (n) => {
    if (!n) return;
    if (isCallTo(n, "defineProps") && n.typeArguments?.[0]) {
      found = n.typeArguments[0];
      return true;
    }
    return ts.forEachChild(n, visit);
  };
  visit(node);
  return found;
}

function propsTypeFromParam(paramDecl) {
  if (!paramDecl) return null;
  if (paramDecl.type) return checker.getTypeFromTypeNode(paramDecl.type);
  return checker.getTypeAtLocation(paramDecl);
}

// Prop name -> default expression, from a destructured parameter such as
// `({ disabled = false }: Props)`.
function bindingDefaults(paramDecl) {
  const out = {};
  if (paramDecl?.name && ts.isObjectBindingPattern(paramDecl.name)) {
    for (const el of paramDecl.name.elements) {
      if (el.initializer)
        out[propertyName(el.propertyName ?? el.name)] = written(el.initializer);
    }
  }
  return out;
}

// Returns a description of the component when decl declares one, else null:
// { framework, propsType?, propsObject?, paramDecl?, componentName? }.
function detectComponent(decl) {
  const name = decl.name?.getText?.() ?? "";

  // React: `const Button: FC<Props> = ...`
  if (
    ts.isVariableDeclaration(decl) &&
    decl.type &&
    ts.isTypeReferenceNode(decl.type) &&
    FC_TYPE_RE.test(decl.type.typeName.getText())
  ) {
    const ta = decl.type.typeArguments?.[0];
    const fn = unwrapFunction(decl.initializer);
    return {
      framework: "react",
      propsType: ta
        ? checker.getTypeFromTypeNode(ta)
        : propsTypeFromParam(fn?.parameters[0]),
      paramDecl: fn?.parameters[0] ?? null,
    };
  }

  // Vue: `const Card = defineComponent(...)`, or `export default defineComponent(...)`.
  const isExportAssignment = ts.isExportAssignment(decl);
  const callNode = isExportAssignment ? decl.expression : decl.initializer;
  if (
    (ts.isVariableDeclaration(decl) || isExportAssignment) &&
    isCallTo(callNode, "defineComponent")
  ) {
    const call = callNode;
    if (call.typeArguments?.[0]) {
      return {
        framework: "vue",
        propsType: checker.getTypeFromTypeNode(call.typeArguments[0]),
      };
    }
    const arg0 = call.arguments[0];
    if (arg0 && ts.isObjectLiteralExpression(arg0)) {
      const nameProp = arg0.properties.find(
        (p) => ts.isPropertyAssignment(p) && propertyName(p.name) === "name",
      );
      const componentName =
        nameProp && ts.isStringLiteral(nameProp.initializer)
          ? nameProp.initializer.text
          : undefined;
      const propsProp = arg0.properties.find(
        (p) => ts.isPropertyAssignment(p) && propertyName(p.name) === "props",
      );
      if (propsProp && ts.isObjectLiteralExpression(propsProp.initializer)) {
        return {
          framework: "vue",
          propsObject: propsProp.initializer,
          componentName,
        };
      }
      const setup = arg0.properties.find(
        (p) => propertyName(p.name) === "setup",
      );
      const ta = setup && findDefinePropsTypeArg(setup);
      if (ta)
        return {
          framework: "vue",
          propsType: checker.getTypeFromTypeNode(ta),
          componentName,
        };
      return { framework: "vue", propsType: null, componentName };
    }
    const fn = unwrapFunction(arg0);
    const ta = fn && findDefinePropsTypeArg(fn.body);
    if (ta)
      return { framework: "vue", propsType: checker.getTypeFromTypeNode(ta) };
    return { framework: "vue", propsType: null };
  }

  // React: a capitalized function or arrow with a JSX-like return type.
  const fn = ts.isFunctionDeclaration(decl)
    ? decl
    : ts.isVariableDeclaration(decl)
      ? unwrapFunction(decl.initializer)
      : null;
  if (fn && /^[A-Z]/.test(name)) {
    const ta = findDefinePropsTypeArg(fn.body);
    if (ta)
      return { framework: "vue", propsType: checker.getTypeFromTypeNode(ta) };
    let returnText = fn.type?.getText();
    if (!returnText) {
      const sig = checker.getSignatureFromDeclaration(fn);
      if (sig) {
        returnText = checker.typeToString(
          checker.getReturnTypeOfSignature(sig),
          undefined,
          ts.TypeFormatFlags.UseFullyQualifiedType,
        );
      }
    }
    if (returnText && JSX_RETURN_RE.test(returnText)) {
      return {
        framework: "react",
        propsType: propsTypeFromParam(fn.parameters[0]),
        paramDecl: fn.parameters[0] ?? null,
      };
    }
  }
  return null;
}

// ---- discovery -------------------------------------------------------------

function declPos(decl) {
  return { file: decl.getSourceFile().fileName, pos: decl.getStart() };
}

function declaredName(facet, symbol, comp) {
  const d = facet.decls[0];
  if (comp?.componentName) return comp.componentName;
  if (d.name && (ts.isIdentifier(d.name) || ts.isStringLiteral(d.name)))
    return d.name.text;
  const n = symbol.getName();
  return n === "default" || n === "export=" || n.startsWith("__")
    ? "default"
    : n;
}

// Whether a variable (or a binding of a destructuring declaration) is `const`.
function isConstDeclaration(decl) {
  let n = decl;
  while (n && !ts.isVariableDeclarationList(n)) n = n.parent;
  return !!n && (n.flags & ts.NodeFlags.Const) !== 0;
}

function kindOfFacet(facet, comp) {
  switch (facet.category) {
    case "class":
      return "class";
    case "interface":
      return "interface";
    case "enum":
      return "enum";
    case "typealias":
      return "typealias";
    case "namespace":
    case "module":
      return "namespace";
    case "function":
      return comp ? "component" : "function";
    case "variable": {
      if (comp) return "component";
      const d = facet.decls[0];
      if (ts.isVariableDeclaration(d) || ts.isBindingElement(d)) {
        const type = checker.getTypeOfSymbolAtLocation(facet.symbol, d);
        if (type.getCallSignatures().length > 0) return "function";
        return isConstDeclaration(d) ? "constant" : "variable";
      }
      return "constant";
    }
  }
  return "variable";
}

const queue = [];

// Create the entities for one exported symbol under parent: the canonical item
// (one per facet) and an alias for every other name it is exported under. Each
// name is { name, order }, in the order of its own mention.
function claim(parent, exported, symbol) {
  const names = exported.map((e) => e.name);
  const orderOf = (name) => exported.find((e) => e.name === name).order;
  if (!isResolved(symbol)) {
    diag("warning", `${names[0]} could not be resolved and is not documented`);
    return;
  }
  const alias = (name, of) =>
    parent.children.push(
      new Entity({
        category: "alias",
        name,
        kind: of.kind,
        parent,
        aliasOf: of,
        order: orderOf(name),
      }),
    );
  const existing = documented.get(symbol);
  if (existing) {
    for (const name of names) {
      for (const target of existing) {
        if (!(target.parent === parent && target.name === name))
          alias(name, target);
      }
    }
    return;
  }
  const made = [];
  for (const facet of facetsOf(symbol)) {
    facet.symbol = symbol;
    const comp =
      facet.category === "variable" || facet.category === "function"
        ? detectComponent(facet.decls[0])
        : null;
    const decl = declaredName(facet, symbol, comp);
    let name;
    const nonDefault = names.filter((n) => n !== "default");
    if (names.includes(decl) && decl !== "default") name = decl;
    else if (nonDefault.length) name = nonDefault[0];
    else name = decl;
    const entity = new Entity({
      category: comp ? "component" : facet.category,
      kind: kindOfFacet(facet, comp),
      subkind: comp?.framework,
      name,
      declName: decl,
      symbol,
      decls: facet.decls,
      comp,
      parent,
      order: orderOf(names.includes(name) ? name : names[0]),
      exportDefault: names.length === 1 && names[0] === "default",
    });
    parent.children.push(entity);
    made.push(entity);
    register(symbol, entity);
    queue.push(entity);
  }
  // Names beyond the canonical one are aliases of every facet.
  for (const entity of made) {
    for (const n of names) {
      if (n === entity.name) continue;
      if (n === "default" && entity.exportDefault) continue;
      alias(n, entity);
    }
  }
}

// Exports of a module or namespace symbol, grouped by target and in source order.
function exportsOf(moduleSymbol, orderOf) {
  const entries = [];
  for (const exp of checker.getExportsOfModule(moduleSymbol)) {
    const name = exp.getName();
    const target = canonical(exp);
    entries.push({ name, target, order: orderOf(exp, target) });
  }
  entries.sort(
    (a, b) => cmpOrder(a.order, b.order) || (a.name < b.name ? -1 : 1),
  );
  const groups = [];
  const byTarget = new Map();
  for (const e of entries) {
    let g = byTarget.get(e.target);
    if (!g) {
      g = { target: e.target, names: [] };
      byTarget.set(e.target, g);
      groups.push(g);
    }
    if (!g.names.some((n) => n.name === e.name))
      g.names.push({ name: e.name, order: e.order });
  }
  return groups;
}

function cmpOrder(a, b) {
  if (a.file !== b.file) return a.file < b.file ? -1 : 1;
  if (a.pos !== b.pos) return a.pos - b.pos;
  if (a.inner && b.inner) return cmpOrder(a.inner, b.inner);
  return 0;
}

function firstDeclPos(symbol) {
  const d = symbol.declarations?.[0];
  return d ? declPos(d) : { file: "", pos: 0 };
}

const moduleSymbol = checker.getSymbolAtLocation(sourceFile);

// Position of an entry export: where the entry file mentions it; for names
// that arrive through `export * from`, the position of that statement.
function entryOrder() {
  const stars = [];
  for (const st of sourceFile.statements) {
    if (ts.isExportDeclaration(st) && !st.exportClause && st.moduleSpecifier) {
      const target = checker.getSymbolAtLocation(st.moduleSpecifier);
      const names = new Set(
        target
          ? checker.getExportsOfModule(target).map((s) => s.getName())
          : [],
      );
      stars.push({ pos: st.getStart(), names });
    }
  }
  return (exp, target) => {
    const own = exp.declarations?.find((d) => d.getSourceFile() === sourceFile);
    if (own) return { file: sourceFile.fileName, pos: own.getStart() };
    const star = stars.find((s) => s.names.has(exp.getName()));
    const inner = firstDeclPos(target);
    return {
      file: sourceFile.fileName,
      pos: star?.pos ?? Number.MAX_SAFE_INTEGER,
      inner,
    };
  };
}

const root = new Entity({
  category: "root",
  kind: "module",
  subkind: "library",
  name: NAME,
  parent: null,
  order: 0,
});

if (!moduleSymbol) {
  diag(
    "warning",
    "the entry file has no exports; the library documents nothing",
    entry,
    1,
  );
} else {
  for (const group of exportsOf(moduleSymbol, entryOrder()))
    claim(root, group.names, group.target);
}

// Members of types, enums, and namespaces.

function memberName(node) {
  if (
    ts.isIdentifier(node) ||
    ts.isStringLiteral(node) ||
    ts.isNumericLiteral(node) ||
    ts.isNoSubstitutionTemplateLiteral(node)
  ) {
    return node.text;
  }
  if (ts.isPrivateIdentifier(node)) return null;
  return oneLine(node.getText());
}

function memberSymbol(node) {
  let symbol;
  if (node.name) {
    try {
      symbol = checker.getSymbolAtLocation(node.name);
    } catch {
      symbol = undefined;
    }
  }
  return symbol ?? node.symbol;
}

function isPrivateMember(node) {
  if (hasModifier(node, ts.SyntaxKind.PrivateKeyword)) return true;
  return !!node.name && ts.isPrivateIdentifier(node.name);
}

function memberGroups(entity) {
  const groups = [];
  const index = new Map();
  const group = (key, init, node) => {
    let g = index.get(key);
    if (!g) {
      g = { ...init, nodes: [] };
      index.set(key, g);
      groups.push(g);
    }
    g.nodes.push(node);
    return g;
  };
  for (const decl of entity.decls) {
    for (const m of decl.members ?? []) {
      if (ts.isConstructorDeclaration(m)) {
        if (isPrivateMember(m)) continue;
        group(
          "constructor",
          { category: "constructor", name: "constructor", kind: "constructor" },
          m,
        );
        for (const p of m.parameters) {
          const isProp = (ts.getModifiers(p) ?? []).some((x) =>
            [
              ts.SyntaxKind.PublicKeyword,
              ts.SyntaxKind.ProtectedKeyword,
              ts.SyntaxKind.ReadonlyKeyword,
              ts.SyntaxKind.OverrideKeyword,
            ].includes(x.kind),
          );
          if (
            isProp &&
            ts.isIdentifier(p.name) &&
            !p.name.text.startsWith("_")
          ) {
            group(
              `param:${p.name.text}`,
              {
                category: "paramProperty",
                name: p.name.text,
                kind: "field",
                symbol: checker.getSymbolAtLocation(p.name),
              },
              p,
            );
          }
        }
      } else if (ts.isIndexSignatureDeclaration(m)) {
        const key = oneLine(textOf(m.parameters[0]));
        group(
          `index:${key}`,
          { category: "index", name: `[${key}]`, kind: "field" },
          m,
        );
      } else if (ts.isCallSignatureDeclaration(m)) {
        group(
          "call",
          { category: "callSignature", name: "()", kind: "method" },
          m,
        );
      } else if (ts.isConstructSignatureDeclaration(m)) {
        group(
          "new",
          { category: "constructSignature", name: "new()", kind: "method" },
          m,
        );
      } else if (
        ts.isPropertyDeclaration(m) ||
        ts.isPropertySignature(m) ||
        ts.isMethodDeclaration(m) ||
        ts.isMethodSignature(m) ||
        ts.isGetAccessorDeclaration(m) ||
        ts.isSetAccessorDeclaration(m)
      ) {
        if (isPrivateMember(m)) continue;
        const name = memberName(m.name);
        if (name === null || name.startsWith("_")) continue;
        const symbol = memberSymbol(m);
        const key = symbol ? symbol : `name:${name}`;
        const method = ts.isMethodDeclaration(m) || ts.isMethodSignature(m);
        const accessor =
          ts.isGetAccessorDeclaration(m) || ts.isSetAccessorDeclaration(m);
        group(
          key,
          {
            category: method ? "method" : accessor ? "accessor" : "field",
            name,
            kind: method ? "method" : accessor ? "property" : "field",
            symbol,
          },
          m,
        );
      }
    }
  }
  return groups;
}

function memberEntities(entity) {
  const out = [];
  for (const g of memberGroups(entity)) {
    // A member inherits the type's visibility rules.
    const nodes = g.nodes;
    if (nodes.some(isHiddenDecl)) continue;
    const e = new Entity({
      category: g.category,
      kind: g.kind,
      name: g.name,
      symbol: g.symbol,
      decls: nodes,
      parent: entity,
      order: declPos(nodes[0]),
    });
    out.push(e);
    if (g.symbol) register(g.symbol, e);
  }
  return out;
}

function enumEntities(entity) {
  const out = [];
  for (const decl of entity.decls) {
    for (const m of decl.members) {
      const name = memberName(m.name);
      if (name === null) continue;
      const symbol = memberSymbol(m);
      if (isHiddenDecl(m)) continue;
      const e = new Entity({
        category: "variant",
        kind: "variant",
        name,
        symbol,
        decls: [m],
        parent: entity,
        order: declPos(m),
      });
      out.push(e);
      if (symbol) register(symbol, e);
    }
  }
  return out;
}

function namespaceExports(entity) {
  const symbol = entity.symbol;
  const groups = exportsOf(symbol, (exp, target) =>
    firstDeclPos(exp.declarations?.length ? exp : target),
  );
  for (const g of groups) claim(entity, g.names, g.target);
}

while (queue.length) {
  const entity = queue.shift();
  if (isHiddenDecl(entity.decls[0]) && entity.parent !== root) continue;
  switch (entity.category) {
    case "class":
    case "interface":
      for (const m of memberEntities(entity)) entity.children.push(m);
      break;
    case "enum":
      for (const m of enumEntities(entity)) entity.children.push(m);
      break;
    case "namespace":
    case "module":
      namespaceExports(entity);
      break;
  }
}

// Hidden (@internal and similar) top-level declarations are not documented.
function dropHidden(entity) {
  entity.children = entity.children.filter((c) => {
    if (c.category === "alias") return !isHiddenEntity(c.aliasOf);
    return !isHiddenEntity(c);
  });
  for (const c of entity.children) dropHidden(c);
}

function isHiddenEntity(e) {
  return !!e.decls && e.decls.some(isHiddenDecl);
}

dropHidden(root);

// Forget the symbols of dropped entities, so links to them do not resolve.
function liveSet(entity, set = new Set()) {
  set.add(entity);
  for (const c of entity.children) liveSet(c, set);
  return set;
}
const live = liveSet(root);
for (const [symbol, list] of documented) {
  const kept = list.filter((e) => live.has(e));
  if (kept.length) documented.set(symbol, kept);
  else documented.delete(symbol);
}

function sortChildren(entity) {
  entity.children.sort((a, b) => cmpOrder(a.order, b.order));
  for (const c of entity.children) sortChildren(c);
}
// Root exports keep export order (a stable sort keeps facets and aliases in
// creation order); members sort by position in the declaring file.
sortChildren(root);

// ---------------------------------------------------------------------------
// Describing entities
// ---------------------------------------------------------------------------

// Names of the type parameters in scope for an entity: its own, then those of
// every enclosing type.
function typeParamsOf(node) {
  return (node.typeParameters ?? []).map((tp) => {
    const out = { name: tp.name.text };
    if (tp.constraint) out.bound = written(tp.constraint);
    if (tp.default) out.default = written(tp.default);
    const mods = modifierTexts(tp, new Set());
    return { ...out, prefix: mods.length ? `${mods.join(" ")} ` : "" };
  });
}

function typeParamsText(tps) {
  if (tps.length === 0) return "";
  return `<${tps
    .map((tp) => {
      let t = `${tp.prefix ?? ""}${tp.name}`;
      if (tp.bound) t += ` extends ${tp.bound}`;
      if (tp.default) t += ` = ${tp.default}`;
      return t;
    })
    .join(", ")}>`;
}

function publicTypeParams(tps, doc) {
  return tps.map((tp) => {
    const out = { name: tp.name };
    if (tp.bound) out.bound = tp.bound;
    if (tp.default) out.default = tp.default;
    const d = doc?.typeParams.get(tp.name);
    if (d) out.doc = d;
    return out;
  });
}

function setTypeParams(out, typeParams) {
  if (typeParams.length) out.typeParams = typeParams;
}

function stripUndefined(type) {
  return type.replace(/\s*\|\s*undefined(?=\s*(?:\||$))/g, "");
}

// A call form: one way to call a function, method, or constructor.
//   { signature, typeParams, params, returns, doc }
function buildForm(sig, { decl, asWritten, label, prefix = "", doc: given }) {
  const doc = given !== undefined ? given : decl ? parseDoc(decl) : null;
  const tps =
    decl && asWritten
      ? typeParamsOf(decl)
      : (sig.typeParameters ?? []).map((tp) => {
          const d = tp.symbol?.declarations?.find(
            ts.isTypeParameterDeclaration,
          );
          const base = d
            ? typeParamsOf({ typeParameters: [d] })[0]
            : { name: tp.symbol.getName(), prefix: "" };
          return base;
        });
  const params = [];
  const texts = [];
  const declParams = decl?.parameters ?? [];
  const thisDecl = declParams.find(
    (p) => ts.isIdentifier(p.name) && p.name.text === "this",
  );
  if (thisDecl) texts.push(written(thisDecl));
  const real = declParams.filter((p) => p !== thisDecl);
  sig.parameters.forEach((symbol, i) => {
    const pd = asWritten
      ? real[i]
      : symbol.valueDeclaration && ts.isParameter(symbol.valueDeclaration)
        ? symbol.valueDeclaration
        : undefined;
    const rest = !!pd?.dotDotDotToken;
    const hasDefault = !!pd?.initializer;
    const optional =
      !rest &&
      (hasDefault ||
        !!pd?.questionToken ||
        (!pd && (symbol.flags & ts.SymbolFlags.Optional) !== 0));
    let name = symbol.getName();
    if (pd && !ts.isIdentifier(pd.name)) name = oneLine(textOf(pd.name));
    let type;
    if (asWritten && pd?.type) type = written(pd.type);
    else {
      const t = checker.getTypeOfSymbolAtLocation(
        symbol,
        pd ?? decl ?? symbol.valueDeclaration ?? sourceFile,
      );
      type = typeText(t, pd ?? decl);
      if (optional) type = stripUndefined(type);
    }
    const def = hasDefault ? written(pd.initializer) : "";
    const p = { name, kind: rest ? "var-positional" : "positional", type };
    if (def) p.default = def;
    if (optional) p.optional = true;
    const d = doc?.params.get(name) ?? doc?.params.get(symbol.getName());
    if (d) p.doc = d;
    params.push(p);
    const mods = pd ? modifierTexts(pd, SKIP_MODS) : [];
    texts.push(
      `${mods.length ? `${mods.join(" ")} ` : ""}${rest ? "..." : ""}${name}${optional && !hasDefault ? "?" : ""}${type ? `: ${type}` : ""}${def ? ` = ${def}` : ""}`,
    );
  });

  let returnType = "";
  if (
    !ts.isConstructorDeclaration(decl ?? {}) &&
    !(decl && ts.isSetAccessorDeclaration(decl))
  ) {
    if (asWritten && decl?.type) returnType = written(decl.type);
    else returnType = typeText(checker.getReturnTypeOfSignature(sig), decl);
  }
  const typeParams = publicTypeParams(tps, doc);
  const signature = `${prefix}${label}${typeParamsText(tps)}(${texts.join(", ")})${returnType ? `: ${returnType}` : ""}`;
  const returnsDoc = doc?.returns ?? "";
  let returns;
  if (returnType && (returnType !== "void" || returnsDoc)) {
    returns = { type: returnType };
    if (returnsDoc) returns.doc = returnsDoc;
  } else if (returnsDoc) returns = { doc: returnsDoc };
  return { signature, typeParams, params, returns, doc };
}

function signatureOf(decl) {
  return checker.getSignatureFromDeclaration(decl);
}

// The forms of a callable entity: its overload signatures, or its single
// declaration. `impl` is the implementation declaration when overloads hide it.
function callableForms(entity, label, prefixOf) {
  const decls = entity.decls;
  const withBody = decls.filter((d) => d.body);
  const bodyless = decls.filter((d) => !d.body);
  let formDecls = decls;
  let impl = null;
  if (withBody.length > 0 && bodyless.length > 0) {
    formDecls = bodyless;
    impl = withBody[0];
  } else if (withBody.length > 1) {
    formDecls = [withBody[0]];
  }
  const forms = formDecls
    .map((d) => {
      const sig = signatureOf(d);
      if (!sig) return null;
      return buildForm(sig, {
        decl: d,
        asWritten: true,
        label,
        prefix: prefixOf(d),
      });
    })
    .filter(Boolean);
  return { forms, impl };
}

function functionPrefix(decl) {
  const parts = [];
  if (hasModifier(decl, ts.SyntaxKind.AsyncKeyword)) parts.push("async");
  return `${parts.map((p) => `${p} `).join("")}function${decl.asteriskToken ? "*" : ""} `;
}

function methodPrefix(decl) {
  const mods = modifierTexts(decl, SKIP_MODS);
  return mods.length ? `${mods.join(" ")} ` : "";
}

function formToOverload(f) {
  const o = { signature: f.signature };
  if (f.typeParams.length) o.typeParams = f.typeParams;
  if (f.params.length) o.params = f.params;
  if (f.returns) o.returns = f.returns;
  const { summary, description } = proseOf(f.doc);
  const doc = [summary, description].filter(Boolean).join("\n\n");
  if (doc) o.doc = doc;
  return o;
}

// Fill the callable fields of out from forms.
function applyForms(out, forms, impl) {
  const first = forms[0];
  out.signature = first.signature;
  if (first.typeParams.length) out.typeParams = first.typeParams;
  if (first.params.length) out.params = first.params;
  if (first.returns) out.returns = first.returns;
  const implDoc = impl ? parseDoc(impl) : null;
  let doc;
  if (forms.length > 1) {
    out.overloads = forms.map(formToOverload);
    // One page-level description: the implementation's when it has one, else
    // the first form's. Tags that no form field carries merge across forms.
    const lead = implDoc ?? first.doc;
    const merged = mergeDocs(
      [
        lead,
        ...forms.map((f) => f.doc).filter((d) => d !== lead),
        implDoc,
      ].filter((d, i, a) => d && a.indexOf(d) === i),
    );
    doc = merged
      ? {
          ...merged,
          body: lead?.body ?? "",
          remarks: lead?.remarks ?? "",
          deprecated: partialDeprecation(forms, implDoc),
        }
      : null;
  } else {
    doc = mergeDocs([first.doc, implDoc]);
  }
  for (const r of doc?.raises ?? []) {
    out.raises ??= [];
    if (!out.raises.some((x) => x.type === r.type && x.doc === r.doc)) {
      const raise = { type: r.type };
      if (r.key) raise.key = r.key;
      if (r.doc) raise.doc = r.doc;
      out.raises.push(raise);
    }
  }
  applyDoc(out, doc);
  return doc;
}

// A deprecation that holds for the whole callable: the implementation's, or
// one that every form carries. A single deprecated form keeps its note in that
// form's doc only.
function partialDeprecation(forms, implDoc) {
  if (implDoc?.deprecated) return implDoc.deprecated;
  if (forms.length && forms.every((f) => f.doc?.deprecated))
    return forms[0].doc.deprecated;
  return null;
}

function visibilityOf(node) {
  if (hasModifier(node, ts.SyntaxKind.ProtectedKeyword)) return "protected";
  return "";
}

function memberModifiers(out, node) {
  if (hasModifier(node, ts.SyntaxKind.StaticKeyword))
    addModifier(out, "static");
  if (hasModifier(node, ts.SyntaxKind.AbstractKeyword))
    addModifier(out, "abstract");
  if (hasModifier(node, ts.SyntaxKind.ReadonlyKeyword))
    addModifier(out, "readonly");
  if (hasModifier(node, ts.SyntaxKind.OverrideKeyword))
    addModifier(out, "override");
  if (hasModifier(node, ts.SyntaxKind.AsyncKeyword)) addModifier(out, "async");
  if (node.questionToken) addModifier(out, "optional");
  if (node.asteriskToken) addModifier(out, "generator");
}

function valueText(initializer) {
  if (!initializer) return "";
  const text = written(initializer);
  return text.length > 160 ? "" : text;
}

function heritage(decl) {
  const bases = [];
  const texts = [];
  for (const clause of decl.heritageClauses ?? []) {
    const relation =
      clause.token === ts.SyntaxKind.ImplementsKeyword
        ? "implements"
        : "extends";
    const items = [];
    for (const t of clause.types) {
      const text = written(t);
      items.push(text);
      let key = "";
      const name = t.expression;
      const symbol = checker.getSymbolAtLocation(
        ts.isPropertyAccessExpression(name) ? name.name : name,
      );
      key = entityOfSymbol(symbol)?.key ?? "";
      const base = { text, relation };
      if (key) base.key = key;
      bases.push(base);
    }
    texts.push(
      `${clause.token === ts.SyntaxKind.ImplementsKeyword ? "implements" : "extends"} ${items.join(", ")}`,
    );
  }
  return { bases, text: texts.join(" ") };
}

function describeType(entity, out) {
  // class, interface
  const decls = entity.decls;
  const primary = decls[0];
  const tps = typeParamsOf(primary);
  const doc = mergeDocs(decls.map(parseDoc));
  setTypeParams(out, publicTypeParams(tps, doc));
  const bases = [];
  const clauses = [];
  for (const d of decls) {
    const h = heritage(d);
    bases.push(...h.bases);
    if (h.text) clauses.push(h.text);
  }
  if (bases.length) out.bases = bases;
  const mods = [];
  if (hasModifier(primary, ts.SyntaxKind.AbstractKeyword)) {
    mods.push("abstract ");
    addModifier(out, "abstract");
  }
  const keyword = ts.isClassDeclaration(primary) ? "class" : "interface";
  out.signature = `${mods.join("")}${keyword} ${entity.name}${typeParamsText(tps)}${clauses.length ? ` ${clauses.join(" ")}` : ""}`;
  const decorators = decoratorsOf(primary);
  if (decorators.length) out.decorators = decorators;
  applyDoc(out, doc);
}

function describeEnum(entity, out) {
  const decls = entity.decls;
  const isConst = decls.some((d) => hasModifier(d, ts.SyntaxKind.ConstKeyword));
  if (isConst) addModifier(out, "const");
  out.signature = `${isConst ? "const " : ""}enum ${entity.name}`;
  applyDoc(out, mergeDocs(decls.map(parseDoc)));
}

function describeVariant(entity, out) {
  const m = entity.decls[0];
  let value = "";
  if (m.initializer) value = written(m.initializer);
  else {
    const constant = checker.getConstantValue(m);
    if (constant !== undefined)
      value =
        typeof constant === "string"
          ? JSON.stringify(constant)
          : String(constant);
  }
  out.signature = value ? `${entity.name} = ${value}` : entity.name;
  if (value) out.value = value;
  applyDoc(out, parseDoc(m));
}

function describeAlias(entity, out) {
  const d = entity.decls[0];
  const tps = typeParamsOf(d);
  const typeSrc = dropLeadingOperator(written(d.type));
  out.type = typeSrc;
  out.signature = `type ${entity.name}${typeParamsText(tps)} = ${typeSrc}`;
  const doc = mergeDocs(entity.decls.map(parseDoc));
  setTypeParams(out, publicTypeParams(tps, doc));
  applyDoc(out, doc);
}

function describeNamespace(entity, out) {
  out.signature = `namespace ${entity.name}`;
  applyDoc(out, mergeDocs(entity.decls.map(parseDoc)));
}

function propTypeText(prop, d) {
  const optional = (prop.flags & ts.SymbolFlags.Optional) !== 0;
  let type = typeText(checker.getTypeOfSymbolAtLocation(prop, d), d);
  if (optional) type = stripUndefined(type);
  return type;
}

// Props of a component, with the doc of the component for fallback.
function componentProps(comp, componentDoc) {
  const out = [];
  const add = (p) => {
    if (!p.doc) {
      const d =
        componentDoc?.params.get(p.name) ??
        componentDoc?.params.get(`props.${p.name}`);
      if (d) p.doc = d;
    }
    out.push(p);
  };
  if (comp.propsObject) {
    for (const p of comp.propsObject.properties) {
      if (!p.name) continue;
      const name = propertyName(p.name);
      let type = "";
      let def = "";
      let required = false;
      if (ts.isPropertyAssignment(p)) {
        const v = p.initializer;
        if (ts.isObjectLiteralExpression(v)) {
          for (const op of v.properties) {
            if (!op.name) continue;
            const key = propertyName(op.name);
            if (ts.isPropertyAssignment(op)) {
              if (key === "type") type = constructorTypeName(op.initializer);
              else if (key === "required")
                required = op.initializer.kind === ts.SyntaxKind.TrueKeyword;
              else if (key === "default") def = written(op.initializer);
            } else if (ts.isMethodDeclaration(op) && key === "default") {
              def = written(op);
            }
          }
        } else {
          type = constructorTypeName(v);
        }
      }
      const prop = { name, kind: "prop" };
      if (type) prop.type = type;
      if (def) prop.default = def;
      if (!required) prop.optional = true;
      const { summary, description } = proseOf(parseDoc(p));
      const doc = [summary, description].filter(Boolean).join("\n\n");
      if (doc) prop.doc = doc;
      add(prop);
    }
  } else if (comp.propsType) {
    const defaults = bindingDefaults(comp.paramDecl);
    for (const prop of checker.getPropertiesOfType(comp.propsType)) {
      const d = prop.valueDeclaration ?? prop.declarations?.[0];
      if (d) {
        // Attributes inherited from typings in node_modules or the standard
        // library (for example React.HTMLAttributes) are not the component's.
        const sf = d.getSourceFile();
        if (
          program.isSourceFileDefaultLibrary(sf) ||
          /[\\/]node_modules[\\/]/.test(sf.fileName)
        )
          continue;
        if (isPrivateMember(d)) continue;
        if (isHiddenDecl(d)) continue;
      }
      const name = prop.getName();
      const optional = (prop.flags & ts.SymbolFlags.Optional) !== 0;
      const hasDefault = Object.prototype.hasOwnProperty.call(defaults, name);
      const p = { name, kind: "prop" };
      if (d) p.type = propTypeText(prop, d);
      if (hasDefault) p.default = defaults[name];
      if (optional || hasDefault) p.optional = true;
      const { summary, description } = proseOf(d ? parseDoc(d) : null);
      const doc = [summary, description].filter(Boolean).join("\n\n");
      if (doc) p.doc = doc;
      add(p);
    }
  }
  return out;
}

// Map a Vue prop runtime constructor to a TypeScript type.
function constructorTypeName(node) {
  if (ts.isArrayLiteralExpression(node))
    return node.elements.map(constructorTypeName).join(" | ");
  switch (node.getText()) {
    case "String":
      return "string";
    case "Number":
      return "number";
    case "Boolean":
      return "boolean";
    case "Array":
      return "unknown[]";
    case "Object":
      return "object";
    case "Function":
      return "Function";
    default:
      return node.getText();
  }
}

function describeComponent(entity, out) {
  const decl = entity.decls[0];
  const doc = parseDoc(decl);
  const props = componentProps(entity.comp, doc);
  if (props.length) out.params = props;
  const shape = props
    .map(
      (p) => `${p.name}${p.optional ? "?" : ""}${p.type ? `: ${p.type}` : ""}`,
    )
    .join("; ");
  out.signature = `${entity.exportDefault ? "export default " : ""}${entity.name}(${shape ? `props: { ${shape} }` : ""})`;
  applyDoc(out, doc);
}

function describeFunction(entity, out) {
  const decl0 = entity.decls[0];
  const prefix = entity.exportDefault ? "export default " : "";
  const { forms, impl } = callableForms(
    entity,
    entity.name,
    (d) => prefix + functionPrefix(d),
  );
  if (forms.length === 0) {
    out.signature = `function ${entity.name}()`;
    return;
  }
  if (hasModifier(decl0, ts.SyntaxKind.AsyncKeyword)) addModifier(out, "async");
  if (decl0.asteriskToken) addModifier(out, "generator");
  applyForms(out, forms, impl);
}

function describeVariable(entity, out) {
  const decl = entity.decls[0];
  const prefix = entity.exportDefault ? "export default " : "";
  const isExportAssignment = ts.isExportAssignment(decl);
  const doc = parseDoc(decl);
  // A destructured binding's initializer is its fallback, not its value.
  const initializer = isExportAssignment
    ? decl.expression
    : ts.isBindingElement(decl)
      ? undefined
      : decl.initializer;

  if (entity.kind === "function") {
    const fn = unwrapFunction(initializer);
    let forms;
    if (fn) {
      // The doc belongs to the variable statement, not to the function node.
      forms = [
        buildForm(signatureOf(fn), {
          decl: fn,
          asWritten: true,
          label: entity.name,
          prefix: `${prefix}${functionPrefix(fn)}`,
          doc,
        }),
      ];
      if (hasModifier(fn, ts.SyntaxKind.AsyncKeyword))
        addModifier(out, "async");
    } else {
      // Callable by its type: every call signature is a form, and a single
      // one is documented by the variable itself.
      const sigs = checker
        .getTypeOfSymbolAtLocation(entity.symbol, decl)
        .getCallSignatures();
      forms = sigs.map((sig) =>
        buildForm(sig, {
          decl: sig.declaration,
          asWritten: false,
          label: entity.name,
          prefix: `${prefix}function `,
          doc: sigs.length === 1 && doc ? doc : undefined,
        }),
      );
    }
    applyForms(out, forms, null);
    if (forms.length > 1 && doc) applyDoc(out, doc);
    return;
  }

  let type = "";
  if (decl.type) type = written(decl.type);
  else {
    let t = isExportAssignment
      ? checker.getTypeAtLocation(decl.expression)
      : checker.getTypeOfSymbolAtLocation(entity.symbol, decl);
    if (entity.kind === "constant") t = checker.getBaseTypeOfLiteralType(t);
    type = typeText(t, decl);
  }
  const value = valueText(initializer) || doc?.defaultValue || "";
  const keyword = entity.kind === "constant" ? "const" : "let";
  const valueSuffix = value && value.length <= 80 ? ` = ${value}` : "";
  if (isExportAssignment) {
    // `export default <expression>` has no name to declare.
    out.signature = valueSuffix
      ? `export default ${value}`
      : `export default: ${type}`;
  } else {
    out.signature = `${prefix}${keyword} ${entity.name}: ${type}${valueSuffix}`;
  }
  out.type = type;
  if (value) out.value = value;
  applyDoc(out, doc);
}

function describeMethod(entity, out) {
  const decl0 = entity.decls[0];
  const label =
    entity.category === "callSignature"
      ? ""
      : entity.category === "constructSignature"
        ? "new "
        : entity.name + (decl0.questionToken ? "?" : "");
  const { forms, impl } = callableForms(entity, label, (d) => methodPrefix(d));
  if (forms.length === 0) {
    out.signature = entity.name;
    return;
  }
  memberModifiers(out, decl0);
  const vis = visibilityOf(decl0);
  if (vis) out.visibility = vis;
  const decorators = decoratorsOf(decl0);
  if (decorators.length) out.decorators = decorators;
  applyForms(out, forms, impl);
}

function describeConstructor(entity, out) {
  const withBody = entity.decls.filter((d) => d.body);
  const bodyless = entity.decls.filter((d) => !d.body);
  const formDecls =
    withBody.length && bodyless.length
      ? bodyless
      : entity.decls.slice(0, withBody.length > 1 ? 1 : undefined);
  const impl = withBody.length && bodyless.length ? withBody[0] : null;
  const forms = formDecls.map((d) =>
    buildForm(signatureOf(d), {
      decl: d,
      asWritten: true,
      label: "constructor",
      prefix: methodPrefix(d),
    }),
  );
  const vis = visibilityOf(formDecls[0]);
  if (vis) out.visibility = vis;
  applyForms(out, forms, impl);
}

function describeField(entity, out) {
  const decl = entity.decls[0];
  if (entity.category === "index") {
    const typeNode = decl.type;
    const type = typeNode ? written(typeNode) : "any";
    memberModifiers(out, decl);
    out.type = type;
    out.signature = `${hasModifier(decl, ts.SyntaxKind.ReadonlyKeyword) ? "readonly " : ""}${entity.name}: ${type}`;
    applyDoc(out, parseDoc(decl));
    return;
  }
  const isParam = ts.isParameter(decl);
  const doc = isParam ? parseDoc(decl.parent) : parseDoc(decl);
  memberModifiers(out, decl);
  const vis = visibilityOf(decl);
  if (vis) out.visibility = vis;
  let type = "";
  if (decl.type) type = written(decl.type);
  else {
    const symbol = entity.symbol ?? memberSymbol(decl);
    if (symbol) {
      type = typeText(checker.getTypeOfSymbolAtLocation(symbol, decl), decl);
      if (decl.questionToken) type = stripUndefined(type);
    }
  }
  const value = valueText(decl.initializer) || doc?.defaultValue || "";
  const mods = modifierTexts(decl, SKIP_MODS);
  const valueSuffix = value && value.length <= 80 ? ` = ${value}` : "";
  out.signature = `${mods.length ? `${mods.join(" ")} ` : ""}${entity.name}${decl.questionToken ? "?" : ""}${type ? `: ${type}` : ""}${valueSuffix}`;
  if (type) out.type = type;
  if (value) out.value = value;
  const decorators = isParam ? [] : decoratorsOf(decl);
  if (decorators.length) out.decorators = decorators;
  if (isParam) {
    const { summary, description } = proseOf({
      body: doc?.params.get(entity.name) ?? "",
      remarks: "",
    });
    if (summary) out.summary = summary;
    if (description) out.description = description;
  } else applyDoc(out, doc);
}

function describeAccessor(entity, out) {
  const getter = entity.decls.find(ts.isGetAccessorDeclaration);
  const setter = entity.decls.find(ts.isSetAccessorDeclaration);
  const primary = getter ?? setter;
  memberModifiers(out, primary);
  if (!setter) addModifier(out, "readonly");
  const vis = visibilityOf(primary);
  if (vis) out.visibility = vis;
  let type = "";
  if (getter?.type) type = written(getter.type);
  else if (setter?.parameters[0]?.type)
    type = written(setter.parameters[0].type);
  else if (entity.symbol)
    type = typeText(
      checker.getTypeOfSymbolAtLocation(entity.symbol, primary),
      primary,
    );
  const mods = modifierTexts(primary, SKIP_MODS).filter(
    (m) => m !== "readonly",
  );
  const prefix = mods.length ? `${mods.join(" ")} ` : "";
  const parts = [];
  if (getter) parts.push(`${prefix}get ${entity.name}(): ${type}`);
  if (setter) {
    const p = setter.parameters[0];
    parts.push(`${prefix}set ${entity.name}(${p ? written(p) : "value"})`);
  }
  out.signature = parts.join("; ");
  if (type) out.type = type;
  const decorators = decoratorsOf(primary);
  if (decorators.length) out.decorators = decorators;
  applyDoc(out, mergeDocs([parseDoc(getter), parseDoc(setter)]));
}

function describeAliasEntry(entity, out) {
  const target = entity.aliasOf;
  out.aliasOfKey = target.key;
  out.signature =
    target.name === entity.name
      ? `export { ${entity.name} }`
      : `export { ${target.name} as ${entity.name} }`;
}

function describeRoot(entity, out) {
  const doc = packageDoc();
  applyDoc(out, doc);
  if (!out.summary && pkg.description) out.summary = pkg.description;
  const loc = { file: sourceFile.fileName, line: 1 };
  out.source = loc;
}

// The entry file's `@packageDocumentation` comment, when it has one.
function packageDoc() {
  for (const st of sourceFile.statements) {
    for (const block of st.jsDoc ?? []) {
      if (
        (block.tags ?? []).some(
          (t) => t.tagName.text === "packageDocumentation",
        )
      ) {
        return parseBlock(block, sourceFile);
      }
    }
  }
  return null;
}

function describe(entity) {
  const out = {
    key: entity.key,
    parentKey: entity.parent?.key ?? "",
    kind: entity.kind,
    name: entity.name,
  };
  if (entity.subkind) out.subkind = entity.subkind;
  if (entity.category === "alias") {
    describeAliasEntry(entity, out);
  } else {
    switch (entity.category) {
      case "root":
        describeRoot(entity, out);
        break;
      case "class":
      case "interface":
        describeType(entity, out);
        break;
      case "enum":
        describeEnum(entity, out);
        break;
      case "typealias":
        describeAlias(entity, out);
        break;
      case "namespace":
      case "module":
        describeNamespace(entity, out);
        break;
      case "component":
        describeComponent(entity, out);
        break;
      case "function":
        describeFunction(entity, out);
        break;
      case "variable":
        describeVariable(entity, out);
        break;
      case "method":
      case "callSignature":
      case "constructSignature":
        describeMethod(entity, out);
        break;
      case "constructor":
        describeConstructor(entity, out);
        break;
      case "field":
      case "paramProperty":
      case "index":
        describeField(entity, out);
        break;
      case "accessor":
        describeAccessor(entity, out);
        break;
      case "variant":
        describeVariant(entity, out);
        break;
    }
    const decl = entity.decls?.[0];
    if (decl && !out.source) {
      const loc = locationOf(decl);
      if (loc) out.source = loc;
    }
  }
  if (out.modifiers) out.modifiers.sort();
  return out;
}

// ---------------------------------------------------------------------------
// Externals: well-known library types that signatures may link to
// ---------------------------------------------------------------------------

const MDN =
  "https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/";
const TS_UTILITY =
  "https://www.typescriptlang.org/docs/handbook/utility-types.html#";
const EXTERNAL_TYPES = {
  Array: `${MDN}Array`,
  ReadonlyArray: `${MDN}Array`,
  Promise: `${MDN}Promise`,
  PromiseLike: `${MDN}Promise`,
  Map: `${MDN}Map`,
  ReadonlyMap: `${MDN}Map`,
  Set: `${MDN}Set`,
  ReadonlySet: `${MDN}Set`,
  WeakMap: `${MDN}WeakMap`,
  WeakSet: `${MDN}WeakSet`,
  Date: `${MDN}Date`,
  RegExp: `${MDN}RegExp`,
  Error: `${MDN}Error`,
  RangeError: `${MDN}RangeError`,
  TypeError: `${MDN}TypeError`,
  SyntaxError: `${MDN}SyntaxError`,
  ReferenceError: `${MDN}ReferenceError`,
  Function: `${MDN}Function`,
  Symbol: `${MDN}Symbol`,
  BigInt: `${MDN}BigInt`,
  ArrayBuffer: `${MDN}ArrayBuffer`,
  Uint8Array: `${MDN}Uint8Array`,
  Iterable:
    "https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols#the_iterable_protocol",
  Iterator:
    "https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols#the_iterator_protocol",
  AsyncIterable:
    "https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols#the_async_iterator_and_async_iterable_protocols",
  Partial: `${TS_UTILITY}partialtype`,
  Required: `${TS_UTILITY}requiredtype`,
  Readonly: `${TS_UTILITY}readonlytype`,
  Record: `${TS_UTILITY}recordkeys-type`,
  Pick: `${TS_UTILITY}picktype-keys`,
  Omit: `${TS_UTILITY}omittype-keys`,
  Exclude: `${TS_UTILITY}excludeuniontype-excludedmembers`,
  Extract: `${TS_UTILITY}extracttype-union`,
  NonNullable: `${TS_UTILITY}nonnullabletype`,
  Parameters: `${TS_UTILITY}parameterstype`,
  ConstructorParameters: `${TS_UTILITY}constructorparameterstype`,
  ReturnType: `${TS_UTILITY}returntypetype`,
  InstanceType: `${TS_UTILITY}instancetypetype`,
  Awaited: `${TS_UTILITY}awaitedtype`,
};

// The names of EXTERNAL_TYPES that resolve to the standard library here (a
// project type of the same name takes precedence).
function externals() {
  const out = {};
  let inScope;
  try {
    inScope = checker.getSymbolsInScope(
      sourceFile,
      ts.SymbolFlags.Type | ts.SymbolFlags.Value,
    );
  } catch {
    return out;
  }
  const lib = new Map();
  for (const s of inScope) {
    const name = s.getName();
    if (Object.prototype.hasOwnProperty.call(EXTERNAL_TYPES, name)) {
      const decls = s.declarations ?? [];
      if (
        decls.length &&
        decls.every((d) =>
          program.isSourceFileDefaultLibrary(d.getSourceFile()),
        )
      ) {
        lib.set(name, EXTERNAL_TYPES[name]);
      }
    }
  }
  for (const name of [...lib.keys()].sort()) out[name] = lib.get(name);
  return out;
}

// ---------------------------------------------------------------------------
// Output
// ---------------------------------------------------------------------------

const items = [];
function emit(entity) {
  items.push(describe(entity));
  for (const c of entity.children) emit(c);
}
emit(root);

// Type errors that point at a module that cannot be found make types fall
// back to `any`; report those for the files that contributed items.
const contributing = new Set();
for (const list of documented.values()) {
  for (const e of list)
    for (const d of e.decls ?? []) contributing.add(d.getSourceFile());
}
contributing.add(sourceFile);
for (const sf of [...contributing].sort((a, b) =>
  a.fileName < b.fileName ? -1 : 1,
)) {
  if (!isProjectFile(sf)) continue;
  for (const d of program.getSemanticDiagnostics(sf)) {
    if (d.code === 2307 || d.code === 2792) tsDiagnostic("warning", d);
  }
}
if (droppedDiagnostics > 0) {
  diag("info", `${droppedDiagnostics} more diagnostics were left out`);
}

const payload = {
  version: pkg.version,
  toolVersion: ts.version,
  packageDir: pkg.dir,
  externals: externals(),
  diagnostics,
  items,
};
writeFileSync(OUT, JSON.stringify(payload, null, 1));
console.error(
  `extract-typescript.mjs: wrote ${OUT} (${items.length} items for ${NAME})`,
);
