/**
 * Entries by date, newest first, with undated ones last; equal dates keep
 * their input order. Dates are ISO strings (`2026-01-02`, `2026`), compared
 * as text. The blog and papers pages, the RSS feed, and the Markdown
 * listings share this order.
 */
export function newestFirst<T>(
  items: readonly T[],
  dateOf: (item: T) => string | undefined,
): T[] {
  return [...items].sort((a, b) =>
    (dateOf(b) ?? "").localeCompare(dateOf(a) ?? ""),
  );
}
