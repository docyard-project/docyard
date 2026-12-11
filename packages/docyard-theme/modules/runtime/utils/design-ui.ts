// The `ui:` block of a design file. No Node imports: a site can read these
// in the browser too.

/**
 * The Nuxt UI theme variables a design file can set under `ui:`, by the
 * variable's name without its `--ui-` prefix. A color takes one value or a
 * `{ light, dark }` pair; a size takes one value.
 */
export const UI_TOKENS = {
  primary: "color",
  secondary: "color",
  tertiary: "color",
  quaternary: "color",
  success: "color",
  info: "color",
  warning: "color",
  error: "color",
  "text-dimmed": "color",
  "text-muted": "color",
  "text-toned": "color",
  text: "color",
  "text-highlighted": "color",
  "text-inverted": "color",
  bg: "color",
  "bg-muted": "color",
  "bg-elevated": "color",
  "bg-accented": "color",
  "bg-inverted": "color",
  border: "color",
  "border-muted": "color",
  "border-accented": "color",
  "border-inverted": "color",
  radius: "size",
  container: "size",
  "header-height": "size",
} as const satisfies Record<string, "color" | "size">;

// A value is one CSS declaration value: nothing that could close the
// declaration or the rule it is written into.
const isCssValue = (val: unknown): val is string | number =>
  (typeof val === "string" && val.trim() !== "" && !/[;{}<>]/.test(val)) ||
  (typeof val === "number" && Number.isFinite(val));

export function validateUiTokens(ui: unknown) {
  if (ui === undefined || ui === null) return;
  if (typeof ui !== "object" || Array.isArray(ui)) {
    throw new Error(
      `[docyard:theme] Malformed token structure: "ui" must be an object`,
    );
  }
  for (const [name, val] of Object.entries(ui)) {
    if (val === undefined || val === null) continue;
    const kind = (UI_TOKENS as Record<string, string>)[name];
    if (!kind) {
      throw new Error(
        `[docyard:theme] Invalid token: ui.${name} is not a Nuxt UI theme variable (expected one of: ${Object.keys(UI_TOKENS).join(", ")})`,
      );
    }
    if (isCssValue(val)) continue;
    if (typeof val === "object" && !Array.isArray(val)) {
      if (kind !== "color") {
        throw new Error(
          `[docyard:theme] Invalid token: ui.${name} takes one value, not a light and dark pair`,
        );
      }
      const pair = val as Record<string, unknown>;
      const extra = Object.keys(pair).filter(
        (key) => key !== "light" && key !== "dark",
      );
      if (!isCssValue(pair.light) || !isCssValue(pair.dark) || extra.length) {
        throw new Error(
          `[docyard:theme] Invalid token: ui.${name} must be one CSS value or a pair with both "light" and "dark"`,
        );
      }
      continue;
    }
    throw new Error(
      `[docyard:theme] Invalid token: ui.${name} must be one CSS value${kind === "color" ? ' or a pair with both "light" and "dark"' : ""}`,
    );
  }
}

/**
 * The `--ui-*` custom properties for a `ui:` block. A light and dark pair
 * becomes one `light-dark()` value, which follows the color mode wherever
 * the variable is used.
 */
export function uiTokenVars(ui: unknown): Record<string, string> {
  const out: Record<string, string> = {};
  if (!ui || typeof ui !== "object" || Array.isArray(ui)) return out;
  for (const [name, val] of Object.entries(ui)) {
    if (val === undefined || val === null || !(name in UI_TOKENS)) continue;
    if (typeof val === "object") {
      const pair = val as { light: string; dark: string };
      out[`--ui-${name}`] = `light-dark(${pair.light}, ${pair.dark})`;
    } else {
      out[`--ui-${name}`] = String(val);
    }
  }
  return out;
}
