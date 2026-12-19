/** Where a row that scrolls sideways has more to show, by physical side. */
export type ScrollFade = { left: boolean; right: boolean };

/**
 * The sides of a row that scrolls sideways with more content past them,
 * where the row fades out. A row that fits has none. In a right-to-left row
 * scrollLeft runs from 0 at the start (the right edge) down to the negative
 * of the scroll range. A side within a pixel of its end counts as reached,
 * since browsers report fractional positions.
 */
export function scrollFade({
  scrollLeft,
  scrollWidth,
  clientWidth,
  rtl = false,
}: {
  scrollLeft: number;
  scrollWidth: number;
  clientWidth: number;
  rtl?: boolean;
}): ScrollFade {
  const range = scrollWidth - clientWidth;
  if (range <= 1) return { left: false, right: false };
  const fromLeft = rtl ? range + scrollLeft : scrollLeft;
  return { left: fromLeft > 1, right: fromLeft < range - 1 };
}
