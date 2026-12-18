import { defineNitroPlugin } from "nitropack/runtime";
import assets from "#nitro-internal-virtual/public-assets-data";
import options from "#docyard/page-aliases.mjs";
import { pageAliases } from "../../../nitro/pageAliases";

// Registers each prerendered page in Nitro's public asset manifest at its
// address as well (see pageAliases), so the server answers a request for it
// from the page's file, as a static host does, instead of rendering it again.
// Nitro's static handler (Node) and the Cloudflare Pages function (which
// hands the request to the static assets) both look a request up in this
// object, so adding keys to it is enough. Nitro runs plugins before it serves
// a request.
export default defineNitroPlugin(() => {
  // The prerenderer renders every page, which a file of the same name must
  // not answer.
  if (import.meta.prerender) return;
  const aliases = pageAliases(Object.keys(assets), options.encoded);
  for (const [address, key] of Object.entries(aliases)) {
    const entry = assets[key];
    if (entry) assets[address] = entry;
  }
});
