import { defineNitroPlugin, useRuntimeConfig } from "nitropack/runtime";
import assets from "#nitro-internal-virtual/public-assets-data";
import options from "#docyard/page-aliases.mjs";
import { pageAliases, unexpectedManifest } from "../../../nitro/pageAliases";

// Registers each prerendered page in Nitro's public asset manifest at its
// address as well (see pageAliases), so the server answers a request for it
// from the page's file, as a static host does, instead of rendering it again.
// On Cloudflare Pages a file whose name needs escapes is registered as the
// request spells it too.
// Nitro's static handler (Node) and the Cloudflare Pages function (which
// hands the request to the static assets) both look a request up in this
// object, so adding keys to it is enough. Nitro runs plugins before it serves
// a request.
export default defineNitroPlugin(() => {
  // The prerenderer renders every page, which a file of the same name must
  // not answer.
  if (import.meta.prerender) return;
  // The manifest is Nitro's own module, which a Nitro release may change.
  if (unexpectedManifest(assets)) {
    console.warn(
      "[docyard] Nitro's public asset manifest has an unexpected form, so prerendered pages are rendered again on request instead of served from their files.",
    );
    return;
  }
  const base = options.withBase ? useRuntimeConfig().app.baseURL : "/";
  const aliases = pageAliases(Object.keys(assets), {
    encoded: options.encoded,
    base,
  });
  for (const [address, key] of Object.entries(aliases)) {
    const entry = assets[key];
    if (entry) assets[address] = entry;
  }
});
