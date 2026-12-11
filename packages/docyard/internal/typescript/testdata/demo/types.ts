import type { Widget, WidgetKind } from "./widgets";

/**
 * Result of an operation that can fail without throwing.
 *
 * @typeParam T - The success value type.
 * @typeParam E - The error type; defaults to `Error`.
 *
 * @example
 * ```ts
 * function parse(text: string): Result<number> {
 *   const n = Number(text);
 *   return Number.isNaN(n)
 *     ? { ok: false, error: new Error("not a number") }
 *     : { ok: true, value: n };
 * }
 * ```
 */
export type Result<T, E = Error> =
  | { ok: true; value: T }
  | { ok: false; error: E };

/** Makes every property of `T` optional, recursively. */
export type DeepPartial<T> = {
  [K in keyof T]?: T[K] extends object ? DeepPartial<T[K]> : T[K];
};

/** Makes the listed keys of `T` required and leaves the others alone. */
export type RequireKeys<T, K extends keyof T> = T & { [P in K]-?: T[P] };

/**
 * Extracts the element type of an array, or `T` itself when it is not one.
 *
 * @remarks
 * This is a conditional type with `infer`; it distributes over unions.
 */
export type ElementOf<T> = T extends readonly (infer U)[] ? U : T;

/** A widget together with the audit fields every stored record carries. */
export type StoredWidget = Widget & Timestamps & { readonly revision: number };

/** Creation and modification times, in milliseconds since the epoch. */
export interface Timestamps {
  /** When the record was created. */
  readonly createdAt: number;
  /** When the record was last modified. */
  updatedAt: number;
}

/** Predicate over values of type `T`. */
export type Predicate<T> = (value: T, index: number) => boolean;

/** Maps each widget kind to the widgets of that kind. */
export type WidgetsByKind = { [K in WidgetKind]?: Widget[] };

/** A string key mapped to an arbitrary JSON value. */
export interface JsonObject {
  /** Any JSON-compatible property. */
  [key: string]: JsonValue;
}

/** Any value that survives a round trip through `JSON.stringify`. */
export type JsonValue =
  | string
  | number
  | boolean
  | null
  | JsonValue[]
  | JsonObject;

/** Version string of the form `major.minor.patch`. */
export type SemVer = `${number}.${number}.${number}`;
