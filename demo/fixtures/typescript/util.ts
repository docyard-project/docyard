import { SortOrder } from "./enums";
import type { ElementOf, Result } from "./types";
import type { Widget } from "./widgets";

/**
 * Parse a widget kind from user input.
 *
 * @param input - A string such as `"numeric"`.
 * @returns The matching kind.
 */
export function parseKind(input: string): "generic" | "numeric";
/**
 * Parse a widget kind from a number, where `0` is generic and `1` numeric.
 *
 * @param input - The numeric code.
 * @returns The matching kind.
 * @throws {RangeError} When the code is neither `0` nor `1`.
 */
export function parseKind(input: number): "generic" | "numeric";
/**
 * Parse a widget kind, falling back to `"generic"` for `null` or `undefined`.
 *
 * @param input - A string, a number, or nothing.
 * @returns The matching kind, or `"generic"` when `input` is nullish.
 */
export function parseKind(
  input: string | number | null | undefined,
): "generic" | "numeric";
export function parseKind(
  input: string | number | null | undefined,
): "generic" | "numeric" {
  if (input == null) return "generic";
  if (typeof input === "number") {
    if (input !== 0 && input !== 1) throw new RangeError("bad kind code");
    return input === 0 ? "generic" : "numeric";
  }
  return input === "numeric" ? "numeric" : "generic";
}

/**
 * Return the first element of a list.
 *
 * @typeParam T - The element type.
 * @param items - The list to read.
 * @returns The first element, or `undefined` for an empty list.
 */
export function first<T>(items: readonly T[]): T | undefined {
  return items[0];
}

/**
 * Pick the named properties of an object.
 *
 * @typeParam T - The source object type.
 * @typeParam K - The keys to keep; must be keys of `T`.
 * @param source - The object to read from.
 * @param keys - The property names to copy.
 * @returns A new object with only those properties.
 *
 * @example
 * ```ts
 * pick({ name: "gauge", kind: "numeric" }, ["name"]);
 * // { name: "gauge" }
 * ```
 */
export function pick<T extends object, K extends keyof T>(
  source: T,
  keys: readonly K[],
): Pick<T, K> {
  const out = {} as Pick<T, K>;
  for (const key of keys) out[key] = source[key];
  return out;
}

/**
 * Group items by a derived key.
 *
 * @typeParam T - The item type.
 * @typeParam K - The key type; must be usable as an object key.
 * @param items - The items to group.
 * @param keyOf - Computes the group key for an item.
 * @returns A record from key to the items that share it.
 */
export function groupBy<T, K extends string | number = string>(
  items: Iterable<T>,
  keyOf: (item: T) => K,
): Record<K, T[]> {
  const out = {} as Record<K, T[]>;
  for (const item of items) {
    const key = keyOf(item);
    (out[key] ??= []).push(item);
  }
  return out;
}

/**
 * Sort widgets by name.
 *
 * @param widgets - The widgets to sort; the input is not modified.
 * @param order - The direction; defaults to ascending.
 * @returns A sorted copy.
 */
export function sortWidgets(
  widgets: readonly Widget[],
  order: SortOrder = SortOrder.Ascending,
): Widget[] {
  const sign = order === SortOrder.Ascending ? 1 : -1;
  return [...widgets].sort((a, b) => sign * a.name.localeCompare(b.name));
}

/**
 * Wrap a throwing function so that it returns a {@link Result} instead.
 *
 * @typeParam A - The argument tuple of `fn`.
 * @typeParam R - The return type of `fn`.
 * @param fn - The function to wrap.
 * @returns A function that never throws.
 */
export function attempt<A extends unknown[], R>(
  fn: (...args: A) => R,
): (...args: A) => Result<R> {
  return (...args) => {
    try {
      return { ok: true, value: fn(...args) };
    } catch (error) {
      return { ok: false, error: error as Error };
    }
  };
}

/**
 * Flatten one level of nesting.
 *
 * @typeParam T - A list type; the result is a list of {@link ElementOf} `T`.
 * @param lists - The lists to concatenate.
 * @returns A single list.
 */
export function flatten<T extends readonly unknown[]>(
  lists: readonly T[],
): ElementOf<T>[] {
  return lists.flat() as ElementOf<T>[];
}

/**
 * The default page size for list helpers.
 *
 * @defaultValue `50`
 */
export const DEFAULT_PAGE_SIZE = 50;

/** Names of the supported renderers. */
export const RENDERER_NAMES = ["text", "html"] as const;

/**
 * Delay for the given time.
 *
 * @param ms - The delay in milliseconds.
 * @returns A promise that resolves after `ms`.
 *
 * @deprecated Use `await new Promise(...)` directly, or the platform's
 * `timers/promises` module. This helper will be removed in 1.0.
 */
export async function sleep(ms: number): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, ms));
}
