import { describe, expect, it } from "vitest";
import {
  exampleFence,
  fenceCode,
  flagLabel,
  highlightLanguage,
} from "./apiExamples";

describe("fenceCode", () => {
  it("wraps code in a fence with its language", () => {
    expect(fenceCode("a = 1\n", "python")).toBe("```python\na = 1\n```");
  });

  it("uses a fence longer than any backtick run in the code", () => {
    const code = "x = '```'\n````\n";
    const out = fenceCode(code, "python");
    expect(out.startsWith("`````python\n")).toBe(true);
    expect(out.endsWith("\n`````")).toBe(true);
  });

  it("keeps a language from carrying fence options", () => {
    expect(fenceCode("x", 'python title="a"')).toBe("```text\nx\n```");
    expect(fenceCode("x", "py}\n```\n<script>")).toBe("```text\nx\n```");
    expect(fenceCode("x", "")).toBe("```text\nx\n```");
  });

  it("maps names the highlighter does not know", () => {
    expect(highlightLanguage("pycon")).toBe("python");
    expect(highlightLanguage("PyCon")).toBe("python");
    expect(highlightLanguage("rs")).toBe("rust");
    expect(highlightLanguage("rust")).toBe("rust");
    expect(highlightLanguage("json")).toBe("json");
  });

  it("normalizes line endings", () => {
    expect(fenceCode("a\r\nb\r\n\r\n", "text")).toBe("```text\na\nb\n```");
  });

  it("fences an example", () => {
    expect(exampleFence({ code: "1 + 1", language: "pycon" })).toBe(
      "```python\n1 + 1\n```",
    );
  });
});

describe("flagLabel", () => {
  it("names doctest flags", () => {
    expect(flagLabel("no-run")).toBe("not run");
    expect(flagLabel("should-panic")).toBe("should panic");
    expect(flagLabel("compile-fail")).toBe("fails to compile");
    expect(flagLabel("ignore")).toBe("ignored");
    expect(flagLabel("edition-2021")).toBe("edition 2021");
  });
});
