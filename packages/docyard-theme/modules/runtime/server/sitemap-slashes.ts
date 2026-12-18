import { defineNitroPlugin, useRuntimeConfig } from "nitropack/runtime";
import directories from "#docyard/sitemap-directories.mjs";
import { withDirectorySlashes } from "../../../nitro/sitemap";

// Gives each directory index address of the sitemap its trailing slash (see
// withDirectorySlashes). `sitemap:output` runs for the prerendered sitemap and
// for the one built on request, so this covers every render mode.
export default defineNitroPlugin((nitroApp) => {
  // The sitemap module declares its hooks only while it is enabled, so the
  // hook name is cast.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  (nitroApp.hooks.hook as (...args: any[]) => any)(
    "sitemap:output",
    (ctx: { sitemap: string }) => {
      ctx.sitemap = withDirectorySlashes(
        ctx.sitemap,
        useRuntimeConfig().app.baseURL,
        directories,
      );
    },
  );
});
