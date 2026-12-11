// Public entry point: every symbol the library exports is re-exported here.

export {
  compute,
  validateWidget,
  WidgetRegistry,
  WidgetStore,
  BaseRenderer,
  TextRenderer,
  SampleRenderer,
} from "./widgets";
export type { Widget, NumericWidget, WidgetKind } from "./widgets";

export { WidgetStatus, Priority, Permission, SortOrder } from "./enums";

export { WidgetError, WidgetNotFoundError, ValidationError } from "./errors";

export type {
  Result,
  DeepPartial,
  RequireKeys,
  ElementOf,
  StoredWidget,
  Timestamps,
  Predicate,
  WidgetsByKind,
  JsonObject,
  JsonValue,
  SemVer,
} from "./types";

export {
  parseKind,
  first,
  pick,
  groupBy,
  sortWidgets,
  attempt,
  flatten,
  sleep,
  DEFAULT_PAGE_SIZE,
  RENDERER_NAMES,
} from "./util";

export { WidgetNames } from "./namespaces";

export { WidgetCard, WidgetList } from "./components";
export type { WidgetCardProps, WidgetListProps } from "./components";

export { default } from "./registry";
