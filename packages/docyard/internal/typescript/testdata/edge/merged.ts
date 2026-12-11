/** Modes, as a value. */
export const Mode = { Fast: "fast", Slow: "slow" } as const;
/** Modes, as a type. */
export type Mode = (typeof Mode)[keyof typeof Mode];

/** Convert a number to a string. */
export function convert(value: number): string;
/** A function with a namespace of its own. */
export function convert(value: string): number;
export function convert(value: number | string): string | number {
  return value;
}
/** Settings of {@link convert}. */
export namespace convert {
  /** Default precision. */
  export let precision = 2;
}

/**
 * A counter.
 *
 * @sealed
 */
export class Counter {
  /** Current count. */
  static count = 0;
  /** Bump the counter. */
  @bump increment(): void {}
}
declare function bump(target: unknown, key: string, descriptor?: unknown): void;

/** A callback type taking a typed error. */
export type Callback<E extends Error = Error> = (
  error: E | null,
  value?: string,
) => void;

/** A constructor type. */
export type Ctor<T> = new (...args: any[]) => T;

/** A matrix type with a template literal key. */
export type Matrix<Rows extends number, Cols extends number> = {
  [K in `${Rows}x${Cols}`]: number[][];
};

/**
 * Not for public use.
 *
 * @internal
 */
export function hiddenHelper(): void {}

const pair = { first: 1, second: "two" };
/** Exported by destructuring. */
export const { first, second } = pair;
