import { existsSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { collectProse } from "./apiProse";

describe("collectProse", () => {
  it("collects every Markdown field and example fence", () => {
    const item = {
      id: "p.f",
      summary: "Sum.",
      description: "More.",
      deprecated: { message: "Use `g`." },
      params: [{ name: "a", doc: "The a." }, { name: "b" }],
      returns: { type: "int", doc: "The sum." },
      raises: [{ type: "E", doc: "When bad." }],
      examples: [
        { title: "T", text: "Intro.", code: "f(1)", language: "python" },
      ],
      sections: [{ kind: "notes", markdown: "Thread safe." }],
      typeParams: [{ name: "T", doc: "Item type." }],
      overloads: [{ signature: "f()", doc: "No args." }],
      http: {
        responses: [
          {
            status: "200",
            description: "OK.",
            content: [
              {
                mediaType: "application/json",
                examples: [{ code: "{}", language: "json" }],
              },
            ],
          },
        ],
      },
    };
    expect(collectProse(item).sort()).toEqual(
      [
        "Sum.",
        "More.",
        "Use `g`.",
        "The a.",
        "The sum.",
        "When bad.",
        "Intro.",
        "```python\nf(1)\n```",
        "Thread safe.",
        "Item type.",
        "No args.",
        "OK.",
        "```json\n{}\n```",
      ].sort(),
    );
  });

  it("skips names that are not prose", () => {
    const item = {
      signature: "def f()",
      bases: [{ text: "Base", relation: "extends" }],
      refs: [{ text: "Job", id: "p.Job" }],
      see: [{ text: "Guide", url: "https://x" }],
      decorators: [{ name: "dataclass", text: "@dataclass" }],
      source: { file: "a.py", line: 1 },
    };
    expect(collectProse(item)).toEqual([]);
  });

  it("collects across several parts and drops empty text and duplicates", () => {
    expect(
      collectProse(
        { summary: "A." },
        [{ summary: "A." }, { summary: "" }, { summary: "B." }],
        null,
      ),
    ).toEqual(["A.", "B."]);
  });

  const dir = fileURLToPath(
    new URL("../../../docyard/internal/schema/testdata/", import.meta.url),
  );
  it.skipIf(!existsSync(dir))("finds prose in the schema test data", () => {
    for (const name of ["python", "rust", "typescript", "openapi"]) {
      const file = JSON.parse(readFileSync(`${dir}${name}.docs.json`, "utf8"));
      const prose = collectProse(file.items);
      expect(prose.length).toBeGreaterThan(5);
      expect(prose.every((p) => p.trim() !== "")).toBe(true);
    }
  });
});
