import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { join } from "node:path";
import { defineNuxtModule } from "@nuxt/kit";

// Generates the static Pagefind search index after prerendering.
//
// Implemented as a module (rather than a build script) so every site app that
// extends the theme gets it automatically. It runs only when the Pagefind
// backend is selected, gated on the DOCYARD_SEARCH_BACKEND env var. A
// file-based app.config.ts is NOT merged into nuxt.options.appConfig at build
// time (verified: it is still undefined at nitro:init), so env is the one
// signal reliably available here. `docyard dev` and `docyard build` export it
// from `search.backend` in docyard.toml.
export default defineNuxtModule({
  meta: { name: "docyard-pagefind" },
  setup(_options, nuxt) {
    if (process.env.DOCYARD_SEARCH_BACKEND !== "pagefind") return;

    // nitro:init / prerender:done are Nitro hooks Nuxt forwards; their types are
    // omitted from NuxtHooks so we cast to satisfy tsc.
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (nuxt.hook as (...args: any[]) => any)("nitro:init", (nitro: any) => {
      let indexed = false;
      const buildIndex = () => {
        if (indexed) return;
        const publicDir: string = nitro.options.output.publicDir;
        // Already built this run (other hook fired first) — no-op.
        if (existsSync(join(publicDir, "pagefind"))) {
          indexed = true;
          return;
        }

        // Resolve the pagefind CLI from node_modules/.bin so we never
        // bare-import it (the theme runs from the Nix store with no
        // node_modules) and never hit the network via `npx`. Walk up from
        // rootDir so hoisted monorepo installs (binary at the workspace root)
        // are found too.
        const binName =
          process.platform === "win32" ? "pagefind.cmd" : "pagefind";
        let binary = "";
        let dir = nuxt.options.rootDir;
        while (dir) {
          const attempt = join(dir, "node_modules", ".bin", binName);
          if (existsSync(attempt)) {
            binary = attempt;
            break;
          }
          const parent = join(dir, "..");
          if (parent === dir) break;
          dir = parent;
        }
        // Fall back to the bare name so a PATH-provided binary is used (Nix dev
        // shells, CI, global installs) when it isn't under node_modules.
        if (!binary) binary = binName;

        console.log("[docyard/pagefind] Building search index...");
        try {
          execFileSync(binary, ["--site", publicDir], {
            stdio: "inherit",
            // The Windows binary is a .cmd shim, which execFileSync can only
            // run through a shell (otherwise ENOENT).
            shell: process.platform === "win32",
          });
        } catch (err) {
          if ((err as { code?: string } | null)?.code === "ENOENT") {
            console.warn(
              "[docyard/pagefind] pagefind binary not found in node_modules or on PATH — install `pagefind` to build the search index.",
            );
          } else {
            console.error("[docyard/pagefind] Index build failed:", err);
          }
        }
        indexed = true;
      };
      // ssr mode has no prerendered pages, so Pagefind would index an empty
      // directory — skip entirely. static + hybrid use prerender:done which
      // fires after all HTML is generated.
      if (process.env.DOCYARD_RENDER_MODE !== "ssr") {
        nitro.hooks.hook("prerender:done", buildIndex);
      }
    });
  },
});
