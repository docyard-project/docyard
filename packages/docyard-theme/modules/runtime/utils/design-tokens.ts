// Framework-free DESIGN.md token handling for modules/design-md.ts: frontmatter
// parsing, preset (`extends`) resolution, validation, and the generated :root
// stylesheet. Kept out of the Nuxt module so the unit tests exercise this code
// directly instead of a copy.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { validateLayout } from "./design-layout";
import { UI_TOKENS, uiTokenVars, validateUiTokens } from "./design-ui";

export function parseFrontmatter(
  content: string,
  parse: (str: string) => unknown,
): Record<string, unknown> {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---/);
  if (!match) return {};
  try {
    const res = parse(match[1]!);
    if (!res || typeof res !== "object" || Array.isArray(res)) return {};
    return res as Record<string, unknown>;
  } catch (err) {
    throw new Error(`[docyard:theme] Malformed YAML frontmatter: ${err}`, {
      cause: err,
    });
  }
}

// Component-level styling (textures, callout/button treatments, etc.) lives
// in an extra.css next to a DESIGN.md -- how the built-in presets ship their
// look beyond color/font/radius tokens.
export function readSiblingExtraCss(designPath: string): string | null {
  const extraCssPath = siblingExtraCssPath(designPath);
  if (!existsSync(extraCssPath)) return null;
  return readFileSync(extraCssPath, "utf-8");
}

function siblingExtraCssPath(designPath: string): string {
  return join(dirname(designPath), "extra.css");
}

// The project's own stylesheets (`site.css`), which the command passes as a
// JSON list of absolute paths. They are returned in order, to load after the
// design's extra.css, with the files to watch. A listed file that is missing
// is an error naming it, never skipped.
export function readSiteCss(json: string | undefined): {
  css: string | null;
  files: string[];
} {
  if (!json) return { css: null, files: [] };
  let files: unknown;
  try {
    files = JSON.parse(json);
  } catch (err) {
    throw new Error(`[docyard:theme] DOCYARD_SITE_CSS is not JSON: ${err}`, {
      cause: err,
    });
  }
  if (!Array.isArray(files) || files.some((f) => typeof f !== "string")) {
    throw new Error(
      "[docyard:theme] DOCYARD_SITE_CSS must be a list of paths.",
    );
  }
  const parts = (files as string[]).map((file) => {
    if (!existsSync(file)) {
      throw new Error(`[docyard:theme] site.css: ${file} does not exist.`);
    }
    return readFileSync(file, "utf-8");
  });
  return {
    css: parts.length ? parts.join("\n") : null,
    files: files as string[],
  };
}

export type DesignFile = {
  tokens: Record<string, unknown>;
  extraCss: string | null;
  // The files the design is read from, the extra.css even when there is
  // none yet, so the development server can restart when one changes.
  files: string[];
};

// Reads a site's DESIGN.md and its sibling extra.css. Malformed frontmatter
// is an error naming the file, never a silent fallback to the defaults.
export function readDesignFile(
  path: string,
  parse: (str: string) => unknown,
): DesignFile {
  let tokens: Record<string, unknown>;
  try {
    tokens = parseFrontmatter(readFileSync(path, "utf-8"), parse);
  } catch (err) {
    throw new Error(`[docyard:theme] ${path}: ${err}`, { cause: err });
  }
  return {
    tokens,
    extraCss: readSiblingExtraCss(path),
    files: [path, siblingExtraCssPath(path)],
  };
}

// Preset names are the subdirectories of the designs directory that hold a
// DESIGN.md, so adding a preset needs no matching code change.
export function listPresets(designsDir: string): string[] {
  if (!existsSync(designsDir)) return [];
  return readdirSync(designsDir, { withFileTypes: true })
    .filter(
      (e) =>
        e.isDirectory() && existsSync(join(designsDir, e.name, "DESIGN.md")),
    )
    .map((e) => e.name)
    .sort();
}

export type ResolvedExtends = {
  // The site's own tokens with `extends` removed.
  tokens: Record<string, unknown>;
  // The preset's tokens, or {} when nothing is extended.
  parent: Record<string, unknown>;
  // The preset's extra.css, loaded before the site's own.
  parentExtraCss: string | null;
  // The files the presets are read from (see DesignFile.files).
  files: string[];
};

