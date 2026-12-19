import { describe, expect, it } from "vitest";
import {
  goSample,
  makeFile,
  openApiLikeFile,
  pythonLikeFile,
} from "../../test/fixtures/apiFiles";
import { buildApiView, fileMeta, indexApiFile } from "./apiView";

const view = (slug: string[]) =>
  buildApiView(indexApiFile(pythonLikeFile()), slug);

describe("buildApiView on an item page", () => {
  it("returns the item with its members in source order", () => {
    const v = view(["Queue"]);
    expect(v.notFound).toBe(false);
    expect(v.item?.id).toBe("pkg.Queue");
    expect(v.members.map((m) => m.name)).toEqual([
      "__init__",
      "put",
      "size",
      "_lock",
      "describe",
    ]);
    expect(v.members[1]).toMatchObject({
      id: "pkg.Queue.put",
      kind: "method",
      slug: ["Queue", "put"],
      deprecated: false,
    });
  });

  it("lists ancestors from the root to the parent", () => {
    const v = view(["workers", "run"]);
    expect(v.ancestors.map((a) => a.id)).toEqual(["pkg", "pkg.workers"]);
    expect(v.ancestors[0]?.slug).toEqual([]);
  });

  it("returns the siblings including the item", () => {
    const v = view(["Queue"]);
    expect(v.siblings.map((s) => s.name)).toEqual([
      "workers",
      "Base",
      "Queue",
      "Retry",
      "deprecated_fn",
    ]);
  });

  it("inverts bases into derived and aliasOf into aliases", () => {
    expect(view(["Base"]).derived.map((d) => d.id)).toEqual(["pkg.Queue"]);
    expect(view(["workers", "Retry"]).aliases.map((a) => a.id)).toEqual([
      "pkg.Retry",
    ]);
  });

  it("lists an item once among the derived when it names a base twice", () => {
    const file = makeFile("rust", "lib", [
      { id: "lib", kind: "module" },
      { id: "lib.Transform", kind: "trait" },
      {
        id: "lib.Scale",
        kind: "struct",
        bases: [
          {
            text: "Transform<Point>",
            id: "lib.Transform",
            relation: "implements",
          },
          {
            text: "Transform<Scalar>",
            id: "lib.Transform",
            relation: "implements",
          },
        ],
      },
    ]);
    const v = buildApiView(indexApiFile(file), ["Transform"]);
    expect(v.derived.map((d) => d.id)).toEqual(["lib.Scale"]);
  });

  it("keeps the payload small: no root and no index on an item page", () => {
    const v = view(["Queue"]);
    expect(v.root).toBeNull();
    expect(v.index).toEqual([]);
  });

  it("marks deprecated items in summaries", () => {
    const v = view([]);
    expect(v.members.find((m) => m.name === "deprecated_fn")?.deprecated).toBe(
      true,
    );
  });

  it("never carries the item list of the file", () => {
    const json = JSON.stringify(view(["Queue"]));
    expect(json).not.toContain("pkg.workers.run");
    expect(JSON.stringify(view(["Queue"]).file)).not.toContain('"items"');
  });
});

describe("buildApiView on the index", () => {
  it("returns the root, its direct children, and every deeper module", () => {
    const v = view([]);
    expect(v.item).toBeNull();
    expect(v.notFound).toBe(false);
    expect(v.root?.id).toBe("pkg");
    expect(v.members.map((m) => m.name)).toEqual([
      "workers",
      "Base",
      "Queue",
      "Retry",
      "deprecated_fn",
    ]);
    expect(v.index.map((i) => i.id)).toEqual([
      "pkg.workers",
      "pkg.Base",
      "pkg.Queue",
      "pkg.Retry",
      "pkg.deprecated_fn",
    ]);
    expect(v.ancestors).toEqual([]);
    expect(v.siblings).toEqual([]);
  });

  it("appends modules nested deeper than the root's children", () => {
    const file = makeFile("python", "pkg", [
      { id: "pkg", kind: "module" },
      { id: "pkg.a", kind: "module" },
      { id: "pkg.a.b", kind: "module" },
      { id: "pkg.a.b.f", kind: "function" },
      { id: "pkg.a.ns", kind: "namespace" },
    ]);
    const v = buildApiView(indexApiFile(file), []);
    expect(v.index.map((i) => i.id)).toEqual(["pkg.a", "pkg.a.b", "pkg.a.ns"]);
  });
});

