import { describe, expect, it } from "vitest";
import {
  kindLabel,
  pageDescription,
  pageTitle,
  qualifiedName,
  sourceRef,
  visibilityLabel,
} from "./apiLabels";

describe("kindLabel", () => {
  it.each([
    ["class", undefined, "Class"],
    ["class", "dataclass", "Dataclass"],
    ["class", "exception", "Exception"],
    ["module", "package", "Package"],
    ["module", "crate", "Crate"],
    ["module", "library", "Library"],
    ["module", "api", "API"],
    ["module", "tag", "Tag"],
    ["trait", "protocol", "Protocol"],
    ["typealias", "typevar", "Type variable"],
    ["typealias", undefined, "Type alias"],
    ["struct", undefined, "Struct"],
    ["enum", undefined, "Enum"],
    ["interface", undefined, "Interface"],
    ["operation", "get", "GET"],
    ["operation", "post", "POST"],
    ["schema", "object", "Schema"],
    ["component", undefined, "Component"],
    ["function", "async-generator", "Async generator"],
    ["class", "namedtuple", "Named tuple"],
    ["class", "typeddict", "Typed dict"],
    ["struct", "tuple", "Tuple struct"],
    ["struct", "unit", "Unit struct"],
    ["struct", "union", "Union"],
    ["trait", "auto", "Auto trait"],
    ["typealias", "newtype", "New type"],
    ["typealias", "associated", "Associated type"],
    ["method", "special", "Special method"],
    ["macro", "declarative", "Declarative macro"],
    ["macro", "derive", "Derive macro"],
    ["macro", "attribute", "Attribute macro"],
    ["macro", "function-like", "Function-like macro"],
    ["component", "react", "React component"],
    ["component", "vue", "Vue component"],
    ["module", "webhooks", "Webhooks"],
    ["schema", "one-of", "One of"],
    ["schema", "any-of", "Any of"],
    ["schema", "alias", "Schema alias"],
    ["schema", "any", "Any value"],
    ["enum", "string", "Enum of string"],
  ] as const)("%s/%s is %s", (kind, subkind, label) => {
    expect(kindLabel(kind, subkind)).toBe(label);
  });

  it("labels a webhook whatever its method", () => {
    expect(kindLabel("operation", "post", true)).toBe("Webhook");
  });

  it("gives every kind a label", () => {
    expect(kindLabel("variant")).toBe("Variant");
    expect(kindLabel("macro")).toBe("Macro");
  });
});

describe("titles", () => {
  const rust = { language: "rust" as const, name: "demo_rs" };
  const py = {
    language: "python" as const,
    name: "demo_py",
    title: "Demo (Python)",
  };

  it("uses the language's own separator", () => {
    expect(qualifiedName(rust, ["demo_rs", "ops", "sum"])).toBe(
      "demo_rs::ops::sum",
    );
    expect(qualifiedName(py, ["demo_py", "Job", "run"])).toBe(
      "demo_py.Job.run",
    );
  });

  it("titles the index by the file title, then its name", () => {
    expect(pageTitle(py, null)).toBe("Demo (Python)");
    expect(pageTitle(rust, null)).toBe("demo_rs");
  });

  it("titles an item by its qualified name", () => {
    expect(pageTitle(rust, { path: ["demo_rs", "ops", "sum"] })).toBe(
      "demo_rs::ops::sum",
    );
  });
});

describe("sourceRef", () => {
  it("links when the file configures a url", () => {
    expect(
      sourceRef({
        source: { file: "src/a.py", line: 3, url: "https://x/a.py#L3" },
      }),
    ).toEqual({
      label: "src/a.py:3",
      url: "https://x/a.py#L3",
    });
  });
  it("is plain text without a url", () => {
    expect(sourceRef({ source: { file: "src/a.py", line: 3 } })).toEqual({
      label: "src/a.py:3",
    });
  });
  it("is absent for aliases and items without a source", () => {
    expect(
      sourceRef({
        source: { file: "src/_private.py", line: 1 },
        aliasOf: "pkg.A",
      }),
    ).toBeNull();
    expect(sourceRef({})).toBeNull();
  });
});

describe("visibilityLabel", () => {
  it("marks only non-public items", () => {
    expect(visibilityLabel(undefined)).toBeNull();
    expect(visibilityLabel("public")).toBeNull();
    expect(visibilityLabel("protected")).toBe("protected");
  });
});

describe("pageDescription", () => {
  const file = { name: "widgets", title: "Widgets API" };
  it("uses the summary of the item as plain text", () => {
    expect(
      pageDescription({
        file,
        item: { summary: "Plan a run of `job`." },
        root: null,
      }),
    ).toBe("Plan a run of job.");
  });
  it("falls back to the first paragraph of the description", () => {
    expect(
      pageDescription({
        file,
        item: { description: "First *para*.\n\nSecond." },
        root: null,
      }),
    ).toBe("First para.");
  });
  it("uses the root's summary on the index", () => {
    expect(
      pageDescription({
        file,
        item: null,
        root: { summary: "Widgets & more." },
      }),
    ).toBe("Widgets & more.");
  });
  it("names the API when nothing describes it", () => {
    expect(pageDescription({ file, item: null, root: {} })).toBe(
      "API reference of Widgets API.",
    );
    expect(
      pageDescription({ file: { name: "w" }, item: null, root: null }),
    ).toBe("API reference of w.");
  });
});
