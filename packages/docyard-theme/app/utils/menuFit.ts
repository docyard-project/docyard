/**
 * How many entries a header menu can show in `available` pixels, counting
 * the trailing "More" entry that holds the rest. Returns the entry count when
 * all of them fit, otherwise the number of slots: that many minus one entries
 * plus "More"; one slot is "More" alone, holding every entry.
 */
export function fitMenuSlots(
  widths: number[],
  available: number,
  { gap, moreWidth }: { gap: number; moreWidth: number },
): number {
  const n = widths.length;
  if (n <= 1) return n;
  const total = widths.reduce((sum, w) => sum + w, 0) + gap * (n - 1);
  if (total <= available) return n;
  for (let slots = n - 1; slots >= 1; slots--) {
    const shown = widths.slice(0, slots - 1).reduce((sum, w) => sum + w, 0);
    if (shown + moreWidth + gap * (slots - 1) <= available) return slots;
  }
  return 1;
}
