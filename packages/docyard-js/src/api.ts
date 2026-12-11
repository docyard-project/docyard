import type { DocyardFile } from "./types.js";
import { extractRaw } from "./ffi.js";

// Cap raw output embedded in error messages so a huge payload (e.g. a core
// dump or verbose crash output) can't bloat logs or memory.
const MAX_PREVIEW = 1000;
function preview(raw: string): string {
  return raw.length > MAX_PREVIEW
    ? `${raw.slice(0, MAX_PREVIEW)}… (truncated)`
    : raw;
}

export function extract(configPath: string): DocyardFile[] {
  const raw = extractRaw(configPath);
  let data: unknown;
  try {
    data = JSON.parse(raw);
  } catch (err) {
    throw new Error(
      `@docyard/js: failed to parse extractor response: ${preview(raw)}`,
      { cause: err },
    );
  }
  if (Array.isArray(data)) return data as DocyardFile[];
  if (data && typeof data === "object" && "error" in data) {
    const err = (data as { error: unknown }).error;
    // Preserve structured error details instead of rendering "[object Object]".
    const msg =
      err && typeof err === "object" ? JSON.stringify(err) : String(err);
    throw new Error(`@docyard/js: extraction failed: ${msg}`);
  }
  // null, primitives, and objects without an `error` field are malformed.
  throw new Error(
    `@docyard/js: unexpected extractor response: ${preview(raw)}`,
  );
}
