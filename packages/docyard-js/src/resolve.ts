import { existsSync } from "node:fs";

function libname(): string {
  switch (process.platform) {
    case "linux":
      return "libdocyard.so";
    case "darwin":
      return "libdocyard.dylib";
    case "win32":
      return "docyard.dll";
    default:
      throw new Error(`@docyard/js: unsupported platform: ${process.platform}`);
  }
}

export function resolveLibPath(): string {
  const env = process.env.DOCYARD_LIB;
  if (env) {
    if (!existsSync(env)) {
      throw new Error(`@docyard/js: DOCYARD_LIB="${env}" not found`);
    }
    return env;
  }
  throw new Error(
    `@docyard/js: shared library not found. Set DOCYARD_LIB to the path of ${libname()}. ` +
      "Build it with: cd packages/docyard && " +
      "CGO_ENABLED=1 go build -buildmode=c-shared -o libdocyard.so ./cmd/docyard-lib",
  );
}
