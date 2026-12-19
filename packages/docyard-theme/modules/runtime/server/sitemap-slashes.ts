import { defineNitroPlugin, useRuntimeConfig } from "nitropack/runtime";
import directories from "#docyard/sitemap-directories.mjs";
import {
  withAssetSpelling,
  withBaseFreeHome,
  withDirectorySlashes,
} from "../../../nitro/sitemap";

// Puts the addresses of a site below a path right: the home page once, at the
// base path (see withBaseFreeHome), and each directory index address with its
// trailing slash (see withDirectorySlashes), every address spelled as the
// links spell it (see withAssetSpelling). `sitemap:input` and
// `sitemap:output` run for the prerendered sitemap and for the one built on
// request, so this covers every render mode.
export default defineNitroPlugin((nitroApp) => {
  // The sitemap module declares its hooks only while it is enabled, so the
  // hook names are cast.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const hook = nitroApp.hooks.hook as (...args: any[]) => any;
  hook("sitemap:input", (ctx: { urls: unknown[] }) => {
    // Each entry is replaced where it is. The list stays the one the hook
    // was given, which the module reads from ctx once the hooks have run.
    const urls = withBaseFreeHome(ctx.urls, useRuntimeConfig().app.baseURL);
    urls.forEach((entry, i) => {
      ctx.urls[i] = entry;
    });
  });
  hook("sitemap:output", (ctx: { sitemap: string }) => {
    ctx.sitemap = withDirectorySlashes(
      withAssetSpelling(ctx.sitemap),
      useRuntimeConfig().app.baseURL,
      directories,
    );
  });
});
