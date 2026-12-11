/**
 * Adjustments a visitor makes on the Theme page, on top of the selected
 * preset: color hues, the Nuxt UI theme variables, fonts, the header menu's
 * alignment, and the layout options. They are kept in the browser and apply
 * to every page until reset.
 */
import type { DesignLayout } from "../../../packages/docyard-theme/modules/runtime/utils/design-layout";
import { UI_TOKENS } from "../../../packages/docyard-theme/modules/runtime/utils/design-ui";
import type { DesignSpec, UiTokenValue } from "./designPresets";

export const ACCENT_SLOTS = [
  "primary",
  "secondary",
  "tertiary",
  "quaternary",
] as const;
export const STATUS_SLOTS = ["info", "success", "warning", "error"] as const;
export type HueSlot =
  | (typeof ACCENT_SLOTS)[number]
  | (typeof STATUS_SLOTS)[number];

export type UiName = keyof typeof UI_TOKENS;
export const UI_COLOR_NAMES = (Object.keys(UI_TOKENS) as UiName[]).filter(
  (name) => UI_TOKENS[name] === "color",
);
export const UI_SIZE_NAMES = (Object.keys(UI_TOKENS) as UiName[]).filter(
  (name) => UI_TOKENS[name] === "size",
);

export type FontRole = "display" | "body" | "mono";
export const NAV_ALIGNMENTS = ["flex-start", "center", "flex-end"] as const;

export interface ThemeAdjustments {
  hues: Partial<Record<HueSlot, number>>;
  chroma?: number;
  // A size, or a color for one or both color modes.
  ui: Partial<Record<UiName, string | { light?: string; dark?: string }>>;
  fonts: Partial<Record<FontRole, string>>;
  // Stylesheets of the chosen fonts.
  fontLinks: string[];
  navAlign?: (typeof NAV_ALIGNMENTS)[number];
  layout: DesignLayout;
}

export const STORAGE_KEY = "docyard-demo-theme-adjustments";

export function emptyAdjustments(): ThemeAdjustments {
  return { hues: {}, ui: {}, fonts: {}, fontLinks: [], layout: {} };
}

export function hasAdjustments(adjust: ThemeAdjustments): boolean {
  return (
    Object.keys(adjust.hues).length > 0 ||
    adjust.chroma !== undefined ||
    Object.keys(adjust.ui).length > 0 ||
    Object.keys(adjust.fonts).length > 0 ||
    adjust.navAlign !== undefined ||
    JSON.stringify(adjust.layout) !== "{}"
  );
}

/** One mode's value of a preset's ui token. */
export function uiTokenMode(
  value: UiTokenValue | undefined,
  mode: "light" | "dark",
): string {
  if (value === undefined) return "";
  return typeof value === "string" ? value : value[mode];
}

/** The adjusted ui tokens, each merged over the preset's own value. */
export function adjustedUi(
  adjust: ThemeAdjustments,
  spec: DesignSpec,
): Record<string, UiTokenValue> {
  const out: Record<string, UiTokenValue> = {};
  for (const [name, value] of Object.entries(adjust.ui)) {
    if (value === undefined) continue;
    if (typeof value === "string") {
      out[name] = value;
      continue;
    }
    const preset = spec.ui?.[name];
    out[name] = {
      light: value.light ?? uiTokenMode(preset, "light"),
      dark: value.dark ?? uiTokenMode(preset, "dark"),
    };
  }
  return out;
}

/** The custom properties the adjustments put on the root element. */
export function adjustmentVars(
  adjust: ThemeAdjustments,
  spec: DesignSpec,
): Record<string, string> {
  const vars: Record<string, string> = {};
  for (const [slot, hue] of Object.entries(adjust.hues))
    if (hue !== undefined) vars[`--color-${slot}-hue`] = String(hue);
  if (adjust.chroma !== undefined)
    vars["--chroma-scale"] = String(adjust.chroma);
  for (const [name, value] of Object.entries(adjustedUi(adjust, spec)))
    vars[`--ui-${name}`] =
      typeof value === "string"
        ? value
        : `light-dark(${value.light}, ${value.dark})`;
  if (adjust.fonts.display) vars["--font-display"] = adjust.fonts.display;
  if (adjust.fonts.body) vars["--font-sans"] = adjust.fonts.body;
  if (adjust.fonts.mono) vars["--font-mono"] = adjust.fonts.mono;
  if (adjust.navAlign) vars["--dy-header-nav-align"] = adjust.navAlign;
  return vars;
}

const quote = (text: string) => JSON.stringify(text);

function yamlLines(value: unknown, indent: string): string[] {
  const lines: string[] = [];
  for (const [key, inner] of Object.entries(value as object)) {
    if (inner === undefined) continue;
    if (typeof inner === "object" && inner !== null) {
      const nested = yamlLines(inner, `${indent}  `);
      if (nested.length) lines.push(`${indent}${key}:`, ...nested);
    } else {
      lines.push(
        `${indent}${key}: ${typeof inner === "string" ? quote(inner) : String(inner)}`,
      );
    }
  }
  return lines;
}

/**
 * The adjustments as a design file: a DESIGN.md that extends the preset and
 * restates only what was changed, and the extra.css beside it when the
 * header menu's alignment was changed.
 */
export function adjustmentDesign(
  adjust: ThemeAdjustments,
  presetName: string,
  spec: DesignSpec,
): { design: string; css: string } {
  const colors: Record<string, unknown> = {};
  const status: Record<string, unknown> = {};
  for (const [slot, hue] of Object.entries(adjust.hues)) {
    if (hue === undefined) continue;
    const target = (STATUS_SLOTS as readonly string[]).includes(slot)
      ? status
      : colors;
    target[slot] = { docyardHue: hue };
  }
  if (Object.keys(status).length) colors.status = status;
  if (adjust.chroma !== undefined) colors.chromaScale = adjust.chroma;

  const fonts: Record<string, string> = {};
  for (const role of ["display", "body", "mono"] as const)
    if (adjust.fonts[role]) fonts[role] = adjust.fonts[role];

  const tokens = {
    colors,
    typography: Object.keys(fonts).length
      ? { fonts, link: adjust.fontLinks[0] }
      : {},
    ui: adjustedUi(adjust, spec),
    layout: adjust.layout,
  };
  const design = [
    "---",
    `extends: ${presetName}`,
    ...yamlLines(tokens, ""),
    "---",
    "",
  ].join("\n");
  const css = adjust.navAlign
    ? `:root {\n  --dy-header-nav-align: ${adjust.navAlign};\n}\n`
    : "";
  return { design, css };
}

/** The adjustments shared by the plugin, the header, and the Theme page. */
export function useThemeAdjustments() {
  return useState<ThemeAdjustments>("docyard-demo-adjust", emptyAdjustments);
}

/** Reads what the visitor stored, or nothing when it cannot be read. */
export function loadAdjustments(): ThemeAdjustments | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    return { ...emptyAdjustments(), ...(JSON.parse(raw) as ThemeAdjustments) };
  } catch {
    return null;
  }
}

export function saveAdjustments(adjust: ThemeAdjustments) {
  try {
    if (hasAdjustments(adjust))
      localStorage.setItem(STORAGE_KEY, JSON.stringify(adjust));
    else localStorage.removeItem(STORAGE_KEY);
  } catch {
    // Storage can be unavailable (a private window); the adjustments then
    // last until the page is left.
  }
}
