/** The original class, also exported under another name. */
export class Original {
  /** A value. */
  value = 1;
}

/** Exported through a star re-export. */
export function starFn(): void {}

/**
 * Exported through a star re-export, declared before {@link starFn}'s sibling.
 *
 * @see https://example.com/spec for the format
 * @see {@link Original}
 * @throws Always.
 */
export const starConst = 42;

/** @deprecated since 2.1.0, use {@link starFn} instead. */
export function oldFn(): void {}

/** @deprecated */
export function oldBare(): void {}