// Resolves a site design's `extends: <preset>` against designsDir. Only
// preset names are accepted (a path would not be a build input in the Nix
// sandbox). A preset may itself extend one base preset, which must extend
// nothing, so the longest chain is site, preset, base. The base's tokens
// sit under the preset's, and its extra.css loads before the preset's.
export function resolveExtends(
  tokens: Record<string, unknown>,
  designsDir: string,
  parse: (str: string) => unknown,
): ResolvedExtends {
  const { extends: name, ...own } = tokens;
  if (name === undefined || name === null) {
    return { tokens: own, parent: {}, parentExtraCss: null, files: [] };
  }
  const presets = listPresets(designsDir);
  const load = (preset: unknown, from?: string) => {
    if (typeof preset !== "string" || !presets.includes(preset)) {
      throw new Error(
        `[docyard:theme] "extends" must name a built-in preset (${
          presets.join(", ") || `none found in ${designsDir}`
        }); got: ${JSON.stringify(preset)}${
          from ? ` (in preset "${from}")` : ""
        }`,
      );
    }
    const path = join(designsDir, preset, "DESIGN.md");
    return {
      path,
      tokens: parseFrontmatter(readFileSync(path, "utf-8"), parse),
      css: readSiblingExtraCss(path),
      files: [path, siblingExtraCssPath(path)],
    };
  };
  const preset = load(name);
  const { extends: baseName, ...presetTokens } = preset.tokens;
  if (baseName === undefined || baseName === null) {
    return {
      tokens: own,
      parent: presetTokens,
      parentExtraCss: preset.css,
      files: preset.files,
    };
  }
  if (baseName === name) {
    throw new Error(
      `[docyard:theme] Preset "${name}" cannot extend itself (${preset.path}).`,
    );
  }
  const base = load(baseName, name as string);
  if ("extends" in base.tokens) {
    throw new Error(
      `[docyard:theme] Preset "${baseName}" is extended by preset "${name}" and declares "extends" itself; a base preset cannot extend another preset (${base.path}).`,
    );
  }
  const css = [base.css, preset.css].filter((c): c is string => c !== null);
  return {
    tokens: own,
    parent: mergeTokens(presetTokens, base.tokens),
    parentExtraCss: css.length ? css.join("\n") : null,
    files: [...preset.files, ...base.files],
  };
}

// Deep-merges plain token objects; values in `over` win, arrays and scalars
// are replaced whole.
function mergeTokens(
  over: Record<string, unknown>,
  under: Record<string, unknown>,
): Record<string, unknown> {
  const isObject = (v: unknown): v is Record<string, unknown> =>
    typeof v === "object" && v !== null && !Array.isArray(v);
  const out: Record<string, unknown> = { ...under };
  for (const [key, value] of Object.entries(over)) {
    if (value === undefined) continue;
    out[key] =
      isObject(value) && isObject(out[key])
        ? mergeTokens(value, out[key] as Record<string, unknown>)
        : value;
  }
  return out;
}

export { UI_TOKENS, uiTokenVars };

// Surface colors: `light` and `dark` are the page ground (--ui-bg) in each
// color mode; `slate` is the raised dark panel (dark-mode --ui-bg-muted).
const SURFACE_SLOTS = ["light", "dark", "slate"] as const;

export function validateTokens(tokens: Record<string, unknown>) {
  const checkHue = (name: string, val: unknown) => {
    if (val === undefined || val === null) return;
    if (typeof val === "boolean") {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a number, got boolean (${val})`,
      );
    }
    if (Array.isArray(val)) {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a number, got array`,
      );
    }
    if (typeof val === "object") {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a number, got object`,
      );
    }
    const num = Number(val);
    if (
      isNaN(num) ||
      num < 0 ||
      num > 360 ||
      (typeof val === "string" && val.trim() === "")
    ) {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a number between 0 and 360 (got: ${val})`,
      );
    }
  };

  const checkHex = (name: string, val: unknown) => {
    if (val === undefined || val === null) return;
    if (typeof val !== "string") {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a string (got: ${typeof val})`,
      );
    }
    const hexRegex =
      /^#[0-9a-fA-F]{3}$|^#[0-9a-fA-F]{4}$|^#[0-9a-fA-F]{6}$|^#[0-9a-fA-F]{8}$/;
    if (!hexRegex.test(val)) {
      throw new Error(
        `[docyard:theme] Invalid color token: ${name} must be a valid hex color string starting with # and having length 4, 5, 7, or 9 (got: ${val})`,
      );
    }
  };

  if (tokens.colors !== undefined && tokens.colors !== null) {
    if (typeof tokens.colors !== "object" || Array.isArray(tokens.colors)) {
      throw new Error(
        `[docyard:theme] Malformed token structure: "colors" must be an object`,
      );
    }
  }

  const colors = (tokens.colors || {}) as Record<string, unknown>;

  for (const slot of ["primary", "secondary", "tertiary", "quaternary"]) {
    const slotVal = colors[slot];
    if (slotVal !== undefined && slotVal !== null) {
      if (typeof slotVal !== "object" || Array.isArray(slotVal)) {
        throw new Error(
          `[docyard:theme] Malformed token structure: "colors.${slot}" must be an object, null, or undefined`,
        );
      }
      const slotObj = slotVal as Record<string, unknown>;
      if ("docyardHue" in slotObj) {
        checkHue(`colors.${slot}.docyardHue`, slotObj.docyardHue);
      }
      if ("hex" in slotObj) {
        checkHex(`colors.${slot}.hex`, slotObj.hex);
      }
    }
  }

  if (colors.status !== undefined && colors.status !== null) {
    if (typeof colors.status !== "object" || Array.isArray(colors.status)) {
      throw new Error(
        `[docyard:theme] Malformed token structure: "colors.status" must be an object`,
      );
    }
    const status = colors.status as Record<string, unknown>;
    for (const slot of ["info", "success", "warning", "error"]) {
      const slotVal = status[slot];
      if (slotVal !== undefined && slotVal !== null) {
        if (typeof slotVal !== "object" || Array.isArray(slotVal)) {
          throw new Error(
            `[docyard:theme] Malformed token structure: "colors.status.${slot}" must be an object, null, or undefined`,
          );
        }
        const slotObj = slotVal as Record<string, unknown>;
        if ("docyardHue" in slotObj) {
          checkHue(`colors.status.${slot}.docyardHue`, slotObj.docyardHue);
        }
      }
    }
  }

  if (colors.surface !== undefined && colors.surface !== null) {
    if (typeof colors.surface !== "object" || Array.isArray(colors.surface)) {
      throw new Error(
        `[docyard:theme] Malformed token structure: "colors.surface" must be an object`,
      );
    }
    const surface = colors.surface as Record<string, unknown>;
    for (const slot of SURFACE_SLOTS) {
      checkHex(`colors.surface.${slot}`, surface[slot]);
    }
  }

  const chromaScale = colors.chromaScale;
  if (chromaScale !== undefined && chromaScale !== null) {
    const num = Number(chromaScale);
    if (
      (typeof chromaScale !== "number" && typeof chromaScale !== "string") ||
      (typeof chromaScale === "string" && chromaScale.trim() === "") ||
      !Number.isFinite(num) ||
      num < 0
    ) {
      throw new Error(
        `[docyard:theme] Invalid color token: colors.chromaScale must be a non-negative number (got: ${String(
          chromaScale,
        )})`,
      );
    }
  }

  const oldRadius = (
    tokens.border as { radius?: { default?: unknown } } | undefined
  )?.radius?.default;
  if (oldRadius !== undefined) {
    throw new Error(
      `[docyard:theme] Invalid token: border.radius.default is not a token. Set the corner radius with ui.radius.`,
    );
  }
  validateUiTokens(tokens.ui);
  validateLayout(tokens.layout);
}

