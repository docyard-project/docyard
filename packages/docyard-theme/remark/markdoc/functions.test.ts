// packages/docyard-theme/remark/markdoc/functions.test.ts
import { describe, it, expect } from "vitest";
import { DOCYARD_FUNCTIONS } from "./functions";

// Markdoc calls transform() with arguments keyed by positional index
// ("0", "1", ...), regardless of the names declared in `parameters` —
// verified against the real @markdoc/markdoc engine (see integration.test.ts
// for an end-to-end check through the real parser).
function call(name: keyof typeof DOCYARD_FUNCTIONS, ...values: unknown[]) {
  const params: Record<string, unknown> = {};
  values.forEach((v, i) => {
    params[String(i)] = v;
  });
  return DOCYARD_FUNCTIONS[name]!.transform(params, {});
}

describe("DOCYARD_FUNCTIONS", () => {
  it("upper", () => {
    expect(call("upper", "hello")).toBe("HELLO");
  });
  it("lower", () => {
    expect(call("lower", "HELLO")).toBe("hello");
  });
  it("trim", () => {
    expect(call("trim", "  hi  ")).toBe("hi");
  });
  it("contains — array", () => {
    expect(call("contains", ["a", "b"], "b")).toBe(true);
    expect(call("contains", ["a", "b"], "c")).toBe(false);
  });
  it("contains — string", () => {
    expect(call("contains", "hello world", "world")).toBe(true);
    expect(call("contains", "hello world", "xyz")).toBe(false);
  });
  it("equals", () => {
    expect(call("equals", 1, 1)).toBe(true);
    expect(call("equals", 1, "1")).toBe(false);
  });
  it("default — returns value when defined", () => {
    expect(call("default", "set", "fallback")).toBe("set");
  });
  it("default — returns fallback when undefined", () => {
    expect(call("default", undefined, "fallback")).toBe("fallback");
  });
  it("and", () => {
    expect(call("and", true, true)).toBe(true);
    expect(call("and", true, false)).toBe(false);
  });
  it("or", () => {
    expect(call("or", false, true)).toBe(true);
    expect(call("or", false, false)).toBe(false);
  });
  it("not", () => {
    expect(call("not", true)).toBe(false);
    expect(call("not", false)).toBe(true);
  });
  it("concat", () => {
    expect(call("concat", "foo", "bar")).toBe("foobar");
  });
  it("plus", () => {
    expect(call("plus", 2, 3)).toBe(5);
  });
  it("minus", () => {
    expect(call("minus", 5, 3)).toBe(2);
  });
  it("multiply", () => {
    expect(call("multiply", 4, 3)).toBe(12);
  });
  it("divide", () => {
    expect(call("divide", 10, 4)).toBe(2.5);
  });
  it("mod", () => {
    expect(call("mod", 10, 3)).toBe(1);
  });
  it("length — string", () => {
    expect(call("length", "hello")).toBe(5);
  });
  it("length — array", () => {
    expect(call("length", [1, 2, 3])).toBe(3);
  });
  it("length — other returns 0", () => {
    expect(call("length", 42)).toBe(0);
  });
});
