/**
 * The navigation mode a URL asks for with `?navigation=` ("sidebar", "tabs",
 * or "header"). Without it, or with an unknown value, the preset's own
 * choice applies.
 */
import {
  NAVIGATION_VALUES,
  type Navigation,
} from "../../../packages/docyard-theme/modules/runtime/utils/design-layout";

export const NAVIGATION_OPTIONS: {
  value: Navigation;
  label: string;
  icon: string;
  description: string;
}[] = [
  {
    value: "sidebar",
    label: "Sidebar",
    icon: "i-lucide-panel-left",
    description: "Only the left sidebar, with the whole site",
  },
  {
    value: "tabs",
    label: "Tabs",
    icon: "i-lucide-panels-top-left",
    description: "Sections as header tabs, one section in the sidebar",
  },
  {
    value: "header",
    label: "Header",
    icon: "i-lucide-menu",
    description: "Top-level sections in the header",
  },
];

export function navigationFromQuery(
  search: URLSearchParams,
): Navigation | null {
  const asked = search.get("navigation");
  return (NAVIGATION_VALUES as readonly string[]).includes(asked ?? "")
    ? (asked as Navigation)
    : null;
}
