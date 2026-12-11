import type { Widget } from "./widgets";

// React-style runtime types are declared locally so extraction needs no
// node_modules.

declare namespace JSX {
  interface Element {}
}

type FC<P = Record<string, never>> = (props: P) => JSX.Element;

/** Props for {@link WidgetCard}. */
export interface WidgetCardProps {
  /** The widget to render. */
  widget: Widget;
  /** Called when the card is clicked. */
  onSelect?: () => void;
  /** Show the widget's note under its name; defaults to `false`. */
  expanded?: boolean;
}

/**
 * Renders a single widget as a card.
 *
 * The card shows the widget's name and kind. Pass `onSelect` to make it
 * clickable, and `expanded` to include the widget's note.
 *
 * @example
 * ```tsx
 * <WidgetCard widget={{ name: "gauge", kind: "numeric" }} expanded />
 * ```
 */
export const WidgetCard: FC<WidgetCardProps> = (props) =>
  null as unknown as JSX.Element;

/** Props for {@link WidgetList}. */
export interface WidgetListProps {
  /** The widgets to list, in display order. */
  widgets: readonly Widget[];
  /** Text shown when `widgets` is empty. */
  emptyMessage?: string;
}

/**
 * Renders a vertical list of {@link WidgetCard} elements.
 *
 * @param props - The list's props.
 */
export function WidgetList({
  widgets,
  emptyMessage = "No widgets",
}: WidgetListProps): JSX.Element {
  return null as unknown as JSX.Element;
}
