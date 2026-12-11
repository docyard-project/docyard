import { existsSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import type { DocyardFile, DocyardLanguage } from "../types/docyard-api";
import {
  layoutSignature,
  SIGNATURE_WIDTH,
  tokenizeSignature,
} from "./apiSignature";

const flat = (s: string) => s.replace(/\s+/g, " ").trim();

function join(layout: NonNullable<ReturnType<typeof layoutSignature>>): string {
  return layout.head + layout.params.join(", ") + layout.tail;
}

describe("layoutSignature", () => {
  it("leaves a short signature on one line", () => {
    expect(layoutSignature("def f(a, b)", "python")).toBeNull();
  });

  it("breaks a long Python signature at its parameters", () => {
    const sig =
      "async def enqueue(self, name: str, payload: Payload | None = None, *, retries: int = 3) -> Job[T]";
    const layout = layoutSignature(sig, "python")!;
    expect(layout.head).toBe("async def enqueue(");
    expect(layout.params).toEqual([
      "self",
      "name: str",
      "payload: Payload | None = None",
      "*",
      "retries: int = 3",
    ]);
    expect(layout.tail).toBe(") -> Job[T]");
    expect(join(layout)).toBe(sig);
  });

  it("does not split inside generics, brackets, or strings", () => {
    const sig =
      'def f(a: dict[str, list[int]], b: Callable[[int, str], bool] = None, c: str = "x, y", d: tuple[int, ...] = ())';
    const layout = layoutSignature(sig, "python", 20)!;
    expect(layout.params).toEqual([
      "a: dict[str, list[int]]",
      "b: Callable[[int, str], bool] = None",
      'c: str = "x, y"',
      "d: tuple[int, ...] = ()",
    ]);
  });

  it("skips generics before the parameter list and arrows after it", () => {
    const sig =
      "pub fn sum<T: Scalar, U: Into<f64>>(values: &[T], init: U, mapper: impl Fn(T) -> U) -> Result<T, Error>";
    const layout = layoutSignature(sig, "rust", 40)!;
    expect(layout.head).toBe("pub fn sum<T: Scalar, U: Into<f64>>(");
    expect(layout.params).toEqual([
      "values: &[T]",
      "init: U",
      "mapper: impl Fn(T) -> U",
    ]);
    expect(layout.tail).toBe(") -> Result<T, Error>");
  });

  it("treats a Rust lifetime as no string", () => {
    const sig =
      "pub fn pick<'a>(first: &'a str, second: &'a str, third: &'a str) -> &'a str";
    const layout = layoutSignature(sig, "rust", 40)!;
    expect(layout.params).toEqual([
      "first: &'a str",
      "second: &'a str",
      "third: &'a str",
    ]);
  });

  it("handles TypeScript arrows in types", () => {
    const sig =
      "function create(kind: WidgetKind, options: (x: number) => void, extra?: Record<string, unknown>): Widget";
    const layout = layoutSignature(sig, "typescript", 40)!;
    expect(layout.params).toEqual([
      "kind: WidgetKind",
      "options: (x: number) => void",
      "extra?: Record<string, unknown>",
    ]);
    expect(layout.tail).toBe("): Widget");
  });

  it("leaves a single long parameter alone", () => {
    expect(
      layoutSignature("class A(" + "B".repeat(100) + ")", "python"),
    ).toBeNull();
  });

  it("returns null for signatures without a list", () => {
    expect(
      layoutSignature("GET /widgets/" + "x".repeat(100), "openapi"),
    ).toBeNull();
    expect(
      layoutSignature("type Result<A, B> = " + "x".repeat(100), "typescript"),
    ).toBeNull();
  });

  it("is independent of any viewport", () => {
    const sig =
      "def f(" +
      Array.from({ length: 12 }, (_, i) => `arg${i}: int`).join(", ") +
      ")";
    expect(layoutSignature(sig, "python")).toEqual(
      layoutSignature(sig, "python"),
    );
    expect(sig.length).toBeGreaterThan(SIGNATURE_WIDTH);
  });
});

describe("layoutSignature on the schema test data", () => {
  const dir = fileURLToPath(
    new URL("../../../docyard/internal/schema/testdata/", import.meta.url),
  );
  const languages: [string, DocyardLanguage][] = [
    ["python", "python"],
    ["rust", "rust"],
    ["typescript", "typescript"],
    ["openapi", "openapi"],
  ];
  it.skipIf(!existsSync(dir))("joins back to every signature", () => {
    let checked = 0;
    for (const [name, language] of languages) {
      const file = JSON.parse(
        readFileSync(`${dir}${name}.docs.json`, "utf8"),
      ) as DocyardFile;
      for (const item of file.items) {
        for (const sig of [
          item.signature,
          ...(item.overloads ?? []).map((o) => o.signature),
        ]) {
          if (!sig) continue;
          for (const width of [10, 30, SIGNATURE_WIDTH]) {
            const layout = layoutSignature(sig, language, width);
            if (layout) {
              expect(flat(join(layout))).toBe(flat(sig));
              expect(layout.params.length).toBeGreaterThan(1);
            }
            checked += 1;
          }
        }
      }
    }
    expect(checked).toBeGreaterThan(30);
  });
});

describe("tokenizeSignature", () => {
  const text = (tokens: ReturnType<typeof tokenizeSignature>) =>
    tokens.map((t) => t.text).join("");

  it("colors keywords and the declared name", () => {
    const tokens = tokenizeSignature(
      "async def enqueue(self, n: str)",
      "python",
      [],
    );
    expect(text(tokens)).toBe("async def enqueue(self, n: str)");
    const cls = (t: string) => tokens.find((x) => x.text.includes(t))?.cls;
    expect(cls("async")).toBe("kw");
    expect(cls("enqueue")).toBe("decl");
    expect(cls("(")).toBe("punct");
  });

  it("colors Rust keywords", () => {
    const tokens = tokenizeSignature(
      "pub unsafe fn read_raw(p: *const u8)",
      "rust",
      [],
    );
    expect(
      tokens.filter((t) => t.cls === "kw").map((t) => t.text.trim()),
    ).toEqual(["pub", "unsafe", "fn", "const"]);
    expect(tokens.find((t) => t.cls === "decl")?.text).toBe("read_raw");
  });

  it("links names that resolve and keeps the text whole", () => {
    const tokens = tokenizeSignature("-> Job[T]", "python", [
      { text: "Job", id: "pkg.Job" },
      { text: "List", url: "https://x" },
    ]);
    expect(text(tokens)).toBe("-> Job[T]");
    expect(tokens.filter((t) => t.id)).toEqual([
      { text: "Job", cls: "plain", id: "pkg.Job" },
    ]);
  });

  it("colors strings and numbers", () => {
    const tokens = tokenizeSignature(
      'x: int = 3, y: str = "a b"',
      "python",
      [],
    );
    expect(tokens.find((t) => t.cls === "num")?.text).toBe("3");
    expect(tokens.find((t) => t.cls === "str")?.text).toBe('"a b"');
  });

  it("colors an HTTP method", () => {
    const tokens = tokenizeSignature("GET /widgets", "openapi", []);
    expect(tokens[0]).toEqual({ text: "GET", cls: "kw" });
  });

  it("keeps generics as plain text tokens, never markup", () => {
    const tokens = tokenizeSignature(
      "fn f(v: Vec<Box<dyn Area>>) -> Option<T>",
      "rust",
      [],
    );
    expect(text(tokens)).toBe("fn f(v: Vec<Box<dyn Area>>) -> Option<T>");
  });
});
