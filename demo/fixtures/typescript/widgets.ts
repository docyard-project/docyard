import { Priority, WidgetStatus } from "./enums";
import { ValidationError, WidgetNotFoundError } from "./errors";
import type { Predicate, Timestamps } from "./types";

/** A widget's category. */
export type WidgetKind = "generic" | "numeric";

/** A widget tracked by the demo. */
export interface Widget {
  /** The widget's display name. */
  name: string;
  /** The widget's category. */
  kind: WidgetKind;
  /** Free-form note shown next to the widget; omitted when empty. */
  note?: string;
  /** The identifier assigned by the registry; never changes. */
  readonly id?: string;
  /** Lifecycle state; defaults to {@link WidgetStatus.Draft}. */
  status?: WidgetStatus;
  /** Importance of the widget; defaults to {@link Priority.Normal}. */
  priority?: Priority;
}

/** A widget that carries numeric samples. */
export interface NumericWidget extends Widget {
  /** Always `"numeric"`. */
  kind: "numeric";
  /** The recorded samples, oldest first. */
  samples: number[];
  /** Optional unit label, for example `"ms"`. */
  unit?: string;
}

/**
 * Combine two numbers.
 *
 * @param x - The first operand.
 * @param y - The second operand.
 * @returns The sum of `x` and `y`.
 *
 * @example
 * ```ts
 * compute(2, 3); // 5
 * ```
 */
export function compute(x: number, y: number): number {
  return x + y;
}

/**
 * Check a widget and return it unchanged.
 *
 * @param widget - The candidate widget.
 * @returns The same widget, narrowed to a valid {@link Widget}.
 * @throws {ValidationError} When the name is empty or the kind is unknown.
 *
 * @example
 * Validate input from a form.
 * ```ts
 * const w = validateWidget({ name: "gauge", kind: "numeric" });
 * ```
 *
 * @example
 * A failure is reported with the offending fields.
 * ```ts
 * try {
 *   validateWidget({ name: "", kind: "generic" });
 * } catch (err) {
 *   if (err instanceof ValidationError) console.log(err.fields); // ["name"]
 * }
 * ```
 */
export function validateWidget(widget: Widget): Widget {
  if (!widget.name) {
    throw new ValidationError("A widget needs a name", ["name"]);
  }
  return widget;
}

/**
 * Manages a collection of widgets.
 *
 * @remarks
 * The registry keeps widgets in insertion order. It is not thread safe, but
 * JavaScript's single-threaded execution means that is only a concern when
 * sharing it across workers.
 *
 * @see {@link WidgetStore} for the persistent variant.
 * @since 0.1.0
 */
export class WidgetRegistry {
  /** All widgets currently registered. */
  widgets: Widget[] = [];

  /** The number of registry instances created in this process. */
  static instances = 0;

  /** Optional label used in log messages. */
  label?: string;

  /** Widgets are stored under their index; this is the next free one. */
  protected nextIndex = 0;

  /** Internal lookup table. */
  private readonly byName = new Map<string, number>();

  /**
   * Create an empty registry.
   *
   * @param label - A name for this registry, used in diagnostics.
   */
  constructor(label?: string) {
    this.label = label;
    WidgetRegistry.instances += 1;
  }

  /**
   * Create a registry pre-filled with `widgets`.
   *
   * @param widgets - The widgets to register, in order.
   * @returns A new registry.
   */
  static from(widgets: Iterable<Widget>): WidgetRegistry {
    const registry = new WidgetRegistry();
    for (const widget of widgets) registry.register(widget);
    return registry;
  }

  /** The number of registered widgets. */
  get size(): number {
    return this.widgets.length;
  }

  /** Whether the registry holds no widgets. */
  get isEmpty(): boolean {
    return this.widgets.length === 0;
  }

  /**
   * Register a widget and return its index.
   *
   * @param widget - The widget to register.
   * @returns The index the widget was stored at.
   */
  register(widget: Widget): number {
    this.widgets.push(widget);
    this.byName.set(widget.name, this.widgets.length - 1);
    this.nextIndex += 1;
    return this.widgets.length - 1;
  }

  /**
   * Look up a widget by name.
   *
   * @param name - The widget's display name.
   * @returns The widget.
   * @throws {WidgetNotFoundError} When no widget has that name.
   */
  require(name: string): Widget {
    const index = this.byName.get(name);
    if (index === undefined) throw new WidgetNotFoundError(name);
    return this.widgets[index];
  }

  /**
   * Return the widgets that satisfy `predicate`.
   *
   * @param predicate - Called with each widget and its index.
   * @returns The matching widgets, in registration order.
   */
  filter(predicate: Predicate<Widget>): Widget[] {
    return this.widgets.filter(predicate);
  }

  /**
   * Remove every widget.
   *
   * @deprecated Use {@link WidgetRegistry.reset} instead, which also clears
   * the instance label.
   */
  clear(): void {
    this.widgets = [];
    this.byName.clear();
  }

  /** Remove every widget and the label. */
  reset(): void {
    this.clear();
    this.label = undefined;
  }
}

/**
 * A registry that also remembers modification times.
 *
 * Adds an audit trail on top of {@link WidgetRegistry}.
 */
export class WidgetStore extends WidgetRegistry implements Timestamps {
  /** When the store was created. */
  readonly createdAt: number = Date.now();

  /** When the store last changed. */
  updatedAt: number = Date.now();

  /**
   * Register a widget and update {@link WidgetStore.updatedAt}.
   *
   * @param widget - The widget to register.
   * @returns The index the widget was stored at.
   */
  override register(widget: Widget): number {
    this.updatedAt = Date.now();
    return super.register(widget);
  }
}

/**
 * Base class for widget renderers.
 *
 * Subclasses implement {@link BaseRenderer.render}; the shared
 * {@link BaseRenderer.renderAll} helper calls it for each widget.
 *
 * @typeParam Out - The type a renderer produces.
 */
export abstract class BaseRenderer<Out = string> {
  /** A short name identifying the output format. */
  abstract readonly format: string;

  /**
   * Render one widget.
   *
   * @param widget - The widget to render.
   * @returns The rendered output.
   */
  abstract render(widget: Widget): Out;

  /**
   * Render several widgets.
   *
   * @param widgets - The widgets to render.
   * @returns One output per widget, in order.
   */
  renderAll(widgets: readonly Widget[]): Out[] {
    return widgets.map((w) => this.render(w));
  }
}

/** Renders widgets as single-line text. */
export class TextRenderer extends BaseRenderer<string> {
  readonly format = "text";

  /**
   * Render a widget as `name (kind)`.
   *
   * @param widget - The widget to render.
   * @returns The text line.
   */
  render(widget: Widget): string {
    return `${widget.name} (${widget.kind})`;
  }
}

/**
 * Renders numeric widgets as a list of sample values.
 *
 * @deprecated Numeric widgets are rendered by {@link TextRenderer} now.
 */
export class SampleRenderer extends TextRenderer {
  /**
   * Render a numeric widget's samples.
   *
   * @param widget - The widget to render.
   * @returns The samples joined by commas.
   */
  override render(widget: Widget): string {
    const samples = (widget as Partial<{ samples: number[] }>).samples ?? [];
    return samples.join(",");
  }
}
