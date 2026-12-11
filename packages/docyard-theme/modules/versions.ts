import { addPrerenderRoutes, defineNuxtModule } from "@nuxt/kit";
import { versionRoutes } from "../app/utils/versionRoutes";

export interface VersionSlot {
  slug: string;
  tag: string;
}

// Exposes the resolved version list (from DOCYARD_VERSIONS env) to the Nuxt
// runtime via app config so version-aware composables and components work.
//
// Content sources are registered in content.config.ts (not here) because
// Nuxt Content resolves collections before module setup in some build paths.
// This module only handles the runtime app config side.
export default defineNuxtModule({
  meta: { name: "docyard-versions" },
  setup(_options, nuxt) {
    const raw = process.env.DOCYARD_VERSIONS;
    if (!raw) return;

    let parsed: Array<{ slug: string; tag: string; contentDir?: string }>;
    try {
      parsed = JSON.parse(raw);
    } catch {
      console.warn(
        "[docyard/versions] DOCYARD_VERSIONS is not valid JSON — skipping",
      );
      return;
    }
    if (!Array.isArray(parsed) || parsed.length === 0) return;

    const versions: VersionSlot[] = parsed
      .filter(
        (v) =>
          v &&
          typeof v === "object" &&
          typeof v.slug === "string" &&
          v.slug.length > 0 &&
          typeof v.tag === "string" &&
          v.tag.length > 0,
      )
      .map(({ slug, tag }) => ({ slug, tag }));

    // Merge into app config so useAppConfig().docyard.versions is populated.
    const appConfig = nuxt.options.appConfig as {
      docyard?: { versions?: VersionSlot[] };
    };
    appConfig.docyard ??= {};
    appConfig.docyard.versions = versions;

    // Under ssr every page renders on demand.
    if (process.env.DOCYARD_RENDER_MODE !== "ssr") {
      addPrerenderRoutes(versionRoutes(raw));
    }
  },
});
