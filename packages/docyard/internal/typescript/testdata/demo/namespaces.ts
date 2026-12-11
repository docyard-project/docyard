import type { Widget } from "./widgets";

/**
 * Helpers for working with widget names.
 *
 * @remarks
 * Grouped in a namespace so they can be imported as one object.
 */
export namespace WidgetNames {
  /** The longest name a widget may have. */
  export const MAX_LENGTH = 64;

  /** Options for {@link WidgetNames.normalize}. */
  export interface NormalizeOptions {
    /** Replace spaces with this string; defaults to `"-"`. */
    separator?: string;
    /** Lower-case the result; defaults to `true`. */
    lowercase?: boolean;
  }

  /**
   * Turn a display name into an identifier.
   *
   * @param name - The display name.
   * @param options - Formatting options.
   * @returns The normalized name.
   *
   * @example
   * ```ts
   * WidgetNames.normalize("My Gauge"); // "my-gauge"
   * ```
   */
  export function normalize(
    name: string,
    options: NormalizeOptions = {},
  ): string {
    const { separator = "-", lowercase = true } = options;
    const out = name.trim().split(/\s+/).join(separator);
    return lowercase ? out.toLowerCase() : out;
  }

  /**
   * Whether a widget's name fits within {@link MAX_LENGTH}.
   *
   * @param widget - The widget to check.
   * @returns `true` when the name is short enough.
   */
  export function fits(widget: Widget): boolean {
    return widget.name.length <= MAX_LENGTH;
  }
}
