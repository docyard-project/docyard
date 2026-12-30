import { describe, it, expect } from "vitest";
import { splitFences, mapProse, aliasFenceLanguages } from "./fences";

describe("splitFences", () => {
  it("round-trips text without fences", () => {
    const md = "a\nb\nc";
    expect(
      splitFences(md)
        .map((s) => s.text)
        .join("\n"),
    ).toBe(md);
    expect(splitFences(md).every((s) => !s.code)).toBe(true);
  });

  it("marks a fenced block as code, including its fence lines", () => {
    const md = "before\n```markdown\n::: {.callout-note}\n:::\n```\nafter";
    const segs = splitFences(md);
    expect(segs.map((s) => s.code)).toEqual([false, true, false]);
    expect(segs[1]!.text).toContain("callout-note");
    expect(segs.map((s) => s.text).join("\n")).toBe(md);
  });

  it("supports tilde fences and longer backtick runs", () => {
    const md = "~~~\nx\n~~~\n\n````\ny\n````";
    const segs = splitFences(md);
    expect(segs.filter((s) => s.code)).toHaveLength(2);
    expect(segs.map((s) => s.text).join("\n")).toBe(md);
  });

  it("treats an unterminated fence as code to the end", () => {
    const md = "p\n```\nnever closed";
    const segs = splitFences(md);
    expect(segs[segs.length - 1]!.code).toBe(true);
  });
});

describe("mapProse", () => {
  it("transforms prose but not code", () => {
    const md = "X\n```\nX\n```\nX";
    expect(mapProse(md, (t) => t.replace(/X/g, "Y"))).toBe("Y\n```\nX\n```\nY");
  });
});

describe("aliasFenceLanguages", () => {
  it("rewrites cuda/cu fence languages to cpp", () => {
    expect(aliasFenceLanguages("```cuda\nk();\n```")).toBe("```cpp\nk();\n```");
    expect(aliasFenceLanguages("```cu\nk();\n```")).toBe("```cpp\nk();\n```");
  });

  it("rewrites c++ to cpp", () => {
    expect(aliasFenceLanguages("```c++\nf();\n```")).toBe("```cpp\nf();\n```");
  });

  it("is case-insensitive on the language token", () => {
    expect(aliasFenceLanguages("```CUDA\nx\n```")).toBe("```cpp\nx\n```");
  });

  it("preserves trailing info-string metadata", () => {
    expect(aliasFenceLanguages('```cuda title="kernel.cu"\nx\n```')).toBe(
      '```cpp title="kernel.cu"\nx\n```',
    );
  });

  it("leaves unaliased and language-less fences untouched", () => {
    const md = "```python\nx\n```\n\n```\ny\n```";
    expect(aliasFenceLanguages(md)).toBe(md);
  });

  it("never rewrites a `cuda` token inside fenced contents", () => {
    const md = "```text\ncuda\n```cuda\n```";
    // The inner line `cuda` is fence content, not an opening fence.
    expect(aliasFenceLanguages(md)).toBe(md);
  });

  it("supports tilde fences", () => {
    expect(aliasFenceLanguages("~~~cuda\nx\n~~~")).toBe("~~~cpp\nx\n~~~");
  });
});
