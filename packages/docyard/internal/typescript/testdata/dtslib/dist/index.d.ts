/** Options for {@link greet}. */
export interface GreetOptions {
  /** Shout the greeting. */
  loud?: boolean;
}

/**
 * Greet someone.
 *
 * @param name - Who to greet.
 * @returns The greeting.
 */
export declare function greet(name: string, options?: GreetOptions): string;

/** A counter. */
export declare class Counter {
  /** The current count. */
  readonly value: number;
  /** Add one. */
  increment(): void;
}

/** The default greeting. */
export declare const DEFAULT: string;