describe("buildApiView slug handling", () => {
  it("treats a trailing slash like the canonical path", () => {
    expect(view(["Queue", ""]).item?.id).toBe("pkg.Queue");
    expect(view([""]).item).toBeNull();
    expect(view([""]).notFound).toBe(false);
  });

  it("resolves the dotted form", () => {
    expect(view(["Queue.put"]).item?.id).toBe("pkg.Queue.put");
  });

  it("upper-cases percent escapes before the lookup", () => {
    const file = makeFile("typescript", "lib", [
      { id: "lib", kind: "module" },
      { id: "lib.%5BSymbol%2Eiterator%5D", kind: "method" },
    ]);
    const v = buildApiView(indexApiFile(file), ["%5bSymbol%2eiterator%5d"]);
    expect(v.item?.name).toBe("[Symbol.iterator]");
  });

  it("finds ids with non-ASCII letters from an encoded request path", () => {
    const file = makeFile("python", "lib", [
      { id: "lib", kind: "module" },
      { id: "lib.é", kind: "function" },
      { id: "lib.a%20b", kind: "function" },
    ]);
    const index = indexApiFile(file);
    expect(buildApiView(index, ["%C3%A9"]).item?.name).toBe("é");
    expect(buildApiView(index, ["a%20b"]).item?.name).toBe("a b");
  });

  it("finds an id whose request path keeps some escapes decoded", () => {
    const file = makeFile("typescript", "lib", [
      { id: "lib", kind: "module" },
      { id: "lib.C", kind: "interface" },
      { id: "lib.C.%5Bkey%3A%20string%5D", kind: "field" },
      { id: "lib.from~2", kind: "function" },
    ]);
    const index = indexApiFile(file);
    // The router of a server render turns "%3A" into ":".
    expect(buildApiView(index, ["C", "%5Bkey:%20string%5D"]).item?.name).toBe(
      "[key: string]",
    );
    expect(buildApiView(index, ["C", "[key:%20string]"]).item?.name).toBe(
      "[key: string]",
    );
    expect(buildApiView(index, ["from~2"]).item?.id).toBe("lib.from~2");
  });

  it("reports an unknown slug as not found", () => {
    const v = view(["Nope"]);
    expect(v.notFound).toBe(true);
    expect(v.item).toBeNull();
    expect(v.members).toEqual([]);
    expect(v.file.name).toBe("pkg");
  });

  it("finds disambiguated ids", () => {
    const file = makeFile("rust", "c", [
      { id: "c", kind: "module" },
      { id: "c.point", kind: "function" },
      { id: "c.point~macro", kind: "macro" },
    ]);
    const index = indexApiFile(file);
    expect(buildApiView(index, ["point~macro"]).item?.kind).toBe("macro");
    expect(buildApiView(index, ["point"]).item?.kind).toBe("function");
  });
});

describe("buildApiView on OpenAPI files", () => {
  const index = indexApiFile(openApiLikeFile());

  it("renders the index", () => {
    const v = buildApiView(index, []);
    expect(v.root?.description).toContain("small");
    expect(v.file.title).toBe("Widgets API");
    expect(v.file.spec).toBe("widgets.openapi.yaml");
  });

  it("reports an unknown sub-route as not found", () => {
    expect(buildApiView(index, ["nonexistent"]).notFound).toBe(true);
    expect(buildApiView(index, ["widgets", "listWidgets"]).notFound).toBe(true);
    expect(buildApiView(index, ["Widgets", "listWidgets"]).notFound).toBe(
      false,
    );
  });
});

describe("member summaries", () => {
  const file = makeFile("rust", "demo", [
    { id: "demo", kind: "module", subkind: "crate" },
    {
      id: "demo.Point",
      kind: "struct",
      refs: [{ text: "Point", id: "demo.Point" }],
    },
    {
      id: "demo.Point.add",
      kind: "method",
      signature: "pub fn add(self, other: Point) -> Point",
      modifiers: ["default"],
      features: ["serde"],
      refs: [
        { text: "Point", id: "demo.Point" },
        { text: "Unused", id: "demo.Unused" },
        { text: "other", url: "https://example.org/other" },
        { text: "unresolved" },
      ],
    },
    { id: "demo.Point.zero", kind: "method", signature: "pub fn zero() -> u8" },
  ]);
  const v = buildApiView(indexApiFile(file), ["Point"]);

  it("carry the references their signature uses, resolved ones only", () => {
    expect(v.members[0]?.refs).toEqual([
      { text: "Point", id: "demo.Point" },
      { text: "other", url: "https://example.org/other" },
    ]);
  });

  it("leave the key out when there is nothing to link", () => {
    expect("refs" in v.members[1]!).toBe(false);
  });

  it("carry feature gates and modifiers only when present", () => {
    expect(v.members[0]).toMatchObject({
      features: ["serde"],
      modifiers: ["default"],
    });
    expect("features" in v.members[1]!).toBe(false);
  });

  it("do not put references on the other lists", () => {
    expect(v.siblings.every((s) => !("refs" in s))).toBe(true);
    expect(v.ancestors.every((a) => !("refs" in a))).toBe(true);
  });
});

