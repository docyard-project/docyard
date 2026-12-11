// Self-contained component fixtures. React/Vue runtime types are declared
// locally so the extractor test needs no node_modules. Bodies avoid JSX so
// the file type-checks as plain .ts.

declare namespace JSX {
  interface Element {}
}

type FC<P = Record<string, never>> = (props: P) => JSX.Element;

declare function defineComponent<T = unknown>(options: T): unknown;
declare function defineProps<T>(): T;
declare function h(...args: unknown[]): unknown;

/** Props for {@link Button}. */
interface ButtonProps {
  /** Text shown on the button. */
  label: string;
  /** Whether the button is disabled. */
  disabled?: boolean;
}

/**
 * A clickable button.
 *
 * Detected via the `FC<Props>` type annotation.
 */
export const Button: FC<ButtonProps> = (props) =>
  null as unknown as JSX.Element;

interface BadgeProps {
  /** Numeric value rendered in the badge. */
  count: number;
}

/**
 * A small count badge.
 *
 * Detected via the `JSX.Element` return annotation on a function declaration.
 */
export function Badge(props: BadgeProps): JSX.Element {
  return null as unknown as JSX.Element;
}

declare function jsx(): JSX.Element;

interface SpinnerProps {
  /** Diameter of the spinner in pixels. */
  size: number;
}

/**
 * A loading spinner with an inferred (unannotated) JSX return type.
 *
 * Exercises return-type detection via the type checker.
 */
export function Spinner(props: SpinnerProps) {
  return jsx();
}

interface CardProps {
  /** Heading text. */
  title: string;
  /** Whether the card starts collapsed. */
  collapsed?: boolean;
}

/**
 * A collapsible card, exported as the module default.
 *
 * Destructured props carry inline defaults.
 */
export default function Card({
  title,
  collapsed = false,
}: CardProps): JSX.Element {
  return null as unknown as JSX.Element;
}

interface AvatarProps {
  /** Image source URL. */
  src: string;
  /** Alt text for the image. */
  alt?: string;
}

/** A Vue avatar using `defineProps<T>()` inside `setup`. */
export const Avatar = defineComponent({
  setup() {
    const props = defineProps<AvatarProps>();
    return () => h("img", { src: props.src, alt: props.alt });
  },
});

/** A Vue tag using the Options-API `props: { … }` form. */
export const Tag = defineComponent({
  props: {
    /** The text shown in the tag. */
    label: { type: String, required: true },
    /** Background color. */
    color: { type: String, default: "gray" },
    count: Number,
    /** Extra CSS classes. */
    classes: {
      type: Array,
      default() {
        return [];
      },
    },
  },
});

interface ChipProps {
  /** Label text for the chip. */
  text: string;
}

/** A chip whose arrow is wrapped in an `as` assertion. */
export const Chip = ((props: ChipProps): JSX.Element => jsx()) as FC<ChipProps>;

interface AlertProps {
  message: string;
}

/**
 * An alert banner whose props are documented on the component, not the type.
 *
 * @param props.message - The text to display.
 */
export function Alert(props: AlertProps): JSX.Element {
  return jsx();
}
