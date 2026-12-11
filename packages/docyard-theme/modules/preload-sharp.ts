import { createRequire } from "node:module";
import { join } from "node:path";
import { defineNuxtModule } from "@nuxt/kit";

// In dev, Nitro runs in a worker thread and starts a new one each time server
// code changes. sharp's native add-on can only be loaded by later threads if
// the main thread loaded it first; otherwise the reloaded worker fails with
// "Module did not self-register" on every request that touches sharp (the OG
// image and image modules both use it). Loading it here, in the Nuxt process,
// before the first worker starts avoids that.
export default defineNuxtModule({
  meta: { name: "docyard-preload-sharp" },
  setup(_options, nuxt) {
    if (!nuxt.options.dev) return;
    try {
      createRequire(join(nuxt.options.rootDir, "package.json"))("sharp");
    } catch {
      // sharp is optional: without it the modules that use it fall back or
      // skip, and there is nothing to preload.
    }
  },
});