describe("OpenAPI tags and webhooks", () => {
  const v = (slug: string[]) =>
    buildApiView(indexApiFile(openApiLikeFile()), slug);

  it("lists an operation under every tag in its http tags, after the tag's own", () => {
    const admin = v(["Admin%20Tools"]);
    expect(admin.members.map((m) => m.name)).toEqual([
      "getHealth",
      "createWidget",
    ]);
    expect(admin.members.map((m) => m.order)).toEqual([0, 1]);
    // The operation keeps its one page, under its first tag.
    expect(admin.members[1]?.slug).toEqual(["Widgets", "createWidget"]);
    expect(v(["Widgets"]).members.map((m) => m.name)).toEqual([
      "listWidgets",
      "createWidget",
    ]);
  });

  it("flags webhooks, and only operations of the webhooks module", () => {
    const file = makeFile("openapi", "g", [
      { id: "g", kind: "module", subkind: "api" },
      {
        id: "g.webhooks",
        kind: "module",
        subkind: "webhooks",
        synthesized: true,
      },
      {
        id: "g.webhooks.restocked",
        kind: "operation",
        subkind: "post",
        http: { method: "POST", route: "/restocked" },
      },
    ]);
    const index = indexApiFile(file);
    const hooks = buildApiView(index, ["webhooks"]);
    expect(hooks.members[0]?.webhook).toBe(true);
    expect(buildApiView(index, []).members[0]?.webhook).toBeUndefined();
    const page = buildApiView(index, ["webhooks", "restocked"]);
    expect(page.ancestors.at(-1)?.subkind).toBe("webhooks");
    expect(page.siblings[0]?.webhook).toBe(true);
  });
});

describe("file metadata", () => {
  it("is the file without its items, with version and generator", () => {
    const file = pythonLikeFile();
    file.version = "0.2.0";
    const meta = fileMeta(file);
    expect("items" in meta).toBe(false);
    expect(meta.version).toBe("0.2.0");
    expect(meta.generator.name).toBe("docyard-python");
    expect(buildApiView(indexApiFile(file), []).file).toEqual(meta);
  });
});

describe("the Go sample files", () => {
  for (const name of ["python", "rust", "typescript", "openapi"]) {
    const file = goSample(name);
    it.skipIf(!file)(`${name}: every item resolves from its own slug`, () => {
      const index = indexApiFile(file!);
      for (const item of file!.items) {
        const slug = item.id.split(".").slice(1);
        const v = buildApiView(index, slug);
        expect(v.notFound, item.id).toBe(false);
        expect(v.item?.id ?? v.root?.id).toBe(item.id);
      }
    });
  }
});

// Links to the items below a member without a page lead to the member's card,
// each at an anchor of its own (see apiSlugLinkHref), which the card carries.
describe("the card of a member without a page", () => {
  const file = makeFile("typescript", "lib", [
    { id: "lib", kind: "module" },
    { id: "lib.Box", kind: "class" },
    { id: "lib.Box.%5BSymbol%2Eiterator%5D", kind: "method" },
    { id: "lib.Box.a%2Eb", kind: "class" },
    { id: "lib.Box.a%2Eb.c", kind: "method" },
    { id: "lib.Box.a%2Eb.c.d", kind: "field" },
    { id: "lib.Box.size", kind: "field" },
  ]);
  const members = buildApiView(indexApiFile(file), ["Box"]).members;
  const card = (name: string) => members.find((m) => m.name === name)!;

  it("carries the anchors of the items below the member", () => {
    expect(card("a.b").anchors).toEqual(["m-a_2Eb/c", "m-a_2Eb/c/d"]);
    expect(card("[Symbol.iterator]").anchors).toBeUndefined();
    expect(card("size").anchors).toBeUndefined();
  });
});