export function generateCss(tokens: Record<string, unknown>): string {
  const lines: string[] = [];
  lines.push("/* Auto-generated by docyard-theme design-md module */");
  lines.push(":root {");

  const colors = (tokens.colors || {}) as Record<
    string,
    Record<string, unknown>
  >;
  for (const slot of ["primary", "secondary", "tertiary", "quaternary"]) {
    const slotVal = colors[slot];
    if (slotVal && typeof slotVal === "object") {
      if (
        "docyardHue" in slotVal &&
        slotVal.docyardHue !== undefined &&
        slotVal.docyardHue !== null
      ) {
        lines.push(`  --color-${slot}-hue: ${slotVal.docyardHue};`);
      }
      if (
        "hex" in slotVal &&
        slotVal.hex !== undefined &&
        slotVal.hex !== null
      ) {
        lines.push(`  --color-${slot}-hex: ${slotVal.hex};`);
      }
    }
  }
  if (colors.status && typeof colors.status === "object") {
    const status = colors.status as Record<string, Record<string, unknown>>;
    for (const slot of ["info", "success", "warning", "error"]) {
      const slotVal = status[slot];
      if (
        slotVal &&
        typeof slotVal === "object" &&
        "docyardHue" in slotVal &&
        slotVal.docyardHue !== undefined &&
        slotVal.docyardHue !== null
      ) {
        lines.push(`  --color-${slot}-hue: ${slotVal.docyardHue};`);
      }
    }
  }
  // main.css reads these through var() fallbacks on --ui-bg (light),
  // --ui-bg (dark) and --ui-bg-muted (dark), so an unset slot keeps the
  // theme's neutral surface and no selector here has to out-rank .dark.
  if (colors.surface && typeof colors.surface === "object") {
    const surface = colors.surface as Record<string, unknown>;
    for (const slot of SURFACE_SLOTS) {
      if (typeof surface[slot] === "string" && surface[slot])
        lines.push(`  --color-surface-${slot}: ${surface[slot]};`);
    }
  }
  const chromaScale = (colors as Record<string, unknown>).chromaScale;
  if (chromaScale !== undefined && chromaScale !== null)
    lines.push(`  --chroma-scale: ${Number(chromaScale)};`);

  const typography = (tokens.typography || {}) as Record<string, unknown>;
  const fonts = (typography.fonts || {}) as Record<string, unknown>;
  if (typeof fonts.display === "string" && fonts.display)
    lines.push(`  --font-display: ${fonts.display};`);
  if (typeof fonts.body === "string" && fonts.body)
    lines.push(`  --font-sans: ${fonts.body};`);
  if (typeof fonts.mono === "string" && fonts.mono)
    lines.push(`  --font-mono: ${fonts.mono};`);

  const ui = uiTokenVars(tokens.ui);
  for (const [name, value] of Object.entries(ui))
    lines.push(`  ${name}: ${value};`);

  lines.push("}");
  return lines.join("\n");
}
