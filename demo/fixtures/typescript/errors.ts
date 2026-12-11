/**
 * Base class of every error thrown by this library.
 *
 * Catch this type to handle all library failures in one place.
 */
export class WidgetError extends Error {
  /** A stable, machine-readable error code. */
  readonly code: string;

  /**
   * @param message - A human-readable description.
   * @param code - A stable code such as `"E_NOT_FOUND"`.
   */
  constructor(message: string, code = "E_WIDGET") {
    super(message);
    this.name = "WidgetError";
    this.code = code;
  }
}

/** Thrown when a widget id is not present in the registry. */
export class WidgetNotFoundError extends WidgetError {
  /** The id that was looked up. */
  readonly id: string;

  /**
   * @param id - The id that was not found.
   */
  constructor(id: string) {
    super(`No widget with id "${id}"`, "E_NOT_FOUND");
    this.name = "WidgetNotFoundError";
    this.id = id;
  }
}

/**
 * Thrown when widget data fails validation.
 *
 * @see {@link validateWidget}
 */
export class ValidationError extends WidgetError {
  /** The names of the fields that failed validation. */
  readonly fields: readonly string[];

  /**
   * @param message - A human-readable description.
   * @param fields - The fields that failed validation.
   */
  constructor(message: string, fields: readonly string[] = []) {
    super(message, "E_VALIDATION");
    this.name = "ValidationError";
    this.fields = fields;
  }
}
