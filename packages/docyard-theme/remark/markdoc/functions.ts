// packages/docyard-theme/remark/markdoc/functions.ts
import type { MarkdocFunctionSchema } from "./types";

/**
 * Markdoc itself ships no function library — `parameters` schema keys are
 * for validation/documentation only; a function's `transform` actually
 * receives arguments keyed by positional index ("0", "1", ...), regardless
 * of the names declared here (verified against @markdoc/markdoc 0.5.7).
 */
function args(params: Record<string, unknown>): unknown[] {
  return Object.values(params);
}

/**
 * Docyard's built-in Markdoc functions, documented in the authoring guide as
 * the standard set usable in tag attributes, conditionals, and inline
 * expressions.
 */
export const DOCYARD_FUNCTIONS: Record<string, MarkdocFunctionSchema> = {
  upper: {
    parameters: { value: {} },
    transform: (params) => String(args(params)[0] ?? "").toUpperCase(),
  },
  lower: {
    parameters: { value: {} },
    transform: (params) => String(args(params)[0] ?? "").toLowerCase(),
  },
  trim: {
    parameters: { value: {} },
    transform: (params) => String(args(params)[0] ?? "").trim(),
  },
  contains: {
    parameters: { collection: {}, value: {} },
    transform: (params) => {
      const [collection, value] = args(params);
      if (Array.isArray(collection)) return collection.includes(value);
      if (typeof collection === "string") {
        return collection.includes(String(value));
      }
      return false;
    },
  },
  equals: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return a === b;
    },
  },
  default: {
    parameters: { value: {}, fallback: {} },
    transform: (params) => {
      const [value, fallback] = args(params);
      return value === undefined ? fallback : value;
    },
  },
  and: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Boolean(a) && Boolean(b);
    },
  },
  or: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Boolean(a) || Boolean(b);
    },
  },
  not: {
    parameters: { value: {} },
    transform: (params) => !args(params)[0],
  },
  concat: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return String(a ?? "") + String(b ?? "");
    },
  },
  plus: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Number(a) + Number(b);
    },
  },
  minus: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Number(a) - Number(b);
    },
  },
  multiply: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Number(a) * Number(b);
    },
  },
  divide: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Number(a) / Number(b);
    },
  },
  mod: {
    parameters: { a: {}, b: {} },
    transform: (params) => {
      const [a, b] = args(params);
      return Number(a) % Number(b);
    },
  },
  length: {
    parameters: { value: {} },
    transform: (params) => {
      const [value] = args(params);
      if (typeof value === "string" || Array.isArray(value)) {
        return value.length;
      }
      return 0;
    },
  },
};
