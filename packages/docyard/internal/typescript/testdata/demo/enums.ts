/**
 * Lifecycle states of a widget.
 *
 * The string values are stable and safe to persist.
 */
export enum WidgetStatus {
  /** The widget exists but has not been published. */
  Draft = "draft",
  /** The widget is visible to consumers. */
  Active = "active",
  /**
   * The widget is hidden but kept for history.
   *
   * @deprecated Use {@link WidgetStatus.Retired} instead. Archived widgets
   * are migrated to `Retired` on the next registry save.
   */
  Archived = "archived",
  /** The widget was permanently withdrawn. */
  Retired = "retired",
}

/**
 * Relative importance of a widget.
 *
 * Values are ordered, so they can be compared with `<` and `>`.
 *
 * @since 0.2.0
 */
export enum Priority {
  /** Processed last. */
  Low = 0,
  /** The default priority. */
  Normal = 1,
  /** Processed before normal widgets. */
  High = 2,
  /** Processed immediately; use sparingly. */
  Critical = 10,
}

/**
 * Bit flags describing what a widget may do.
 *
 * Combine flags with `|` and test them with `&`.
 *
 * @example
 * ```ts
 * const perms = Permission.Read | Permission.Write;
 * const canWrite = (perms & Permission.Write) !== 0;
 * ```
 */
export const enum Permission {
  /** No access. */
  None = 0,
  /** The widget may be read. */
  Read = 1 << 0,
  /** The widget may be modified. */
  Write = 1 << 1,
  /** Read and write access. */
  ReadWrite = Read | Write,
}

/** Sort directions accepted by {@link sortWidgets}. */
export const enum SortOrder {
  /** Smallest first. */
  Ascending = "asc",
  /** Largest first. */
  Descending = "desc",
}
