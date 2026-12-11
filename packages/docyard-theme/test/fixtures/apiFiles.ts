import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import type {
  DocyardFile,
  DocyardItem,
  DocyardKind,
} from "../../app/types/docyard-api";
import { idNames, parentId } from "../../app/utils/apiId";

type ItemInit = Partial<DocyardItem> & { id: string; kind: DocyardKind };

/**
 * A file from item stubs listed parents first: name, path, parent, and order
 * (position among siblings) are derived from the ids, as the extractors'
 * normalization does.
 */
export function makeFile(
  language: DocyardFile["language"],
  name: string,
  inits: ItemInit[],
  extra: Partial<DocyardFile> = {},
): DocyardFile {
  const counts = new Map<string, number>();
  const items = inits.map((init) => {
    const parent = parentId(init.id);
    const order = counts.get(parent) ?? 0;
    counts.set(parent, order + 1);
    const names = idNames(init.id);
    const item: DocyardItem = {
      ...init,
      name: names[names.length - 1]!,
      path: names,
      order,
    };
    if (parent) item.parent = parent;
    return item;
  });
  return {
    docyard: "2",
    language,
    name,
    format: "markdown",
    root: inits[0]!.id,
    generator: { name: `docyard-${language}`, version: "dev" },
    items,
    ...extra,
  };
}

/** A small Python-like API: modules, a class with members, an alias. */
export function pythonLikeFile(): DocyardFile {
  return makeFile("python", "pkg", [
    { id: "pkg", kind: "module", subkind: "package", summary: "The package." },
    { id: "pkg.workers", kind: "module", synthesized: true },
    { id: "pkg.workers.run", kind: "function", summary: "Run `jobs`." },
    { id: "pkg.workers.Retry", kind: "class" },
    { id: "pkg.Base", kind: "class", summary: "A base." },
    {
      id: "pkg.Queue",
      kind: "class",
      summary: "A [queue](docyard:pkg.Base).",
      bases: [{ text: "Base", id: "pkg.Base", relation: "extends" }],
    },
    { id: "pkg.Queue.__init__", kind: "constructor", synthesized: true },
    { id: "pkg.Queue.put", kind: "method", summary: "Add an item." },
    { id: "pkg.Queue.size", kind: "property" },
    { id: "pkg.Queue._lock", kind: "field", visibility: "private" },
    {
      id: "pkg.Queue.describe",
      kind: "method",
      inheritedFrom: "pkg.Base.describe",
    },
    { id: "pkg.Retry", kind: "class", aliasOf: "pkg.workers.Retry" },
    { id: "pkg.deprecated_fn", kind: "function", deprecated: {} },
  ]);
}

/** An OpenAPI-like file: two tags (one operation under both), schemas. */
export function openApiLikeFile(): DocyardFile {
  const op = (
    id: string,
    method: "GET" | "POST",
    route: string,
    operationId: string,
    tags: string[],
    extra: Partial<DocyardItem> = {},
  ): ItemInit => ({
    id,
    kind: "operation",
    subkind: method.toLowerCase(),
    http: { method, route, operationId, tags },
    ...extra,
  });
  return makeFile(
    "openapi",
    "widgets",
    [
      {
        id: "widgets",
        kind: "module",
        subkind: "api",
        description: "A *small* API.\n\n```http\nGET /widgets\n```",
      },
      {
        id: "widgets.Widgets",
        kind: "module",
        subkind: "tag",
        description: "Everything about widgets.",
      },
      op(
        "widgets.Widgets.listWidgets",
        "GET",
        "/widgets",
        "listWidgets",
        ["Widgets"],
        {
          summary: "List `widgets`",
        },
      ),
      op(
        "widgets.Widgets.createWidget",
        "POST",
        "/widgets",
        "createWidget",
        ["Widgets", "Admin Tools"],
        {
          deprecated: { message: "Use bulk." },
        },
      ),
      { id: "widgets.Admin%20Tools", kind: "module", subkind: "tag" },
      op(
        "widgets.Admin%20Tools.getHealth",
        "GET",
        "/health/{id}",
        "getHealth",
        ["Admin Tools"],
      ),
      op("widgets.ping", "GET", "/ping", "ping", []),
      {
        id: "widgets.schemas",
        kind: "module",
        subkind: "schemas",
        synthesized: true,
      },
      { id: "widgets.schemas.Widget", kind: "schema" },
      { id: "widgets.schemas.Widget.id", kind: "field" },
    ],
    {
      title: "Widgets API",
      version: "1.2.0",
      spec: "widgets.openapi.yaml",
      servers: [
        { url: "https://api.example.org/v1", description: "Production" },
      ],
    },
  );
}

const TESTDATA = resolve(
  import.meta.dirname,
  "../../../docyard/internal/schema/testdata",
);

/** The Go package's validated sample files, when the repository has them. */
export function goSample(name: string): DocyardFile | null {
  const path = resolve(TESTDATA, `${name}.docs.json`);
  return existsSync(path)
    ? (JSON.parse(readFileSync(path, "utf8")) as DocyardFile)
    : null;
}
