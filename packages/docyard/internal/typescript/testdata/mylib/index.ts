/**
 * Add two numbers.
 *
 * Works for integers and floats alike.
 *
 * @param a - The first operand.
 * @param b - The second operand.
 * @returns The sum of `a` and `b`.
 * @example
 * add(1, 2); // 3
 */
export function add(a: number, b: number): number {
  return a + b;
}

/** Greets people by name. */
export class Greeter {
  /** The greeting word used for every greeting. */
  readonly word: string;

  constructor(word = "Hello") {
    this.word = word;
  }

  /**
   * Produce a greeting.
   *
   * @param name - Who to greet.
   * @returns The greeting line.
   */
  greet(name: string): string {
    return `${this.word}, ${name}!`;
  }

  private secret(): void {}
}

/** Configuration for {@link add}. */
export interface Config {
  /** Enables verbose logging. */
  verbose: boolean;
}

/** A pair of numbers. */
export type Pair = [number, number];

/**
 * The library version string.
 *
 * @deprecated Use package metadata instead.
 */
export const VERSION: string = "1.2.3";

/**
 * Scale a value.
 *
 * @param {number} value - The input value.
 * @param [factor=2] - Optional scale factor.
 * @returns The scaled value.
 */
export function scale(value: number, factor = 2): number {
  return value * factor;
}

/**
 * Plumbing that should not appear in public docs.
 *
 * @internal
 */
export function hidden(): void {}
