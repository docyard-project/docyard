import koffi from "koffi";
import { resolveLibPath } from "./resolve.js";

let cached: Bindings | null = null;

interface Bindings {
  extract(configPath: string): string;
}

function load(): Bindings {
  if (cached) return cached;

  const lib = koffi.load(resolveLibPath());
  const PtrOut = "void *";

  const free = lib.func("docyard_free", "void", [PtrOut]) as (
    p: unknown,
  ) => void;
  const extractFn = lib.func("docyard_extract", PtrOut, ["const char *"]) as (
    path: string,
  ) => unknown;

  function readAndFree(ptr: unknown): string {
    if (!ptr) throw new Error("@docyard/js: docyard_extract returned NULL");
    try {
      return koffi.decode(ptr, "char", -1) as string;
    } finally {
      free(ptr);
    }
  }

  cached = {
    extract(configPath) {
      return readAndFree(extractFn(configPath));
    },
  };
  return cached;
}

export function extractRaw(configPath: string): string {
  return load().extract(configPath);
}
