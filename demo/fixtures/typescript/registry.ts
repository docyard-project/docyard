import { WidgetRegistry } from "./widgets";

/**
 * Create a registry labeled for the current process.
 *
 * This is the module's default export, for callers that need exactly one
 * registry and no other symbols.
 *
 * @param label - A diagnostic label; defaults to `"default"`.
 * @returns A new, empty registry.
 */
export default function createRegistry(label = "default"): WidgetRegistry {
  return new WidgetRegistry(label);
}
